package mdns

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func buildTestQuery(names []string, qtype, qclass uint16) []byte {
	pkt := make([]byte, 12)
	binary.BigEndian.PutUint16(pkt[4:6], uint16(len(names)))
	for _, n := range names {
		wire, err := encodeName(n)
		if err != nil {
			panic(err)
		}
		pkt = append(pkt, wire...)
		var tail [4]byte
		binary.BigEndian.PutUint16(tail[0:2], qtype)
		binary.BigEndian.PutUint16(tail[2:4], qclass)
		pkt = append(pkt, tail[:]...)
	}
	return pkt
}

func TestParseQuery(t *testing.T) {
	q := buildTestQuery([]string{"qrdrop.local"}, typeA, classIN)
	got, ok := ParseQuery(q)
	if !ok || len(got) != 1 {
		t.Fatalf("ParseQuery falhou: ok=%v got=%v", ok, got)
	}
	if got[0].Name != "qrdrop.local" || got[0].Type != typeA || got[0].Unicast {
		t.Errorf("pergunta inesperada: %+v", got[0])
	}

	// Bit QU (0x8000) indica pedido de resposta unicast.
	qu := buildTestQuery([]string{"_http._tcp.local"}, typePTR, classIN|0x8000)
	got, ok = ParseQuery(qu)
	if !ok || len(got) != 1 || !got[0].Unicast || got[0].Class != classIN {
		t.Errorf("esperava Unicast=true e Class=1, veio %+v (ok=%v)", got, ok)
	}

	// Pacotes com QR=1 (resposta) devem ser ignorados.
	resp := append([]byte(nil), q...)
	resp[2] = 0x84
	if _, ok := ParseQuery(resp); ok {
		t.Error("resposta DNS não deveria ser tratada como consulta")
	}
}

func TestDecodeNameCompressionAndLoopGuard(t *testing.T) {
	// Pacote com "qrdrop.local" em offset 12 e ponteiro para 12 em offset 26.
	wire, _ := encodeName("qrdrop.local")
	pkt := make([]byte, 12)
	pkt = append(pkt, wire...)
	pkt = append(pkt, 0xC0, 0x0C)

	name, next, err := decodeName(pkt, 12+len(wire))
	if err != nil || name != "qrdrop.local" || next != len(pkt) {
		t.Fatalf("decodeName comprimido = %q, %d, %v", name, next, err)
	}

	// Ponteiro apontando para si mesmo não pode entrar em loop infinito.
	loopPkt := make([]byte, 14)
	loopPkt[12] = 0xC0
	loopPkt[13] = 0x0C
	if _, _, err := decodeName(loopPkt, 12); err == nil {
		t.Error("ponteiro em ciclo deveria retornar erro")
	}
}

func TestBuildResponseMatchesHostAndService(t *testing.T) {
	cfg, err := normalizeConfig(Config{
		Host: "qrdrop.local",
		IP:   net.IPv4(192, 168, 1, 25),
		Port: 8080,
	})
	if err != nil {
		t.Fatal(err)
	}
	r := &Responder{
		host:        cfg.Host,
		serviceInst: cfg.ServiceName + "." + serviceType,
		ip4:         cfg.IP,
		port:        uint16(cfg.Port),
	}

	// Consulta A para qrdrop.local (case-insensitive).
	multi, uni := r.BuildResponse([]Question{{Name: "QRDROP.LOCAL", Type: typeA, Class: classIN}}, defaultTTL)
	if len(uni) != 0 || len(multi) == 0 {
		t.Fatalf("esperava resposta multicast para A, veio multi=%d uni=%d", len(multi), len(uni))
	}
	if an := binary.BigEndian.Uint16(multi[6:8]); an != 1 {
		t.Errorf("ANCount = %d, queria 1", an)
	}
	if !bytes.HasSuffix(multi, []byte{192, 168, 1, 25}) {
		t.Errorf("resposta A não termina com o IPv4 esperado")
	}

	// Consulta PTR para _http._tcp.local (com bit QU) traz PTR + adicionais SRV/TXT/A.
	multi, uni = r.BuildResponse([]Question{{Name: "_http._tcp.local", Type: typePTR, Class: classIN, Unicast: true}}, defaultTTL)
	if len(multi) != 0 || len(uni) == 0 {
		t.Fatalf("esperava resposta unicast, veio multi=%d uni=%d", len(multi), len(uni))
	}
	if an := binary.BigEndian.Uint16(uni[6:8]); an != 1 {
		t.Errorf("ANCount PTR = %d, queria 1", an)
	}
	if ar := binary.BigEndian.Uint16(uni[10:12]); ar != 3 {
		t.Errorf("ARCount PTR = %d, queria 3 (SRV, TXT, A)", ar)
	}

	// Outro nome não gera resposta.
	multi, uni = r.BuildResponse([]Question{{Name: "impressora.local", Type: typeA, Class: classIN}}, defaultTTL)
	if len(multi) != 0 || len(uni) != 0 {
		t.Error("nome desconhecido não deveria gerar resposta")
	}
}

