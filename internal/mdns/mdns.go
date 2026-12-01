// Pacote mdns anuncia o servidor qrdrop na rede local via Multicast DNS
// (RFC 6762 / DNS-SD RFC 6763), permitindo acessar http://qrdrop.local:PORTA
// como alternativa ao endereço IP.
//
// Implementado apenas com a biblioteca padrão (UDP multicast 224.0.0.251:5353),
// sem dependências externas.
package mdns

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultHost é o nome mDNS anunciado por padrão.
	DefaultHost = "qrdrop.local"
	// DefaultServiceName é o nome da instância anunciada em _http._tcp.local.
	DefaultServiceName = "qrdrop"

	serviceType     = "_http._tcp.local"
	servicesMeta    = "_services._dns-sd._udp.local"
	defaultTTL      = 120
	legacyTTL       = 10 // máximo para resposta a resolvedor simples (RFC 6762, 6.7)
	announceDelay   = 250 * time.Millisecond
	multicastIPv4   = "224.0.0.251"
	multicastPort   = 5353
	classIN         = 1
	classANY        = 255
	classCacheFlush = 0x8001

	typeA   uint16 = 1
	typePTR uint16 = 12
	typeTXT uint16 = 16
	typeSRV uint16 = 33
	typeANY uint16 = 255
)

var errMalformedPacket = errors.New("pacote DNS malformado")

// Config define o endereço e o serviço que o respondedor mDNS anuncia.
type Config struct {
	Host        string // padrão: "qrdrop.local"
	ServiceName string // padrão: "qrdrop"
	IP          net.IP // IPv4 anunciado no registro A (obrigatório)
	Port        int    // porta HTTP anunciada no registro SRV (obrigatório)
}

// Question representa uma pergunta extraída de um pacote de consulta mDNS.
type Question struct {
	Name    string
	Type    uint16
	Class   uint16
	Unicast bool // bit QU (RFC 6762 §5.4): cliente pediu resposta unicast
}

// Responder escuta consultas mDNS e responde para o host e serviço configurados.
type Responder struct {
	host        string
	serviceInst string
	ip4         net.IP
	port        uint16

	conn net.PacketConn
	dest net.Addr

	closeOnce sync.Once
	stopAfter func() bool
	wg        sync.WaitGroup
}

// Start abre o socket UDP multicast na porta 5353 (na interface de cfg.IP,
// quando encontrada) e inicia o respondedor mDNS em segundo plano até ctx ser
// cancelado ou Close ser chamado.
func Start(ctx context.Context, cfg Config) (*Responder, error) {
	norm, err := normalizeConfig(cfg)
	if err != nil {
		return nil, err
	}
	maddr := &net.UDPAddr{IP: net.ParseIP(multicastIPv4), Port: multicastPort}
	ifi := interfaceForIP(norm.IP)
	conn, err := net.ListenMulticastUDP("udp4", ifi, maddr)
	if err != nil && ifi != nil {
		// Algumas plataformas recusam a interface específica; tentamos sem ela.
		conn, err = net.ListenMulticastUDP("udp4", nil, maddr)
	}
	if err != nil {
		return nil, fmt.Errorf("abrindo socket mDNS em %s: %w", maddr, err)
	}
	return serve(ctx, conn, maddr, norm)
}

// ServeConn inicia o respondedor usando um net.PacketConn já aberto, útil em
// testes que não devem ocupar a porta 5353 do sistema.
func ServeConn(ctx context.Context, conn net.PacketConn, dest net.Addr, cfg Config) (*Responder, error) {
	norm, err := normalizeConfig(cfg)
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, errors.New("conexão de pacote nula")
	}
	if dest == nil {
		dest = &net.UDPAddr{IP: net.ParseIP(multicastIPv4), Port: multicastPort}
	}
	return serve(ctx, conn, dest, norm)
}

