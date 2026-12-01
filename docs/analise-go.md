# Análise da linguagem Go

Este documento é a base do vídeo (máx. 10 min). A estrutura segue **exatamente** os itens da planilha de avaliação. Cada seção indica o peso e o que precisa aparecer.

> Regra do grupo: todo exemplo de código aqui deve vir **do nosso repositório**, com link para o arquivo. A planilha cobra "exemplos de código na LP que foram [feitos] pelo grupo".

---

## 1. Histórico e versão (0,5)

### Origem e motivação

A linguagem **Go** começou a ser projetada no Google em **setembro de 2007** por **Robert Griesemer**, **Rob Pike** e **Ken Thompson**, com o objetivo de resolver gargalos práticos de engenharia de software em larga escala:

- **Compilação lenta:** sistemas de servidor em C++ levavam minutos ou dezenas de minutos para compilar, prejudicando o ciclo de desenvolvimento.
- **Concorrência em hardware *multicore*:** servidores de rede precisavam aproveitar múltiplos núcleos sem a fragilidade de *threads* e travas manuais em C/C++ ou Java.
- **Complexidade acidental:** as linguagens dominantes na época acumulavam dezenas de recursos sobrepostos e hierarquias profundas de classes, dificultando a leitura em equipes grandes.

### Marcos históricos

| Ano | Versão / Marco | Relevância |
|---|---|---|
| 2007 | Início do projeto no Google | Primeiros rascunhos da especificação por Griesemer, Pike e Thompson. |
| 2009 | Anúncio público (*open source*) | Lançamento em novembro de 2009 sob licença BSD, com foco em compilação rápida e goroutines. |
| 2012 | **Go 1.0** e promessa de compatibilidade | Estabilização da sintaxe e da biblioteca padrão; garantia de compatibilidade retroativa para programas escritos em Go 1.x. |
| 2015 | Go 1.5 | Compilador e *runtime* reescritos integralmente em Go (*self-hosting*), eliminando código C da *toolchain*. |
| 2018–2021 | Módulos (`go.mod`, Go 1.11–1.16) | Gerenciamento de dependências versionadas fora de `GOPATH`, tornado padrão no Go 1.16. |
| 2022 | Go 1.18 | Introdução de *generics* (parâmetros de tipo) e suporte nativo a *fuzzing* na `testing` (usado em `FuzzSafeName` no `qrdrop`). |
| 2024 | **Go 1.22** | Roteamento por método HTTP e parâmetros de caminho diretamente no `net/http.ServeMux` e correção do escopo da variável de laço `for`. |

### Versão usada no projeto

O `qrdrop` declara `go 1.22` em [go.mod](../go.mod) e utiliza diretamente recursos dessa versão, como os padrões com método e parâmetro no `ServeMux` (`"GET /{$}"`, `"POST /upload"`, `"GET /download/{name}"` com `r.PathValue("name")`) em [server.go](../internal/server/server.go) e [download.go](../internal/server/download.go), além de *fuzzing* nativo em [storage_test.go](../internal/storage/storage_test.go). A única dependência externa direta é `github.com/mdp/qrterminal/v3` para desenhar o QR code no terminal; o restante apoia-se na biblioteca padrão.

### Fontes

- Rob Pike, *Go at Google: Language Design in the Service of Software Engineering* (SPLASH 2012) — <https://go.dev/talks/2012/splash.article>
- The Go Authors, *Frequently Asked Questions (FAQ)* — <https://go.dev/doc/faq>
- The Go Authors, *Go 1 and the Future of Go Programs* — <https://go.dev/doc/go1compat>
- The Go Authors, *Go 1.22 Release Notes* — <https://go.dev/doc/go1.22>
- The Go Authors, *Release History* — <https://go.dev/doc/devel/release>

## 2. Domínio de aplicação, usuário característico e premissas de projeto (1,5)

### Domínio de aplicação e usuário característico

Go nasceu voltada a **programação de sistemas de rede, servidores concorrentes, infraestrutura em nuvem e ferramentas de linha de comando (CLI)**. Ferramentas amplamente adotadas como Docker, Kubernetes, Terraform e o próprio `croc` ilustram esse nicho: programas que lidam com I/O de rede e disco em paralelo e precisam ser distribuídos sem depender de máquinas virtuais ou interpretadores instalados no destino.

