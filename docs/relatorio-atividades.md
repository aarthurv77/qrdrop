# Relatório de atividades por integrante

Consolidação gerada a partir do histórico de commits (`git log --all`), issues e Pull Requests do repositório `aarthurv77/qrdrop` (levantamento em **28/11/2026**).

> Antes da entrega final no Aprender3, após o merge dos PRs pendentes, atualizar este documento executando:
> `gh pr list --state merged --json author,title,number,mergedAt`

---

## Resumo por integrante

### 1. Artur (`@aarthurv77`)
- **Papel:** Estrutura inicial do projeto, CI, marcos e coordenação.
- **Commits na `main`:**
  - `cc418d4` (07/11/2026) — `chore: estrutura inicial do projeto` (`go.mod`, `.github/workflows/ci.yml`, templates de issue/PR, `CONTRIBUTING.md`, `README.md`, `docs/`, `scripts/criar-issues.sh`).
- **Issues vinculadas:** #1 (estrutura inicial do repositório, CI e documentação base).

### 2. Hendrick (`@Hendrickhmq`)
- **Papel:** Backend HTTP, concorrência, segurança, cliente CLI `qrdrop send` e frontend mobile.
- **PR mesclado:** **PR #25** (`Feat/servidor e send`, mesclado em `6309558` em 23/11/2026 — 24 commits de `9f542fd` a `33e4701`).
- **Principais entregas no código:**
  - Servidor HTTP (`internal/server/server.go`), upload multipart em streaming com semáforo e validação SHA-256 (`upload.go`), stream SSE (`events.go`) e download com suporte a `Range` (`download.go`).
  - Hub de progresso sem mutex (`internal/progress/hub.go`) e `Reporter` no terminal (`reporter.go`).
  - Cliente CLI `qrdrop send` com pool de goroutines (`internal/client/client.go`), descoberta de IP local (`internal/netutil/ip.go`), catálogo `-share` (`internal/share/share.go`) e gravação atômica com sanitização contra *path traversal* e caracteres Bidi (`internal/storage/storage.go`).
  - Página mobile embutida via `embed.FS` (`web/index.html`, `web/embed.go`), QR code legível em fundo claro/escuro (`cmd/qrdrop/qr.go`), compilação condicional Windows (`console_windows.go` / `console_other.go`), script de build multiplataforma (`scripts/build.sh`), testes de robustez e mutação (`robustez_test.go`, `main_test.go`).
- **Issues fechadas (12):** #2, #4, #5, #6, #8, #10, #11, #12, #13, #14, #16, #23.
- **Issues com implementação base (complementadas por testes em PRs abertos):** #3, #9.

### 3. Gustavo Choueiri (`@staann`)
- **Papel:** Testes de estresse/concorrência, automação de releases, revisão e exemplos da análise Go.
- **Revisão e integração:** merge do PR #25 (`6309558`).
- **PRs abertos (em revisão):**
  - **PR #26** (branch `1-equipe-readme`) — preenche a tabela da equipe e créditos no `README.md` (Refs #1).
  - **PR #27** (branch `19-analise-construtores`) — escreve os 5 exemplos de código comentados e relaciona os construtores às aulas em `docs/analise-go.md` §3–§4 (Closes #19).
  - **PR #28** (branch `3-upload-arquivo-grande`) — adiciona `TestUploadArquivoGrandeEmStreaming` com arquivo de 150 MB e medição de pico de heap (Closes #3).
  - **PR #29** (branch `9-hub-50-uploads`) — adiciona `TestCinquentaUploadsSimultaneos` com 50 uploads simultâneos e *churn* de inscritos sob `-race` (Closes #9).
  - **PR #30** (branch `15-releases`) — adiciona `.github/workflows/release.yml` para gerar binários Windows/Linux/macOS + `SHA256SUMS.txt` em tags `v*` e seção de download no `README.md` (Closes #15).