func serve(ctx context.Context, conn net.PacketConn, dest net.Addr, cfg Config) (*Responder, error) {
	r := &Responder{
		host:        cfg.Host,
		serviceInst: cfg.ServiceName + "." + serviceType,
		ip4:         cfg.IP.To4(),
		port:        uint16(cfg.Port),
		conn:        conn,
		dest:        dest,
	}
	r.stopAfter = context.AfterFunc(ctx, func() {
		// Descarta erro no fechamento disparado por cancelamento de contexto.
		_ = r.Close()
	})

	// Anúncio inicial imediato (melhor esforço: falha pontual não impede escuta).
	_ = r.announce(defaultTTL)

	r.wg.Add(2)
	go func() {
		defer r.wg.Done()
		t := time.NewTimer(announceDelay)
		defer t.Stop()
		select {
		case <-t.C:
			_ = r.announce(defaultTTL) // melhor esforço no segundo anúncio
		case <-ctx.Done():
		}
	}()
	go func() {
		defer r.wg.Done()
		r.readLoop()
	}()

	return r, nil
}

// Close envia o pacote de despedida (TTL 0) e encerra o socket mDNS.
// Pode ser chamado mais de uma vez.
func (r *Responder) Close() error {
	var err error
	r.closeOnce.Do(func() {
		if r.stopAfter != nil {
			r.stopAfter()
		}
		_ = r.announce(0) // pacote de despedida é melhor esforço antes de fechar
		err = r.conn.Close()
	})
	return err
}

// Wait aguarda as goroutines do respondedor terminarem após o cancelamento de
// ctx ou chamada a Close.
func (r *Responder) Wait() {
	r.wg.Wait()
}

func (r *Responder) announce(ttl uint32) error {
	pkt, err := r.buildFullPacket(ttl)
	if err != nil {
		return err
	}
	_, err = r.conn.WriteTo(pkt, r.dest)
	return err
}

func (r *Responder) readLoop() {
	buf := make([]byte, 4096)
	for {
		n, src, err := r.conn.ReadFrom(buf)
		if err != nil {
			return
		}
		questions, ok := ParseQuery(buf[:n])
		if !ok || len(questions) == 0 {
			continue
		}
		// Pergunta vinda de uma porta que não é a 5353: é um resolvedor simples
		// (o do Android, por exemplo), que só escuta na porta de onde perguntou.
		// A resposta tem que ir direto pra ele, não pro grupo multicast.
		if udp, ok := src.(*net.UDPAddr); ok && udp.Port != multicastPort {
			if pkt := r.legacyResponse(buf[:n], questions); pkt != nil {
				_, _ = r.conn.WriteTo(pkt, src) // resposta UDP é melhor esforço, como as outras
			}
			continue
		}
		multiPkt, uniPkt := r.BuildResponse(questions, defaultTTL)
		if len(multiPkt) > 0 {
			_, _ = r.conn.WriteTo(multiPkt, r.dest) // resposta UDP multicast é melhor esforço
		}
		if len(uniPkt) > 0 && src != nil {
			_, _ = r.conn.WriteTo(uniPkt, src) // resposta UDP unicast é melhor esforço
		}
	}
}

// legacyResponse monta a resposta para um resolvedor simples: mesmo ID da
// pergunta, a pergunta repetida, TTL de no máximo 10 s e sem o bit de
// cache-flush (RFC 6762, seção 6.7). Devolve nil se nada for sobre o qrdrop.
func (r *Responder) legacyResponse(query []byte, questions []Question) []byte {
	var spec responseSpec
	for _, q := range questions {
		r.matchQuestion(q, &spec)
	}
	if spec.empty() {
		return nil
	}
	body, err := r.encodeSpecClass(spec, legacyTTL, classIN)
	if err != nil {
		return nil
	}
	pkt := make([]byte, 12, len(body)+64)
	copy(pkt[0:2], query[0:2])  // mesmo ID da pergunta
	copy(pkt[2:12], body[2:12]) // flags e contadores da resposta
	binary.BigEndian.PutUint16(pkt[4:6], uint16(len(questions)))
	for _, q := range questions {
		name, err := encodeName(q.Name)
		if err != nil {
			return nil
		}
		pkt = append(pkt, name...)
		pkt = binary.BigEndian.AppendUint16(pkt, q.Type)
		pkt = binary.BigEndian.AppendUint16(pkt, classIN)
	}
	return append(pkt, body[12:]...)
}