func TestServeConnRespondsAndSaysGoodbye(t *testing.T) {
	srvConn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cliConn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		srvConn.Close()
		t.Fatal(err)
	}
	defer cliConn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resp, err := ServeConn(ctx, srvConn, cliConn.LocalAddr(), Config{
		Host: "qrdrop.local",
		IP:   net.IPv4(192, 168, 0, 12),
		Port: 9090,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Primeiro pacote recebido pelo cliente deve ser o anúncio inicial (TTL > 0).
	buf := make([]byte, 2048)
	_ = cliConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	n, _, err := cliConn.ReadFrom(buf)
	if err != nil {
		t.Fatalf("esperava anúncio inicial: %v", err)
	}
	if flags := binary.BigEndian.Uint16(buf[2:4]); flags != 0x8400 {
		t.Errorf("flags = 0x%x, queria 0x8400", flags)
	}
	if n < 12 || !bytes.Contains(buf[:n], []byte{192, 168, 0, 12}) {
		t.Errorf("anúncio inicial não contém o IP anunciado")
	}

	// Envia consulta A para qrdrop.local e verifica a resposta.
	q := buildTestQuery([]string{"qrdrop.local"}, typeA, classIN)
	if _, err := cliConn.WriteTo(q, srvConn.LocalAddr()); err != nil {
		t.Fatal(err)
	}
	var gotReply bool
	for i := 0; i < 4; i++ {
		_ = cliConn.SetReadDeadline(time.Now().Add(3 * time.Second))
		n, _, err = cliConn.ReadFrom(buf)
		if err != nil {
			t.Fatalf("esperava resposta à consulta: %v", err)
		}
		if binary.BigEndian.Uint16(buf[6:8]) == 1 && bytes.HasSuffix(buf[:n], []byte{192, 168, 0, 12}) {
			gotReply = true
			break
		}
	}
	if !gotReply {
		t.Fatal("não recebeu resposta A específica para qrdrop.local")
	}

	// Cancelar o contexto deve enviar o pacote de despedida (TTL 0) e encerrar sem travar.
	cancel()
	resp.Wait()

	_ = cliConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var gotGoodbye bool
	for i := 0; i < 3; i++ {
		n, _, err = cliConn.ReadFrom(buf)
		if err != nil {
			break
		}
		if binary.BigEndian.Uint16(buf[6:8]) >= 1 && bytes.Contains(buf[:n], []byte{0, 0, 0, 0}) {
			gotGoodbye = true
			break
		}
	}
	if !gotGoodbye {
		t.Error("esperava pacote de despedida ao cancelar o contexto")
	}
}

// Resolvedores simples (como o do Android) perguntam de uma porta qualquer,
// sem o bit QU, e só escutam nessa porta. A resposta tem que ir direto pra
// eles, com o mesmo ID da pergunta, a pergunta repetida, TTL de até 10 s e
// sem o bit de cache-flush (RFC 6762, seção 6.7).
func TestServeConnRespondeResolvedorSimples(t *testing.T) {
	srvConn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	grupo, err := net.ListenPacket("udp4", "127.0.0.1:0") // faz o papel do grupo multicast
	if err != nil {
		srvConn.Close()
		t.Fatal(err)
	}
	defer grupo.Close()
	celular, err := net.ListenPacket("udp4", "127.0.0.1:0") // porta aleatória, como no Android
	if err != nil {
		srvConn.Close()
		t.Fatal(err)
	}
	defer celular.Close()

	ctx, cancel := context.WithCancel(context.Background())
	resp, err := ServeConn(ctx, srvConn, grupo.LocalAddr(), Config{IP: net.IPv4(192, 168, 0, 12), Port: 8080})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); resp.Wait() }()

	q := buildTestQuery([]string{"qrdrop.local"}, typeA, classIN)
	binary.BigEndian.PutUint16(q[0:2], 0x1234)
	if _, err := celular.WriteTo(q, srvConn.LocalAddr()); err != nil {
		t.Fatal(err)
	}

	buf := make([]byte, 2048)
	_ = celular.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, _, err := celular.ReadFrom(buf)
	if err != nil {
		t.Fatalf("o celular não recebeu resposta: %v", err)
	}
	got := buf[:n]
	if id := binary.BigEndian.Uint16(got[0:2]); id != 0x1234 {
		t.Errorf("ID = %#04x, queria 0x1234 (o mesmo da pergunta)", id)
	}
	if qd := binary.BigEndian.Uint16(got[4:6]); qd != 1 {
		t.Errorf("QDCount = %d, queria 1 (a pergunta repetida)", qd)
	}
	if an := binary.BigEndian.Uint16(got[6:8]); an != 1 {
		t.Errorf("ANCount = %d, queria 1", an)
	}
	if !bytes.HasSuffix(got, []byte{192, 168, 0, 12}) {
		t.Fatal("a resposta não traz o IP anunciado")
	}
	// Fim do registro A: tipo(2) classe(2) TTL(4) tamanho(2) IP(4).
	rr := got[len(got)-14:]
	if class := binary.BigEndian.Uint16(rr[2:4]); class != classIN {
		t.Errorf("classe = %#04x, queria 0x0001 (sem cache-flush)", class)
	}
	if ttl := binary.BigEndian.Uint32(rr[4:8]); ttl > 10 {
		t.Errorf("TTL = %d, queria no máximo 10", ttl)
	}
}
