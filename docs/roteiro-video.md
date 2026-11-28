# Roteiro e guia de gravação do vídeo (≤ 10 min)

> **Regra eliminatória (planilha):** a duração final do vídeo deve ser **≤ 10:00** e **todos os 5 integrantes** precisam aparecer/falar. Este roteiro soma **09:30** para deixar **30 segundos de margem** na edição.

## Divisão de tempo e falas

| Bloco | Tempo | Duração | Responsável | Conteúdo |
|---|---|---|---|---|
| 1. Abertura e problema | 00:00 – 00:45 | 0:45 | **Artur** | Apresentação do grupo, disciplina (CIC0093 – UnB 2026/2) e o problema que o `qrdrop` resolve (transferência local sem cabo, WhatsApp ou nuvem). |
| 2. Histórico e versão do Go | 00:45 – 01:45 | 1:00 | **Antonio** | Origem no Google (2007), motivação (builds lentos de C++, concorrência), marcos (Go 1.0, módulos, generics, Go 1.22 usada em `go.mod`). |
| 3. Domínio, premissas e Sebesta | 01:45 – 03:15 | 1:30 | **Gabriel** | Domínio (servidores de rede e CLIs), usuário característico, premissas de projeto ligadas ao código (simplicidade, CSP, composição, erros explícitos, binário único) e critérios de Sebesta (legibilidade, facilidade de escrita, confiabilidade, custo). |
| 4. Construtores e exemplos do código | 03:15 – 05:15 | 2:00 | **Gustavo** e **Hendrick** | Trechos reais do repositório ligados às aulas 05, 07, 08 e 09: `progressWriter` (`io.MultiWriter`), `Hub.Run` (`select` sem mutex), `save` (`defer` + retorno nomeado + `errors.Is`/`As`), `requireToken` (closure + `crypto/subtle`) e `//go:embed` + compilação cruzada (`CGO_ENABLED=0`). |
| 5. Pontos fracos e críticas | 05:15 – 05:45 | 0:30 | **Antonio** | Análise crítica: verbosidade de `if err != nil`, generics limitados em relação a Rust/C++, latência de *garbage collector* e ausência de *sum types* nativos. |
| 6. Arquitetura do `qrdrop` | 05:45 – 06:45 | 1:00 | **Artur** e **Gabriel** | Diagrama do fluxo (servidor `net/http`, streaming com `multipart.Reader`, canal → Hub → SSE + `Reporter`, descoberta na rede, `embed.FS` e saída segura com `storage.SafeName`). |
| 7. Demo gravada (PC + celular) | 06:45 – 09:05 | 2:20 | **Hendrick** e **Gustavo** | Tela dividida (terminal do PC + tela do celular): rodar `qrdrop -share`, escanear o QR, enviar 3 fotos em paralelo vendo barras SSE no celular e linhas no PC, baixar arquivo compartilhado no celular, rodar `qrdrop send` conferindo SHA-256, e encerrar com `Ctrl+C` mostrando o resumo. |
| 8. Encerramento | 09:05 – 09:30 | 0:25 | **Artur** | Resumo dos aprendizados sobre Go, link para o repositório/site no GitHub Pages e despedida. |

**Total planejado:** **09:30** (máximo permitido: **10:00**).

---

## Roteiro detalhado por bloco

### Bloco 1 — Abertura e problema (00:00 – 00:45) — Artur
- Mostrar o slide/tela inicial com o nome do projeto (`qrdrop`) e o diagrama do `README.md`.
- Explicar em uma frase: *"Para passar fotos do celular para o PC hoje acabamos usando cabo, WhatsApp ou nuvem. O `qrdrop` sobe um servidor local no terminal, gera um QR code e transfere tudo direto pelo Wi-Fi, sem instalar app no celular."*

### Bloco 2 — Histórico e versão do Go (00:45 – 01:45) — Antonio
- Referenciar `docs/analise-go.md` §1 e `go.mod` (`go 1.22`).
- Destacar: criada em 2007 no Google por Robert Griesemer, Rob Pike e Ken Thompson para combater builds lentos em C++ e complexidade de concorrência em servidores; anúncio em 2009; Go 1.0 e compatibilidade em 2012; módulos (1.11–1.16); generics (1.18); Go 1.22 (roteamento por método/parâmetro no `net/http.ServeMux`).

