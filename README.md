# qrdrop

> Mande fotos e arquivos do celular para o PC escaneando um QR code. Sem cabo, sem WhatsApp, sem nuvem.

Projeto final da disciplina **CIC0093 – Linguagens de Programação** (UnB, 2026/2, Prof. Marcelo Ladeira).
Linguagem do projeto: **Go**.
Site do projeto: <https://aarthurv77.github.io/qrdrop/>

## Como funciona

```
┌──────────────┐   1. roda `qrdrop`        ┌──────────────────────┐
│      PC      │ ───────────────────────▶  │ servidor HTTP local  │
│  (terminal)  │   2. mostra QR code        │ http://192.168.x.y:8080/?t=TOKEN
└──────────────┘                            └──────────▲───────────┘
                                                       │ 4. upload (multipart, em paralelo)
┌──────────────┐   3. escaneia o QR e abre a página    │
│   Celular    │ ──────────────────────────────────────┘
│ (navegador)  │   5. vê o progresso de cada arquivo em tempo real
└──────────────┘
```

O celular não instala nada: usa o navegador. O PC roda um único binário, que já traz a página web dentro dele.

## Download

Baixe o binário do seu sistema na página de [Releases](https://github.com/aarthurv77/qrdrop/releases) e rode no terminal. Não é preciso instalar Go nem nada além dele.

| Sistema | Arquivo |
|---|---|
| Windows | `qrdrop-windows-amd64.exe` (ARM: `qrdrop-windows-arm64.exe`) |
| Linux | `qrdrop-linux-amd64` (ARM: `qrdrop-linux-arm64`) |
| macOS | `qrdrop-darwin-arm64` (Apple Silicon) ou `qrdrop-darwin-amd64` (Intel) |

No Linux e no macOS, dê permissão de execução antes: `chmod +x qrdrop-*`. O `SHA256SUMS.txt` da Release serve para conferir o download (`sha256sum -c SHA256SUMS.txt`).

## Uso

```bash
qrdrop                         # recebe: salva em ./recebidos, porta 8080, mostra o QR
qrdrop -dir ~/Fotos -port 9000
qrdrop -max-size 2GB -ttl 30m  # limite por arquivo e link que expira em 30 min
qrdrop -share slides.pdf -share ~/Musicas   # o celular também pode BAIXAR esses arquivos
qrdrop -ip 192.168.0.12        # força o IP do QR (quando o PC tem várias redes)
qrdrop -browser                # abre o QR grande no navegador (bom pra projetor)

# de outro PC, pelo terminal: envia vários arquivos em paralelo
qrdrop send "http://192.168.0.12:8080/?t=TOKEN" video.mp4 fotos/*.jpg
qrdrop send -p 8 URL arquivos...   # 8 envios ao mesmo tempo (padrão: 4)
```

Celular ou outro computador também podem abrir a URL do QR no navegador e arrastar os arquivos. Em todos os casos cada arquivo vai numa requisição separada, em paralelo, e o servidor calcula o SHA-256 enquanto grava; o `qrdrop send` confere esse hash com o do arquivo original. Na página dá para cancelar e tentar de novo cada arquivo.

`qrdrop -h` lista todas as opções. No Ctrl+C (ou quando o `-ttl` vence) o qrdrop espera os envios em andamento terminarem e mostra um resumo.

**Dicas para a demo:** no Windows, permita o qrdrop no firewall na primeira vez (inclusive em redes públicas). No Ubuntu com o firewall ligado, libere a porta: `sudo ufw allow 8080/tcp`. Wi-Fi de faculdade costuma bloquear um aparelho de falar com outro: o mais seguro é ligar o roteador do celular e conectar o notebook nele.

No iPhone, se o Safari disser que o pedido era para "uma URL http com apenas https ativado", desligue Ajustes > Apps > Safari > Aviso de Conexão Não Segura (ou abra o endereço no Chrome ou no Firefox). O qrdrop usa http, e esse ajuste faz o Safari recusar qualquer endereço http.

O endereço `qrdrop.local` (mDNS) é só uma alternativa ao IP. No Android, o Chrome e o Samsung Internet tentam abrir esse endereço em https e dão `ERR_SSL_PROTOCOL_ERROR`. Nesse caso, use o link do QR, que tem o IP.

## Desenvolvimento

Requisitos: Go 1.22+.

```bash
go run ./cmd/qrdrop      # roda
go test ./...            # testes (inclui um de ponta a ponta que compila o qrdrop)
go test -short ./...     # o mesmo, sem o teste de ponta a ponta
go vet ./...             # análise estática
go run golang.org/x/vuln/cmd/govulncheck@latest ./...   # vulnerabilidades conhecidas nas dependências
go test -race ./...      # testes com o detector de condições de corrida
go test -run=^$ -fuzz=FuzzSafeName ./internal/storage   # fuzzing dos nomes de arquivo
go test -run=^$ -bench=. ./internal/server              # vazão do upload em MB/s
./scripts/build.sh v1.0.0  # binários para Windows, Linux e macOS em dist/
```

### Publicar uma versão

```bash
git tag v1.0.0
git push origin v1.0.0
```

A tag dispara o workflow [`release.yml`](.github/workflows/release.yml): os testes rodam em Windows, Linux e macOS e, se passarem, o `scripts/build.sh` gera os binários, que vão para uma Release nova junto com o `SHA256SUMS.txt`.

## Documentação

| Documento | Conteúdo |
|---|---|
| [docs/visao.md](docs/visao.md) | Problema, escopo, o que **não** faremos |
| [docs/arquitetura.md](docs/arquitetura.md) | Componentes, fluxo, endpoints, modelo de concorrência |
| [docs/analise-go.md](docs/analise-go.md) | Análise da linguagem Go (base do vídeo) |
| [docs/planejamento.md](docs/planejamento.md) | Papéis, marcos, critérios de avaliação |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Fluxo de branches, PRs e commits |

## Equipe

| Integrante | Papel principal | Issues |
|---|---|---|
| Hendrick ([@Hendrickhmq](https://github.com/Hendrickhmq)) | Backend, concorrência e frontend | #2 servidor, #3 upload, #4 IP local, #5 QR code, #6 página mobile, #8 token, #9 hub de progresso, #10 contador de bytes, #11 SSE, #12 nomes seguros, #13 embed, #14 testes com httptest, #16 Ctrl+C, #23 PC → celular |
| Gustavo Choueiri ([@staann](https://github.com/staann)) | Testes, build/CI e análise da linguagem | #1 tabela da equipe no README, #3 teste com arquivo de 150 MB, #9 teste com 50 uploads simultâneos, #15 releases multiplataforma, #19 construtores e exemplos de código |
| Arthur Fernandes Vargas ([@aarthurv77](https://github.com/aarthurv77)) | Estrutura do projeto, CI e coordenação | #1 repositório, `go.mod`, CI, proteção da `main`, issues e marcos, #38 pontos fracos do Go, #40 release no macOS, #42 esta tabela |
| Gabriel ([@Gabe-Faus](https://github.com/Gabe-Faus)) | Análise da linguagem, site, vídeo e mDNS | #17 histórico do Go, #18 domínio e premissas, #20 site, #21 roteiro do vídeo, #22 relatório de atividades, #24 descoberta via mDNS |
| Antonio Paulo Abreu Marques ([@DropBombs](https://github.com/DropBombs)) | Apresentação e mDNS | #7 slides do seminário 2, #37 colisão de nomes no mDNS |

Algumas issues têm mais de um autor: na #1, Arthur montou o repositório e Gustavo preencheu a tabela da equipe; na #3 e na #9, Hendrick implementou o upload e o hub, e Gustavo escreveu os testes que faltavam para cumprir os critérios de aceite. O histórico de issues e PRs é o registro detalhado do que cada um fez.

## Referências

- [croc](https://github.com/schollz/croc), transferência de arquivos em Go (inspiração; escopo bem maior que o nosso)
- [The Go Programming Language Specification](https://go.dev/ref/spec)
