# Roteiro e guia de gravação do vídeo (≤ 10 min)

> **Regra eliminatória (planilha):** a duração final do vídeo deve ser **≤ 10:00** e **todos os 5 integrantes** precisam aparecer/falar. Este roteiro soma **09:30** para deixar **30 segundos de margem** na edição.

Cada integrante fala uma vez só, num trecho seguido. Assim cada um grava a sua parte num arquivo e a edição só junta os 5 na ordem.

A ordem conta uma história: o problema e como o qrdrop funciona, ele funcionando de verdade, por que Go, como a linguagem aparece no código e onde ela pesa.

## Divisão de tempo e falas

| Bloco | Tempo | Duração | Quem | Conteúdo |
|---|---|---|---|---|
| 1. Abertura e arquitetura | 00:00 – 01:30 | 1:30 | **Arthur** | O problema, como o qrdrop resolve, os pacotes do projeto e a segurança. |
| 2. Demo (PC + celular) | 01:30 – 03:30 | 2:00 | **Antonio** | O qrdrop rodando: QR, fotos em paralelo, texto, download e resumo no Ctrl+C. |
| 3. Histórico, domínio e premissas | 03:30 – 06:00 | 2:30 | **Gabriel** | De onde o Go veio, a versão usada, o domínio, o usuário característico e as premissas de projeto ligadas aos critérios de Sebesta. |
| 4. Construtores no nosso código | 06:00 – 08:00 | 2:00 | **Gustavo** | Os construtores da §3 de `docs/analise-go.md` e os 5 exemplos da §4, mostrados no editor. |
| 5. Pontos fracos e encerramento | 08:00 – 09:30 | 1:30 | **Hendrick** | As críticas da §5 e o fechamento com site, release e repositório. |

**Total planejado:** **09:30** (máximo permitido: **10:00**).

---

## Roteiro detalhado por bloco

### Bloco 1 — Abertura e arquitetura (00:00 – 01:30) — Arthur
- **Abertura (0:45):** mostrar o diagrama do `README.md`. Passar foto do celular pro PC hoje é cabo, WhatsApp (comprime a imagem) ou nuvem (manda pra fora um arquivo que tá do lado). O qrdrop roda no PC, mostra um QR code, e o celular manda os arquivos direto pelo Wi-Fi, só com o navegador.
- **Arquitetura (0:45):** mostrar a árvore de pacotes no editor (`cmd/qrdrop`, `internal/server`, `progress`, `client`, `storage`, `share`, `netutil`, `mdns`, `web`) e o diagrama de concorrência do `docs/arquitetura.md`.
  - Servidor só com `net/http`, sem framework. Cada envio numa goroutine, gravado em streaming. O progresso vai por channel até o hub, que repassa pro celular.
  - Segurança: token de 128 bits comparado em tempo constante (`crypto/subtle`), nomes de arquivo limpos (sem `../`), limite de envios ao mesmo tempo e Ctrl+C que espera os envios terminarem.

### Bloco 2 — Demo (01:30 – 03:30) — Antonio
- **Setup:** celular e notebook na mesma rede (de preferência o roteador do celular). Liberar a porta no firewall (`sudo ufw allow 8080/tcp` no Ubuntu). Fonte do terminal grande.
- **Gravação (tela do PC + tela do celular):**
  1. Rodar `qrdrop -browser -share exemplo.pdf`. O QR aparece no terminal e grande no navegador.
  2. Escanear o QR com o celular.
  3. Mandar 3 fotos da galeria de uma vez: barras subindo no celular, linhas chegando no terminal com o SHA-256.
  4. Colar um link na caixa de texto e enviar: chega no PC como `texto-....txt`.
  5. Baixar o `exemplo.pdf` no celular.
  6. Ctrl+C e mostrar o resumo.
- Se sobrar tempo: `qrdrop send "<URL>" arquivo.bin` de outro terminal, mostrando a conferência do SHA-256.

### Bloco 3 — Histórico, domínio e premissas (03:30 – 06:00) — Gabriel
- **Histórico e versão (0:45):** `docs/analise-go.md` §1 e o `go.mod`. Criado no Google em 2007 (Griesemer, Pike e Thompson) por causa do build lento de C++ e da dificuldade de escrever servidor concorrente. 2009 anúncio, 2012 Go 1.0, módulos no 1.11, generics no 1.18. O projeto pede `go 1.22`, que é quando o `ServeMux` passou a aceitar rota com método (`"POST /upload"`).
- **Domínio, usuário e premissas (1:45):** `docs/analise-go.md` §2.
  - Domínio: servidores e ferramentas de rede e de linha de comando (Docker, Kubernetes).
  - Usuário característico: equipes que mantêm serviços de rede por muito tempo e precisam ler código dos outros rápido, compilar rápido e instalar fácil.