func normalizeConfig(cfg Config) (Config, error) {
	ip4 := cfg.IP.To4()
	if ip4 == nil {
		return cfg, fmt.Errorf("IP inválido para mDNS: %v", cfg.IP)
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		return cfg, fmt.Errorf("porta inválida para mDNS: %d", cfg.Port)
	}
	host := strings.TrimSuffix(strings.TrimSpace(cfg.Host), ".")
	if host == "" {
		host = DefaultHost
	} else if !strings.HasSuffix(strings.ToLower(host), ".local") {
		host += ".local"
	}
	svc := strings.TrimSpace(cfg.ServiceName)
	if svc == "" {
		svc = DefaultServiceName
	}
	cfg.Host = host
	cfg.ServiceName = svc
	cfg.IP = ip4
	return cfg, nil
}

// interfaceForIP devolve a interface de rede que possui ip, ou nil se não achar.
func interfaceForIP(ip net.IP) *net.Interface {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for i := range ifaces {
		addrs, err := ifaces[i].Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ifaceIP net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ifaceIP = v.IP
			case *net.IPAddr:
				ifaceIP = v.IP
			}
			if ifaceIP != nil && ifaceIP.Equal(ip) {
				return &ifaces[i]
			}
		}
	}
	return nil
}

// ParseQuery lê as perguntas de um pacote DNS quando ele é uma consulta válida.
// Devolve false para respostas ou pacotes malformados.
func ParseQuery(pkt []byte) ([]Question, bool) {
	if len(pkt) < 12 {
		return nil, false
	}
	flags := binary.BigEndian.Uint16(pkt[2:4])
	if flags&0x8000 != 0 {
		return nil, false // bit QR=1 significa resposta, não consulta
	}
	qdCount := int(binary.BigEndian.Uint16(pkt[4:6]))
	if qdCount == 0 {
		return nil, false
	}
	off := 12
	questions := make([]Question, 0, qdCount)
	for i := 0; i < qdCount; i++ {
		name, next, err := decodeName(pkt, off)
		if err != nil || next+4 > len(pkt) {
			return nil, false
		}
		qtype := binary.BigEndian.Uint16(pkt[next : next+2])
		qclassRaw := binary.BigEndian.Uint16(pkt[next+2 : next+4])
		off = next + 4

		qclass := qclassRaw & 0x7FFF
		if qclass != classIN && qclass != classANY {
			continue
		}
		questions = append(questions, Question{
			Name:    strings.TrimSuffix(name, "."),
			Type:    qtype,
			Class:   qclass,
			Unicast: qclassRaw&0x8000 != 0,
		})
	}
	return questions, true
}

// BuildResponse monta os pacotes de resposta DNS (multicast e/ou unicast)
// correspondentes às perguntas recebidas. Retorna slices vazios se nenhuma
// pergunta corresponder ao serviço anunciado.
func (r *Responder) BuildResponse(questions []Question, ttl uint32) (multicastPkt, unicastPkt []byte) {
	var multi, uni responseSpec
	for _, q := range questions {
		target := &multi
		if q.Unicast {
			target = &uni
		}
		r.matchQuestion(q, target)
	}
	if !multi.empty() {
		multicastPkt, _ = r.encodeSpec(multi, ttl) // nomes e IP já validados por normalizeConfig
	}
	if !uni.empty() {
		unicastPkt, _ = r.encodeSpec(uni, ttl) // nomes e IP já validados por normalizeConfig
	}
	return multicastPkt, unicastPkt
}

type responseSpec struct {
	ansA, ansPTR, ansMetaPTR, ansSRV, ansTXT bool
	addSRV, addTXT, addA                     bool
}

func (s responseSpec) empty() bool {
	return !s.ansA && !s.ansPTR && !s.ansMetaPTR && !s.ansSRV && !s.ansTXT
}