O **usuário característico** é formado por desenvolvedores e equipes médias ou grandes que mantêm serviços de rede e utilitários operacionais ao longo do tempo, onde previsibilidade, leitura rápida de código alheio, tempo curto de compilação e facilidade de implantação importam mais do que expressividade sintática sofisticada.

O `qrdrop` encaixa-se diretamente nesse domínio: reúne um servidor HTTP local concorrente (recepção e download de arquivos + eventos SSE) e um cliente CLI (`qrdrop send`) num único binário executável.

### Premissas de projeto da linguagem e decisões no `qrdrop`

| Premissa de Go | Decisão de projeto e onde aparece no `qrdrop` |
|---|---|
| **Simplicidade e ortogonalidade** (25 palavras-chave, uma forma canônica via `gofmt`, sem herança ou sobrecarga de operadores) | Servidor completo construído só com a biblioteca padrão (`net/http`), sem frameworks externos: as rotas e middlewares ficam explícitos em [`Handler`](../internal/server/server.go#L79-L90) e [`securityHeaders`](../internal/server/server.go#L97-L103). |
| **Concorrência nativa inspirada em CSP (Hoare)** (goroutines leves + comunicação por *channels* e `select`) | O `net/http` executa cada upload em sua goroutine; [`Hub.Run`](../internal/progress/hub.go#L45-L70) gerencia o mapa de inscritos em uma única goroutine sem mutex; [`handleEvents`](../internal/server/events.go#L33-L50) coordena quatro *channels* com `select`; [`handleUpload`](../internal/server/upload.go#L84-L89) limita gravações simultâneas com um semáforo de *channel* (`s.slots`); e [`Sender.SendAll`](../internal/client/client.go#L67-L98) usa um *pool* de goroutines para o `qrdrop send`. Onde só há contagem compartilhada, [`Server`](../internal/server/server.go#L40-L43) usa `sync/atomic` como contraste intencional. |
| **Composição em vez de herança e interfaces implícitas** | Tipos satisfazem contratos sem `implements`: [`progressWriter`](../internal/server/upload.go#L235-L248) implementa `io.Writer` para acoplar em `io.MultiWriter` junto com o arquivo e o SHA-256; [`bodyReader`](../internal/server/upload.go#L220-L231) e [`countingReader`](../internal/client/client.go#L218-L233) implementam `io.Reader`; [`byteSize` e `stringList`](../cmd/qrdrop/flags.go#L16-L64) implementam `flag.Value`; e `*os.File` satisfaz `io.ReadSeeker` para `http.ServeContent` em [`handleDownload`](../internal/server/download.go#L36). |
| **Erros explícitos como valores e limpeza com `defer`** (sem exceções) | Erros retornam junto ao resultado e recebem contexto com `fmt.Errorf("...: %w", err)`. Em [`upload.go`](../internal/server/upload.go#L28-L40), o tipo [`TooLargeError`](../internal/server/upload.go#L36-L40) e o sentinela [`errHashMismatch`](../internal/server/upload.go#L29) são diferenciados via `errors.As` e `errors.Is` ([linhas 108–115](../internal/server/upload.go#L108-L115)). Em [`save`](../internal/server/upload.go#L157-L185) e [`sendFile`](../internal/client/client.go#L164-L167), blocos `defer` executam em ordem LIFO para fechar arquivo/pipe e remover arquivos incompletos em qualquer caminho de saída. |
| **Compilação rápida, binário estático e portabilidade** | Compilação nativa sem biblioteca externa de C (`CGO_ENABLED=0`) para Windows, Linux e macOS em [`build.sh`](../scripts/build.sh); frontend HTML embutido no executável com `//go:embed` em [`web/embed.go`](../web/embed.go); e compilação condicional (`//go:build`) separando [`console_windows.go`](../cmd/qrdrop/console_windows.go) e [`console_other.go`](../cmd/qrdrop/console_other.go). |

### Relação com os critérios de Sebesta (Cap. 1)

- **Legibilidade (*Readability*):** a sintaxe enxuta, o padrão único de formatação (`gofmt`) e a visibilidade explícita do tratamento de erro (`if err != nil`) evitam fluxos ocultos de exceção. A convenção de pacotes `internal/` e a visibilidade por inicial maiúscula/minúscula deixam clara a fronteira pública de cada pacote (como [`storage.SafeName`](../internal/storage/storage.go#L41-L62) vs. auxiliares internos `unsafeRune` e `truncate`).
- **Facilidade de escrita (*Writability*):** inferência de tipos (`:=`), múltiplos valores de retorno, funções como valores e *closures* (como o middleware [`requireToken`](../internal/server/server.go#L107-L120)) somados à biblioteca padrão completa (`net/http`, `mime/multipart`, `crypto/sha256`, `crypto/subtle`, `net/http/httptest`) permitem escrever o servidor e os testes sem dependências pesadas.
- **Confiabilidade (*Reliability*):** tipagem estática forte, checagem obrigatória de erros, comparação em tempo constante (`subtle.ConstantTimeCompare`), criação atômica de arquivos com `O_CREATE|O_EXCL` em [`storage.Create`](../internal/storage/storage.go#L108-L127), e ferramentas integradas de verificação (`go vet`, detector de corridas `-race` e *fuzzing* nativo com `FuzzSafeName`).
- **Custo (*Cost*):** custo baixo de treinamento (poucos conceitos ortogonais para aprender), ciclo de compilação/teste quase imediato e custo operacional mínimo de distribuição: o usuário recebe um único executável sem precisar instalar Go ou *runtime*.

## 3. Construtores da linguagem (1,0)

Para cada item: explicação curta + trecho do nosso código.

| Construtor | Onde aparece no qrdrop |
|---|---|
| Tipos básicos e compostos (struct, slice, map) | `Event` e o mapa de inscritos em [hub.go](../internal/progress/hub.go); `share.File` e o mapa nome → arquivo em [server.go](../internal/server/server.go) |
| Declarações (`var`, `:=`, `const`, inferência de tipos) | `const MaxNameBytes` e `var windowsReserved` em [storage.go](../internal/storage/storage.go); `var version` trocada no build em [main.go](../cmd/qrdrop/main.go) |
| Comandos de controle (`for` único, `switch`, `select`) | `select` com quatro channels em [events.go](../internal/server/events.go); `for range` num channel em [reporter.go](../internal/progress/reporter.go); `switch` de tipo em [ip.go](../internal/netutil/ip.go) |
| Funções: múltiplos retornos, funções como valores, closures | middleware `requireToken` em [server.go](../internal/server/server.go); retorno nomeado de `save` em [upload.go](../internal/server/upload.go); `sort.Slice` em [share.go](../internal/share/share.go) |
| `defer` | `save` em [upload.go](../internal/server/upload.go) (ordem inversa: fecha o arquivo antes de apagar); espera da goroutine do corpo em [client.go](../internal/client/client.go) |
| Interfaces implícitas (`io.Reader`, `http.Handler`) | `progressWriter` é um `io.Writer` em [upload.go](../internal/server/upload.go); `byteSize` e `stringList` são `flag.Value` em [flags.go](../cmd/qrdrop/flags.go); `io.ReadSeeker` em [download.go](../internal/server/download.go) |
| Goroutines e channels | hub em [hub.go](../internal/progress/hub.go); pool de envio em [client.go](../internal/client/client.go); semáforo em [upload.go](../internal/server/upload.go); `sync/atomic` em [server.go](../internal/server/server.go) |
| Tratamento de erro (`error`, `if err != nil`, `errors.Is`) | `TooLargeError` + `errors.As` e `errHashMismatch` + `errors.Is` em [upload.go](../internal/server/upload.go) |
| Pacotes e visibilidade (maiúscula/minúscula, `internal/`) | pastas em `internal/`; `Stats()` exportado e `save`, `deliver` não exportados |

Ferramentas que vêm com a linguagem, também com exemplos no repositório: testes de tabela, fuzzing nativo (`FuzzSafeName`) e exemplos testáveis (`ExampleSafeName`) em [storage_test.go](../internal/storage/storage_test.go); benchmark em MB/s (`BenchmarkUpload`) em [server_test.go](../internal/server/server_test.go); detector de corrida (`go test -race`), que achou um bug real no `qrdrop send` (ver histórico de commits); e um teste de ponta a ponta em [main_test.go](../cmd/qrdrop/main_test.go) que compila o programa com `os/exec`, sobe o receptor, envia arquivos com `qrdrop send` e manda Ctrl+C.

Compilação condicional: [console_windows.go](../cmd/qrdrop/console_windows.go) começa com `//go:build windows` e só entra no binário do Windows (segura a janela aberta com dois cliques e liga as cores ANSI); nos outros sistemas entra [console_other.go](../cmd/qrdrop/console_other.go), com as mesmas funções. É assim que o mesmo código compila para os três sistemas.

Testando os testes: plantamos 32 defeitos no código, um por vez (inverter uma condição, apagar uma linha), e rodamos os testes. Na primeira rodada 9 passaram despercebidos; cada um ganhou um teste, e hoje os 32 são pegos. Os testes com "olhar de atacante" (hash em maiúsculas, formulário fora de ordem, conexão derrubada no meio, vazamento de goroutines) estão em [robustez_test.go](../internal/server/robustez_test.go).

### Ganchos com o conteúdo da disciplina

| Aula | Conceito | Onde aparece no qrdrop |
|---|---|---|
| **05 – Tradução** | Compilação para código nativo; binário estático e autossuficiente; compilação cruzada; diretivas para o compilador | `//go:embed` em [embed.go](../web/embed.go) põe o HTML dentro do binário; `//go:build windows` em [console_windows.go](../cmd/qrdrop/console_windows.go) escolhe o arquivo por sistema; [build.sh](../scripts/build.sh) gera os seis binários de uma máquina só, trocando `GOOS`/`GOARCH` (exemplo 5) |
| **07 – Abstração** | Tipo abstrato = dados + operações; encapsulamento; interfaces | `progressWriter` vira um `io.Writer` só por ter o método `Write` (exemplo 1); o `Hub` esconde o mapa de inscritos e só expõe `Publish`, `Subscribe` e `Unsubscribe`, e nomes com minúscula (`save`, `deliver`, `subs`) não saem do pacote; `internal/` impede que outro módulo importe os pacotes |
| **08 – Controle de sequência** | Seleção, iteração, desvio; tratamento de exceções | Só existe `for` (com `range` sobre map e channel); `select` escolhe entre channels prontos (exemplo 2); sem exceções: o erro é um valor de retorno, testado com `if err != nil`, `errors.Is` e `errors.As` em [upload.go](../internal/server/upload.go); `defer` garante a limpeza em qualquer saída (exemplo 3) |
| **09 – Subprogramas** | Passagem de parâmetros; subprogramas como parâmetros; closures; corrotinas/concorrência | Tudo é passado por valor: `save` recebe `src io.Reader` (uma cópia da interface) e o receptor `*Server` é uma cópia do ponteiro; múltiplos retornos e retorno nomeado em `save` (exemplo 3); `requireToken` recebe e devolve uma função (exemplo 4); goroutines são subprogramas que rodam concorrentemente, criados com `go` (o hub em [main.go](../cmd/qrdrop/main.go), uma por requisição dentro do `net/http`) |

## 4. Exemplos de código feitos pelo grupo (1,0)

Cinco trechos do nosso código, cada um mostrando um recurso diferente. Os trechos estão resumidos (`// ...` marca o que foi cortado); o código completo está no link de cada um.

### Exemplo 1 – Interface implícita e streaming ([upload.go](../internal/server/upload.go), `progressWriter` e `save`)

```go
// progressWriter implementa io.Writer só para contar bytes e publicar
// eventos, no máximo um a cada 100 ms para não inundar o hub.
type progressWriter struct {
	hub  *progress.Hub
	ev   progress.Event
	last time.Time
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.ev.Bytes += int64(len(b))
	if now := time.Now(); now.Sub(p.last) >= 100*time.Millisecond {
		p.last = now
		p.hub.Publish(p.ev)
	}
	return len(b), nil
}

// em save:
res.Size, err = io.Copy(io.MultiWriter(f, h, pw), src)
```

Em nenhum lugar está escrito "`progressWriter` implementa `io.Writer`". Em Go, um tipo satisfaz uma interface só por ter os métodos dela (tipagem estrutural); em Java seria preciso `implements`. Por isso tipos que nunca se conheceram se encaixam: o arquivo (`*os.File`), o hash (`sha256`) e o nosso contador são todos `io.Writer`, e o `io.MultiWriter` da biblioteca padrão junta os três. Cada pedaço de 32 KB lido da rede vai para o disco, para o hash e para a barra de progresso de uma vez. A memória usada é só o buffer do `io.Copy`, seja o arquivo de 1 MB ou de 2 GB.

**Aula 07 (abstração):** a interface define o comportamento, não a implementação.

### Exemplo 2 – Goroutine dona do estado e `select` ([hub.go](../internal/progress/hub.go), `Hub.Run`)

```go
func (h *Hub) Run(ctx context.Context) {
	defer close(h.stopped)
	subs := make(map[chan Event]struct{})
	for {
		select {
		case <-ctx.Done():
			h.drain(subs)
			for c := range subs {
				close(c)
			}
			return
		case c := <-h.subscribe:
			subs[c] = struct{}{}
		case c := <-h.unsubscribe:
			if _, ok := subs[c]; ok {
				delete(subs, c)
				close(c)
			}
		case ev := <-h.events:
			broadcast(subs, ev)
		}
	}
}
```

O mapa `subs` é uma variável local de `Run`: só esta goroutine o enxerga, então não há mutex. Quem quer se inscrever ou publicar não mexe no mapa, manda uma mensagem por channel. É o modelo CSP (Hoare, 1978) que o Go traz para a linguagem: *"não comunique compartilhando memória; compartilhe memória comunicando"*. O `select` espera o primeiro de quatro channels que ficar pronto; se vários estiverem prontos, sorteia um (por isso o `drain`: no Ctrl+C ainda podem existir eventos na fila). O CI roda os testes com o detector de corrida (`go test -race`), que acusaria qualquer acesso concorrente ao mapa.

**Aula 08 (controle de sequência):** `select` é um comando de seleção não determinístico, parecido com os comandos guardados de Dijkstra.

### Exemplo 3 – `defer`, retorno nomeado e erros como valores ([upload.go](../internal/server/upload.go), `save`)

```go
func (s *Server) save(id, name string, total int64, src io.Reader, wantHash string) (res UploadResult, err error) {
	// ...
	defer func() { // roda por último: decide o desfecho
		ev := progress.Event{ID: id, Name: res.Name, Bytes: res.Size, Total: total, Done: true}
		if err != nil {
			if path != "" {
				os.Remove(path) // não deixar arquivo pela metade
			}
			ev.Err = err.Error()
			s.failed.Add(1)
		} else {
			// ...
		}
		s.cfg.Hub.Publish(ev)
	}()

	f, err := storage.Create(s.cfg.Dir, name)
	if err != nil {
		return res, err
	}
	path = f.Name()
	defer func() { // registrado depois, roda ANTES: fecha o arquivo antes de apagá-lo
		if cerr := f.Close(); err == nil && cerr != nil {
			err = cerr
		}
	}()
	// ...
}
```

Go não tem exceções: o erro é um valor de retorno comum, e cada chamada que pode falhar é seguida de `if err != nil`. Os `defer` rodam quando a função termina, por qualquer `return`, em ordem inversa (pilha). A ordem importa aqui: o arquivo é fechado antes de ser apagado, porque o Windows não apaga arquivo aberto. Como os retornos têm nome (`res`, `err`), a closure do `defer` lê e até altera o resultado da função depois do `return`: se o `Close` falhar, `err` passa a ser esse erro.

**Aulas 08 e 09:** substituto de `try/finally` e de exceções; múltiplos valores de retorno.

### Exemplo 4 – Função que recebe e devolve função ([server.go](../internal/server/server.go), `requireToken`)

```go
func (s *Server) requireToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got := r.URL.Query().Get("t")
		if got == "" {
			got = r.Header.Get("X-Token")
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.Token)) != 1 {
			http.Error(w, "token inválido", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// uso, em Handler:
mux.HandleFunc("POST /upload", s.requireToken(s.handleUpload))
```

Funções são valores de primeira classe. `requireToken` recebe um handler e devolve outro, que "lembra" de `next` e de `s` mesmo depois que `requireToken` já retornou: isso é uma closure. Com ela a checagem do token é escrita uma vez e aplicada a cada rota. `s.handleUpload` também é um valor: um *method value*, o método já preso ao receptor `s`. A comparação usa `crypto/subtle` porque um `==` comum para no primeiro caractere diferente, e o tempo de resposta vazaria quantos caracteres estão certos.

**Aula 09 (subprogramas):** subprogramas como parâmetros e como resultado; ambiente de referência da closure.

### Exemplo 5 – Diretivas do compilador e compilação cruzada ([embed.go](../web/embed.go), [console_other.go](../cmd/qrdrop/console_other.go), [build.sh](../scripts/build.sh))

```go
// web/embed.go
//go:embed index.html
var Files embed.FS
```

```go
// cmd/qrdrop/console_other.go
//go:build !windows

package main

// ...

// waitIfOwnConsole só faz algo no Windows (veja console_windows.go): no Linux
// e no macOS o programa roda num terminal que continua aberto depois.
func waitIfOwnConsole() {}
```

```bash
# scripts/build.sh (resumido): de um PC só saem os binários dos três sistemas
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o dist/qrdrop-windows-amd64.exe ./cmd/qrdrop
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -o dist/qrdrop-darwin-arm64     ./cmd/qrdrop
```

`//go:embed` manda o compilador copiar `index.html` para dentro do executável; a página é servida de `web.Files` e o binário roda sozinho, sem a pasta `web/` ao lado. `//go:build` decide na compilação qual arquivo entra: `console_windows.go` e `console_other.go` definem as mesmas funções, e só um deles é compilado em cada sistema. Por fim, o compilador do Go gera código nativo para qualquer sistema a partir de qualquer outro, só trocando `GOOS`/`GOARCH`; com `CGO_ENABLED=0` o binário não depende de nenhuma biblioteca do sistema. É assim que o [build.sh](../scripts/build.sh) gera, numa máquina Linux, os executáveis de Windows e macOS.

**Aula 05 (tradução):** compilação (não interpretação) para código de máquina; ligação estática; compilação cruzada.

## 5. Pontos fracos e críticas (recomendado)

### 5.1 Tratamento de erro verboso

No qrdrop são 57 `if err != nil` em pouco mais de 2.000 linhas de código (sem contar os testes). Na função `runReceive` do [main.go](../cmd/qrdrop/main.go) aparecem três seguidos, e todos só repassam o erro:

```go
catalog, err := share.Collect(shared)
if err != nil {
	return err
}
token, err := newToken()
if err != nil {
	return err
}
ip, err := pickIP(*ipFlag)
if err != nil {
	return err
}
```

Em Java ou Python isso seria um `try/catch` só, em volta de tudo. O lado bom é que fica claro onde cada coisa pode falhar. O ruim é que o código principal fica no meio de tanto tratamento de erro que fica mais difícil de ler.

### 5.2 Generics tardios

Generics só chegaram no Go 1.18, em 2022, dez anos depois do Go 1.0. A gente não usou nenhum no projeto. Uma coisa que aparece no nosso código: a biblioteca padrão não tem um tipo conjunto (set). Então o hub guarda os inscritos num `map[chan Event]struct{}` ([hub.go](../internal/progress/hub.go)), usando o map só pelas chaves. Em Java seria um `HashSet` e em Python um `set`.

### 5.3 Coletor de lixo

O Go tem coletor de lixo, então o programador não controla quando a memória é liberada, e as pausas do coletor podem atrapalhar programas que precisam de latência muito baixa, como jogos. Em Rust e C isso não acontece, porque a memória é liberada de forma explícita ou pelo compilador. No qrdrop isso não pesou: o gargalo é a rede, e como o upload é em streaming, o heap quase não cresce nem com um arquivo de 150 MB ([grande_test.go](../internal/server/grande_test.go)).

### 5.4 Falta de enum e de tipo soma

O Go não tem enum de verdade nem tipo soma. Um upload pode estar em três situações: enviando, terminou com erro ou terminou certo. No `progress.Event` isso virou campos soltos:

```go
Done   bool   // terminou (com ou sem erro)
Err    string // mensagem de erro, se houve
SHA256 string // hash do arquivo, quando Done sem erro
```

Nada impede montar um evento que não faz sentido, como `Done: false` com `Err` preenchido. E quem lê o evento precisa lembrar a ordem certa de testar: primeiro `Done`, depois `Err` ([reporter.go](../internal/progress/reporter.go)). Em Rust daria para fazer um `enum` com três variantes, e o compilador obrigaria a tratar todas.

### Por que ainda assim valeu

Pro qrdrop esses pontos pesaram pouco. O que a gente mais precisava (várias conexões ao mesmo tempo, servidor HTTP sem framework, um binário só para cada sistema) o Go entrega pronto. Os problemas acima aparecem mais em projetos grandes ou com requisitos de desempenho bem mais apertados.