### 4. Gabriel (`@Gabe-Faus`)
- **Papel:** Análise da linguagem, site GitHub Pages, roteiro, relatório de atividades e descoberta mDNS.
- **Branches locais preparadas (a partir da `main`, aguardando push/PR):**
  - `17-analise-historico` — preenchimento de `docs/analise-go.md` §1 (histórico, marcos, versão Go 1.22 e fontes) (Closes #17).
  - `18-analise-premissas` — preenchimento de `docs/analise-go.md` §2 (domínio, usuário característico, premissas mapeadas para o código e critérios de Sebesta) (Closes #18).
  - `20-site-github-pages` — criação de `site/index.html`, workflow `.github/workflows/pages.yml` e link no `README.md` (Closes #20).
  - `21-roteiro-video` — roteiro cronometrado de 09:30 dividido entre os 5 integrantes e checklist técnico em `docs/roteiro-video.md` (Refs #21).
  - `22-relatorio-atividades` — consolidação deste relatório em `docs/relatorio-atividades.md` (Closes #22).
  - `24-descoberta-mdns` — anúncio mDNS (`qrdrop.local` e `_http._tcp.local`) em `internal/mdns/` integrado ao `cmd/qrdrop/main.go` (Closes #24).

### 5. Antonio
- **Papel:** Apoio à documentação, revisão de PRs e apresentação/gravação do vídeo.
- **Atividades pendentes registradas:** revisão de PRs abertos, gravação das seções atribuídas no roteiro do vídeo (`docs/roteiro-video.md`) e eventual consolidação da issue #7.

---

## Quadro consolidado de issues (24 totais)

| Issue | Título | Marco | Situação em 28/11/2026 | PR / Branch | Responsável |
|---|---|---|---|---|---|
| #1 | Configurar repositório, go.mod e CI | M1 | Em revisão (PR #26) + config. GitHub | `main` (`cc418d4`) / `1-equipe-readme` | Artur, Gustavo |
| #2 | Servidor HTTP básico servindo a página de upload | M1 | Fechada | PR #25 | Hendrick |
| #3 | Receber upload multipart e salvar na pasta de destino | M1 | Em revisão (PR #28) | PR #25 / `3-upload-arquivo-grande` | Hendrick, Gustavo |
| #4 | Descobrir o IP local da máquina | M1 | Fechada | PR #25 | Hendrick |
| #5 | Exibir QR code da URL no terminal | M1 | Fechada | PR #25 | Hendrick |
| #6 | Página mobile de envio de múltiplos arquivos | M1 | Fechada | PR #25 | Hendrick |
| #7 | Slides e demo do seminário 2 | M1 | Aberta | — | A definir |
| #8 | Token de sessão no QR e validação | M2 | Fechada | PR #25 | Hendrick |
| #9 | Hub de progresso com goroutine e channels | M2 | Em revisão (PR #29) | PR #25 / `9-hub-50-uploads` | Hendrick, Gustavo |
| #10 | Contador de bytes para medir o progresso do upload | M2 | Fechada | PR #25 | Hendrick |
| #11 | Stream de progresso via Server-Sent Events | M2 | Fechada | PR #25 | Hendrick |
| #12 | Nomes de arquivo seguros e sem sobrescrita | M2 | Fechada | PR #25 | Hendrick |
| #13 | Embutir o frontend no binário com embed.FS | M2 | Fechada | PR #25 | Hendrick |
| #14 | Testes de integração dos handlers com httptest | M2 | Fechada | PR #25 | Hendrick |
| #15 | Builds para Windows, Linux e macOS em releases | M2 | Em revisão (PR #30) | `15-releases` | Gustavo |
| #16 | Encerramento gracioso com Ctrl+C | M2 | Fechada | PR #25 | Hendrick |
| #17 | Análise: histórico e versão do Go | M3 | Implementada em branch local | `17-analise-historico` | Gabriel |
| #18 | Análise: domínio, usuário e premissas de projeto | M3 | Implementada em branch local | `18-analise-premissas` | Gabriel |
| #19 | Análise: construtores e exemplos do nosso código | M3 | Em revisão (PR #27) | `19-analise-construtores` | Gustavo |
| #20 | Site do projeto (GitHub Pages) | M3 | Implementada em branch local | `20-site-github-pages` | Gabriel |
| #21 | Roteiro, gravação e edição do vídeo (≤ 10 min) | M3 | Roteiro em branch local (gravação pendente) | `21-roteiro-video` | Gabriel (roteiro) / Todos (gravação) |
| #22 | Relatório de atividades por integrante | M3 | Implementada em branch local | `22-relatorio-atividades` | Gabriel |
| #23 | Envio no sentido inverso: PC para celular | Extra | Fechada | PR #25 | Hendrick |
| #24 | Descoberta na rede via mDNS (qrdrop.local) | Extra | Implementada em branch local | `24-descoberta-mdns` | Gabriel |