### Bloco 3 — Domínio, premissas e critérios de Sebesta (01:45 – 03:15) — Gabriel
- Referenciar `docs/analise-go.md` §2.
- Mostrar na tela a tabela **premissa → trecho do código**:
  - Concorrência CSP: `Hub.Run` (`internal/progress/hub.go`) sem mutex, só `select` + channels.
  - Interfaces implícitas: `progressWriter` (`internal/server/upload.go`) como `io.Writer`.
  - Erros explícitos e `defer`: `save` (`internal/server/upload.go`) e `storage.Create` (`O_CREATE|O_EXCL`).
  - Ligar brevemente aos 4 critérios de Sebesta (legibilidade, facilidade de escrita, confiabilidade, custo).

### Bloco 4 — Construtores da linguagem no nosso código (03:15 – 05:15) — Gustavo e Hendrick
- **Gustavo (1:00):** mostrar no editor os exemplos 1 e 2 (`progressWriter` com `io.MultiWriter` para aula 07 de abstração; `Hub.Run` com `select` e `drain` para aula 08 de controle de sequência e modelo CSP). Mencionar os testes com `-race` e fuzzing (`FuzzSafeName`).
- **Hendrick (1:00):** mostrar os exemplos 3, 4 e 5 (`save` com `defer` em ordem LIFO e retorno nomeado; `requireToken` como closure de alta ordem para aula 09; `//go:embed` e `//go:build windows` + `scripts/build.sh` com `CGO_ENABLED=0` para aula 05 de tradução).

### Bloco 5 — Críticas e limitações de Go (05:15 – 05:45) — Antonio
- Pontos francos (`docs/analise-go.md` §5): repetição de `if err != nil`, falta de tipos soma/*enums* ricos para modelar estados fechados, *generics* mais restritos e presença de *garbage collector* (menor previsibilidade de latência que Rust/C).

### Bloco 6 — Arquitetura (05:45 – 06:45) — Artur e Gabriel
- Mostrar `docs/arquitetura.md` e a árvore de pacotes (`cmd/qrdrop`, `internal/server`, `internal/progress`, `internal/client`, `internal/storage`, `internal/share`, `internal/netutil`, `web`).
- Destacar segurança e robustez: token de 128 bits (`crypto/subtle`), nomes seguros contra *path traversal* e caracteres Bidi, semáforo de uploads (`s.slots`) e encerramento gracioso.

### Bloco 7 — Demo ao vivo (06:45 – 09:05) — Hendrick e Gustavo
- **Setup:** celular e notebook na mesma rede (preferir roteador do celular caso o Wi-Fi bloqueie comunicação entre clientes).
- **Sequência de gravação (tela do PC à esquerda, espelhamento do celular à direita):**
  1. Rodar `qrdrop -dir ./demo -share ./exemplo.pdf` no terminal do PC.
  2. Mostrar a câmera do celular lendo o QR code impresso no terminal e abrindo a página mobile.
  3. Selecionar 3 fotos no celular: mostrar as barras de progresso subindo em paralelo no navegador e as linhas `recebendo` / `OK` com velocidade e SHA-256 aparecendo no terminal.
  4. Na seção "Baixar do computador" do celular, baixar `exemplo.pdf` (`-share`).
  5. Em outro terminal (ou segunda aba), rodar `qrdrop send "<URL>" arquivo.bin`, mostrando a barra de progresso no terminal e a verificação de SHA-256.
  6. Apertar `Ctrl+C` no receptor e mostrar o resumo final (`Resumo: N arquivo(s) recebido(s)...`).

### Bloco 8 — Encerramento (09:05 – 09:30) — Artur
- Mostrar o site do projeto no GitHub Pages e o repositório com os testes passando.

---

## Checklist técnico antes de entregar (Issue #21)

- [ ] Todos os 5 integrantes gravaram suas falas (áudio limpo, sem eco ou ruído de fundo).
- [ ] Demo gravada com tela do PC + tela do celular legíveis (fonte do terminal aumentada, ≥ 16 pt).
- [ ] Cortes enxutos entre falas para manter duração final **≤ 10:00** (conferir no player antes de exportar).
- [ ] Exportar em MP4 (1080p, H.264) e testar o áudio/vídeo do arquivo final do início ao fim.
- [ ] Atualizar o link do vídeo em `site/index.html` e entregar no **Aprender3** na penúltima semana.