- Premissas e onde aparecem no qrdrop:
  - Concorrência com goroutines e channels: `Hub.Run` (`internal/progress/hub.go`).
  - Interfaces implícitas: `progressWriter` (`internal/server/upload.go`).
  - Erros explícitos e `defer`: `save` e `storage.Create` (`O_CREATE|O_EXCL`).
  - Binário único.
  - Ligar com legibilidade, facilidade de escrita, confiabilidade e custo.

### Bloco 4 — Construtores no nosso código (06:00 – 08:00) — Gustavo
- **Construtores (0:30):** mostrar a tabela da §3 e falar, com estas palavras, os quatro que a planilha pede: **tipos de dados** (struct, slice, map), **declarações** (`:=`, `const`), **comandos** (`for` único, `switch`, `select`) e **funções** (vários retornos, closures). Se der tempo, citar também `defer`, interfaces implícitas, goroutines e channels.
- **Exemplos (1:30):** mostrar no editor os 5 exemplos da §4, uma frase sobre cada:
  1. `progressWriter` com `io.MultiWriter` (interface implícita).
  2. `Hub.Run` com `select`, sem mutex.
  3. `save` com `defer` (ordem inversa) e retorno nomeado.
  4. `requireToken`, uma closure que embrulha o handler.
  5. `//go:embed` e compilação cruzada com `CGO_ENABLED=0`.
- Fechar citando os testes com `-race` e o fuzzing do `FuzzSafeName`.

### Bloco 5 — Pontos fracos e encerramento (08:00 – 09:30) — Hendrick
- **Pontos fracos (1:00):** `docs/analise-go.md` §5.
  - Erro verboso: 57 `if err != nil` no código.
  - Generics chegaram tarde: sem set na biblioteca padrão, o hub usa `map[chan Event]struct{}`.
  - Coletor de lixo: ruim pra latência muito baixa, mas aqui o gargalo é a rede.
  - Sem enum nem tipo soma: o estado do upload virou `Done`, `Err` e `SHA256` soltos no `Event`.
- **Encerramento (0:30):** mostrar o site no GitHub Pages, clicar em "Baixar última versão" (release com os binários) e a aba Actions com os testes passando. Despedida.

---

## Critérios da planilha e onde aparecem

| Critério (peso) | Onde aparece no vídeo |
|---|---|
| Duração ≤ 10 min (0,5) | Roteiro soma 9:30 |
| Histórico e versão (0,5) | Bloco 3, Gabriel |
| Domínio, usuário e premissas (1,5) | Bloco 3, Gabriel |
| Construtores: tipos de dados, declarações, comandos, funções (1,0) | Bloco 4, Gustavo (tabela da §3) |
| Exemplos de código do grupo (1,0) | Bloco 4, Gustavo (§4) |
| Complexidade do projeto (1,0) | Bloco 1 (arquitetura) e Bloco 2 (demo) |
| Corretude do projeto (1,0) | Bloco 2 (demo), Bloco 4 (`-race`, fuzzing) e Bloco 5 (testes verdes no Actions) |
| Qualidade do vídeo (0,5) | Checklist abaixo |
| Apresentação, nota individual (1,0) | Os 5 falam, cada um num bloco |
| Site (1,0) | Bloco 5, Hendrick |

---

## Checklist técnico antes de entregar (Issue #21)

- [ ] Todos os 5 integrantes gravaram suas falas (áudio limpo, sem eco ou ruído de fundo).
- [ ] Demo gravada com tela do PC + tela do celular legíveis (fonte do terminal aumentada, ≥ 16 pt).
- [ ] Cortes enxutos entre falas para manter duração final **≤ 10:00** (conferir no player antes de exportar).
- [ ] Exportar em MP4 (1080p, H.264) e testar o áudio/vídeo do arquivo final do início ao fim.
- [ ] Atualizar o link do vídeo em `site/index.html` e entregar no **Aprender3** na penúltima semana.