func (r *Responder) matchQuestion(q Question, spec *responseSpec) {
	switch {
	case strings.EqualFold(q.Name, r.host):
		if q.Type == typeA || q.Type == typeANY {
			spec.ansA = true
		}
	case strings.EqualFold(q.Name, serviceType):
		if q.Type == typePTR || q.Type == typeANY {
			spec.ansPTR = true
			spec.addSRV = true
			spec.addTXT = true
			spec.addA = true
		}
	case strings.EqualFold(q.Name, servicesMeta):
		if q.Type == typePTR || q.Type == typeANY {
			spec.ansMetaPTR = true
		}
	case strings.EqualFold(q.Name, r.serviceInst):
		if q.Type == typeSRV || q.Type == typeANY {
			spec.ansSRV = true
			spec.addA = true
		}
		if q.Type == typeTXT || q.Type == typeANY {
			spec.ansTXT = true
		}
	}
}

func (r *Responder) buildFullPacket(ttl uint32) ([]byte, error) {
	return r.encodeSpec(responseSpec{
		ansA:   true,
		ansPTR: true,
		ansSRV: true,
		ansTXT: true,
	}, ttl)
}

func (r *Responder) encodeSpec(spec responseSpec, ttl uint32) ([]byte, error) {
	return r.encodeSpecClass(spec, ttl, classCacheFlush)
}

// encodeSpecClass é o encodeSpec com a classe dos registros A, SRV e TXT
// escolhida por quem chama: classCacheFlush no mDNS normal, classIN na
// resposta a resolvedor simples.
func (r *Responder) encodeSpecClass(spec responseSpec, ttl uint32, uniqueClass uint16) ([]byte, error) {
	var answers, additionals [][]byte

	if spec.ansMetaPTR {
		rr, err := encodePTR(servicesMeta, serviceType, classIN, ttl)
		if err != nil {
			return nil, err
		}
		answers = append(answers, rr)
	}
	if spec.ansPTR {
		rr, err := encodePTR(serviceType, r.serviceInst, classIN, ttl)
		if err != nil {
			return nil, err
		}
		answers = append(answers, rr)
	}
	if spec.ansSRV {
		rr, err := encodeSRV(r.serviceInst, r.host, r.port, uniqueClass, ttl)
		if err != nil {
			return nil, err
		}
		answers = append(answers, rr)
	} else if spec.addSRV {
		rr, err := encodeSRV(r.serviceInst, r.host, r.port, uniqueClass, ttl)
		if err != nil {
			return nil, err
		}
		additionals = append(additionals, rr)
	}
	if spec.ansTXT {
		rr, err := encodeTXT(r.serviceInst, "path=/", uniqueClass, ttl)
		if err != nil {
			return nil, err
		}
		answers = append(answers, rr)
	} else if spec.addTXT {
		rr, err := encodeTXT(r.serviceInst, "path=/", uniqueClass, ttl)
		if err != nil {
			return nil, err
		}
		additionals = append(additionals, rr)
	}
	if spec.ansA {
		rr, err := encodeA(r.host, r.ip4, uniqueClass, ttl)
		if err != nil {
			return nil, err
		}
		answers = append(answers, rr)
	} else if spec.addA {
		rr, err := encodeA(r.host, r.ip4, uniqueClass, ttl)
		if err != nil {
			return nil, err
		}
		additionals = append(additionals, rr)
	}

	var pkt []byte
	pkt = make([]byte, 12)
	binary.BigEndian.PutUint16(pkt[2:4], 0x8400) // QR=1, AA=1
	binary.BigEndian.PutUint16(pkt[6:8], uint16(len(answers)))
	binary.BigEndian.PutUint16(pkt[10:12], uint16(len(additionals)))
	for _, rr := range answers {
		pkt = append(pkt, rr...)
	}
	for _, rr := range additionals {
		pkt = append(pkt, rr...)
	}
	return pkt, nil
}

