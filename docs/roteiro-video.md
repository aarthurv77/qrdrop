# Roteiro do vídeo (máximo 10 min)

O vídeo tem duas partes, como pede a entrega: a descrição do projeto (blocos 1 e 2) e a análise da linguagem Go (blocos 3 a 5). O roteiro soma **9:30**, com 30 s de margem.

Cada integrante fala uma vez só, num trecho seguido. Cada um grava a sua parte num arquivo, e a edição junta os 5 na ordem.

| Bloco | Tempo | Quem | Conteúdo | O que a planilha avalia aqui |
|---|---|---|---|---|
| 1. Abertura e arquitetura | 00:00 – 01:30 | **Arthur** | O problema, como o qrdrop resolve, os pacotes e a segurança | Complexidade do projeto |
| 2. Demo (PC + celular) | 01:30 – 03:30 | **Antonio** | O qrdrop funcionando de verdade | Complexidade e corretude do projeto |
| 3. Histórico, domínio e premissas | 03:30 – 06:00 | **Gabriel** | De onde o Go veio, a versão, para que serve, quem usa e as premissas | Histórico e versão; domínio, usuário característico e premissas |
| 4. Construtores e exemplos | 06:00 – 08:00 | **Gustavo** | Construtores da linguagem e trechos do nosso código | Construtores; exemplos de código do grupo |
| 5. Pontos fracos e encerramento | 08:00 – 09:30 | **Hendrick** | Críticas ao Go, site, release e testes | Site; corretude (testes passando) |

---

## Bloco 1 — Abertura e arquitetura (00:00 – 01:30) — Arthur

- **Abertura (0:45):** diagrama do `README.md`. Apresentar o grupo, a disciplina e a linguagem. O problema: passar foto do celular pro PC hoje é cabo, WhatsApp (comprime a imagem) ou nuvem. O qrdrop roda no PC, mostra um QR code, e o celular manda os arquivos direto pelo Wi-Fi, só com o navegador.
- **Arquitetura (0:45):** árvore de pastas e imports do `cmd/qrdrop/main.go` no editor, depois o diagrama de concorrência do `docs/arquitetura.md`.
  - Servidor só com a biblioteca padrão, sem framework. Cada envio numa goroutine, gravado em streaming. O progresso vai por channel até o hub, que repassa pro celular.
  - Segurança: token aleatório no link, nomes de arquivo limpos e Ctrl+C que espera os envios terminarem.

## Bloco 2 — Demo (01:30 – 03:30) — Antonio

- **Antes de gravar:** celular e notebook na mesma rede (de preferência o roteador do celular), porta liberada no firewall (`sudo ufw allow 8080/tcp` no Ubuntu) e fonte do terminal grande.
- **Na gravação (tela do PC + tela do celular):**
  1. Rodar `qrdrop -browser -share exemplo.pdf`. O QR aparece no terminal e grande no navegador.
  2. Escanear o QR com o celular.
  3. Mandar 3 fotos da galeria de uma vez: barras subindo no celular, linhas chegando no terminal.
  4. Colar um link na caixa de texto e enviar: chega no PC como `texto-....txt`.
  5. Baixar o `exemplo.pdf` no celular.
  6. Ctrl+C e mostrar o resumo.

## Bloco 3 — Histórico, domínio e premissas (03:30 – 06:00) — Gabriel

- **Histórico e versão (0:45):** `docs/analise-go.md` §1 e o `go.mod`. Criado no Google em 2007 (Griesemer, Pike e Thompson) por causa do build lento de C++ e da dificuldade de escrever servidor concorrente. 2009 anúncio, 2012 Go 1.0, módulos no 1.11, generics no 1.18. O projeto pede `go 1.22`, versão em que o `ServeMux` passou a aceitar rota com método (`"POST /upload"`).
- **Domínio, usuário e premissas (1:45):** `docs/analise-go.md` §2.
  - Domínio: servidores e ferramentas de rede e de linha de comando (Docker, Kubernetes).
  - Usuário característico: equipes que mantêm serviços de rede por muito tempo e precisam ler código dos outros rápido, compilar rápido e instalar fácil.
  - Premissas e onde aparecem no qrdrop: concorrência com goroutines e channels (`Hub.Run`), interfaces implícitas (`progressWriter`), erros explícitos e `defer` (`save`), binário único.
  - Ligar com legibilidade, facilidade de escrita, confiabilidade e custo.

## Bloco 4 — Construtores e exemplos (06:00 – 08:00) — Gustavo

- **Construtores (0:30):** tabela da §3 de `docs/analise-go.md`. Falar, com estas palavras, os quatro que a planilha pede: **tipos de dados** (struct, slice, map), **declarações** (`:=`, `const`), **comandos** (`for` único, `switch`, `select`) e **funções** (vários retornos, closures).
- **Exemplos (1:30):** os 5 exemplos da §4 no editor, uma frase sobre cada:
  1. `progressWriter` com `io.MultiWriter` (interface implícita).
  2. `Hub.Run` com `select`, sem mutex.
  3. `save` com `defer` (ordem inversa) e retorno nomeado.
  4. `requireToken`, uma closure que embrulha o handler.
  5. `//go:embed` e compilação cruzada.
- Fechar citando os testes com `-race` e o fuzzing do `FuzzSafeName`.

## Bloco 5 — Pontos fracos e encerramento (08:00 – 09:30) — Hendrick

Fala pronta. Dá para ler do jeito que está.

**[Tela: `docs/analise-go.md`, seção 5]**

> O Go também tem pontos fracos. O primeiro é o tratamento de erro: são 57 `if err != nil` no nosso código. Fica claro onde pode falhar, mas polui a leitura.
> Generics só chegaram em 2022, e a biblioteca padrão ainda não tem um tipo conjunto, então o hub usa um map com valor vazio.
> O coletor de lixo atrapalha quem precisa de latência muito baixa, mas pra gente não pesou, porque o gargalo é a rede.
> E não tem enum nem tipo soma: o estado do upload virou três campos soltos.
> Pro qrdrop, nada disso pesou muito.

**[Tela: o site, clicar em "Baixar última versão", depois a aba Actions do GitHub]**

> Pra fechar: o qrdrop tem site, release pra Windows, Linux e macOS, e testes rodando a cada mudança no GitHub. Valeu!

---

## Antes de entregar (issue #21)

- [ ] Os 5 gravaram suas partes.
- [ ] Na demo, a tela do PC e a do celular estão legíveis.
- [ ] O vídeo final tem no máximo 10:00.
- [ ] Exportado em MP4.
- [ ] Link do vídeo atualizado em `site/index.html` e entrega feita no Aprender3.
