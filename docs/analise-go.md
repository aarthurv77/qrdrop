# Análise da linguagem Go

Este documento é a base do vídeo (máx. 10 min). A estrutura segue **exatamente** os itens da planilha de avaliação. Cada seção indica o peso e o que precisa aparecer.

> Regra do grupo: todo exemplo de código aqui deve vir **do nosso repositório**, com link para o arquivo. A planilha cobra "exemplos de código na LP que foram [feitos] pelo grupo".

---

## 1. Histórico e versão (0,5)

- [ ] Origem: Google, 2007; Robert Griesemer, Rob Pike, Ken Thompson
- [ ] Motivação: builds lentos de C++, dificuldade com concorrência em servidores, complexidade das linguagens da época
- [ ] Marcos: anúncio público (2009), Go 1.0 e a promessa de compatibilidade (2012), módulos (1.11–1.16), generics (1.18)
- [ ] Versão usada no projeto: _preencher (ver `go.mod`)_
- [ ] Fontes: _preencher_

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
- **Abstração (aula 07):** interfaces, encapsulamento por pacote
- **Controle de sequência (aula 08):** `select`, `defer`, ausência de exceções
- **Subprogramas (aula 09):** passagem de parâmetros por valor (inclusive de ponteiros), closures, goroutines como subprogramas concorrentes
- **Tradução (aula 05):** compilação para código nativo, binário estático, compilação cruzada

## 4. Exemplos de código feitos pelo grupo (1,0)

- [ ] 3 a 5 trechos curtos e comentados, cada um mostrando um recurso diferente
- [ ] Sugestões: handler de upload com `io.Copy` em streaming; hub de progresso com `select`; geração de token; `embed.FS`

## 5. Pontos fracos e críticas (recomendado)

Uma análise honesta vale mais que propaganda.
- [ ] Verbosidade do tratamento de erro
- [ ] Generics tardios e limitados
- [ ] Garbage collector (latência) vs. Rust/C
- [ ] Ausência de enums ricos e de tipos soma