func encodeRRHeader(owner string, rrType, rrClass uint16, ttl uint32, rdata []byte) ([]byte, error) {
	wireOwner, err := encodeName(owner)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(wireOwner)+10+len(rdata))
	out = append(out, wireOwner...)
	var tail [10]byte
	binary.BigEndian.PutUint16(tail[0:2], rrType)
	binary.BigEndian.PutUint16(tail[2:4], rrClass)
	binary.BigEndian.PutUint32(tail[4:8], ttl)
	binary.BigEndian.PutUint16(tail[8:10], uint16(len(rdata)))
	out = append(out, tail[:]...)
	out = append(out, rdata...)
	return out, nil
}

func encodeA(owner string, ip4 net.IP, rrClass uint16, ttl uint32) ([]byte, error) {
	v4 := ip4.To4()
	if v4 == nil {
		return nil, fmt.Errorf("endereço não é IPv4: %v", ip4)
	}
	return encodeRRHeader(owner, typeA, rrClass, ttl, v4)
}

func encodePTR(owner, target string, rrClass uint16, ttl uint32) ([]byte, error) {
	wireTarget, err := encodeName(target)
	if err != nil {
		return nil, err
	}
	return encodeRRHeader(owner, typePTR, rrClass, ttl, wireTarget)
}

func encodeTXT(owner, entry string, rrClass uint16, ttl uint32) ([]byte, error) {
	if len(entry) > 255 {
		return nil, fmt.Errorf("registro TXT excede 255 bytes")
	}
	rdata := make([]byte, 1+len(entry))
	rdata[0] = byte(len(entry))
	copy(rdata[1:], entry)
	return encodeRRHeader(owner, typeTXT, rrClass, ttl, rdata)
}

func encodeSRV(owner, target string, port, rrClass uint16, ttl uint32) ([]byte, error) {
	wireTarget, err := encodeName(target)
	if err != nil {
		return nil, err
	}
	rdata := make([]byte, 6+len(wireTarget))
	binary.BigEndian.PutUint16(rdata[4:6], port)
	copy(rdata[6:], wireTarget)
	return encodeRRHeader(owner, typeSRV, rrClass, ttl, rdata)
}

func encodeName(name string) ([]byte, error) {
	name = strings.TrimSuffix(strings.TrimSpace(name), ".")
	if name == "" {
		return []byte{0}, nil
	}
	labels := strings.Split(name, ".")
	out := make([]byte, 0, len(name)+2)
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return nil, fmt.Errorf("rótulo DNS inválido %q em %q", label, name)
		}
		out = append(out, byte(len(label)))
		out = append(out, label...)
	}
	out = append(out, 0)
	if len(out) > 255 {
		return nil, fmt.Errorf("nome DNS excede 255 bytes: %q", name)
	}
	return out, nil
}

func decodeName(pkt []byte, offset int) (string, int, error) {
	if offset < 0 || offset >= len(pkt) {
		return "", 0, errMalformedPacket
	}
	var labels []string
	nextOffset := -1
	jumped := false

	for steps := 0; steps < len(pkt) && steps < 256; steps++ {
		if offset >= len(pkt) {
			return "", 0, errMalformedPacket
		}
		l := int(pkt[offset])
		if l == 0 {
			if !jumped {
				nextOffset = offset + 1
			}
			return strings.Join(labels, "."), nextOffset, nil
		}
		if l&0xC0 == 0xC0 {
			if offset+1 >= len(pkt) {
				return "", 0, errMalformedPacket
			}
			ptr := int(pkt[offset]&0x3F)<<8 | int(pkt[offset+1])
			if ptr >= len(pkt) {
				return "", 0, errMalformedPacket
			}
			if !jumped {
				nextOffset = offset + 2
				jumped = true
			}
			offset = ptr
			continue
		}
		if l&0xC0 != 0 {
			return "", 0, errMalformedPacket
		}
		offset++
		if offset+l > len(pkt) {
			return "", 0, errMalformedPacket
		}
		labels = append(labels, string(pkt[offset:offset+l]))
		offset += l
	}
	return "", 0, errMalformedPacket
}
