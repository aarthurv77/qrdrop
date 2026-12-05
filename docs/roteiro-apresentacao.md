# Roteiro da apresentação final

Tempo total: uns 10 min (ajustar quando o professor confirmar o tempo). Cada um fala do que fez, mas todo mundo tem que conseguir responder pergunta sobre qualquer parte. Ver as perguntas prováveis no fim.

Cada um fala uma vez só, num trecho seguido. A ordem é a mesma do vídeo.

| # | Parte | Tempo | Quem |
|---|---|---|---|
| 1 | Abertura e arquitetura | 1:30 | Arthur |
| 2 | Demo ao vivo | 1:45 | Antonio |
| 3 | Histórico, domínio e premissas do Go | 2:30 | Gabriel |
| 4 | Construtores e exemplos do nosso código | 2:00 | Gustavo |
| 5 | Pontos fracos e fechamento | 1:30 | Hendrick |

## 1. Abertura e arquitetura (Arthur, 1:30)

- Passar foto do celular pro PC hoje: cabo, WhatsApp (comprime a imagem) ou nuvem (manda pra fora um arquivo que tá do lado).
- O qrdrop roda no PC, mostra um QR code, o celular abre no navegador e manda os arquivos direto pela rede de casa. Não instala nada no celular.
- Por dentro: servidor só com `net/http`. Cada envio roda numa goroutine e é gravado em streaming, sem carregar o arquivo inteiro na memória. O progresso vai por um channel até o hub, que repassa pro celular.
- Segurança: token de 128 bits no link, nomes de arquivo limpos, limite de envios ao mesmo tempo e Ctrl+C que espera os envios terminarem.
- Mostrar: o diagrama do README e o diagrama de concorrência do docs/arquitetura.md.

## 2. Demo ao vivo (Antonio, 1:45)

1. Rodar `qrdrop -browser -share exemplo.pdf` no PC. O `-browser` abre o QR grande no navegador, que é o que vai no projetor.
2. Escanear o QR com o celular.
3. Mandar 3 fotos de uma vez: barras no celular, linhas chegando no terminal. Usar fotos da galeria (arquivo do Google Drive até 50 MB também vai, mas a galeria é mais garantida).
4. Colar um link na caixa de texto e enviar: chega no PC como `texto-....txt`.
5. Baixar o `exemplo.pdf` no celular.
6. Ctrl+C e mostrar o resumo.

Plano B: se o Wi-Fi da sala isolar os aparelhos, usar o roteador do celular. Se nada funcionar, passar o trecho da demo do vídeo.

## 3. Histórico, domínio e premissas (Gabriel, 2:30)

- Criado no Google em 2007 por Robert Griesemer, Rob Pike e Ken Thompson, por causa do build lento de C++ e da dificuldade de escrever servidor concorrente.
- 2009 anúncio público, 2012 Go 1.0 (promessa de compatibilidade), módulos a partir do 1.11, generics no 1.18.
- No projeto: `go 1.22` no go.mod. É a versão mínima. Foi a partir dela que o `ServeMux` aceita rota com método, tipo `"POST /upload"`, que a gente usa.
- Domínio: servidores, ferramentas de rede e de linha de comando (Docker, Kubernetes).
- Usuário característico: equipes que mantêm serviços de rede por muito tempo e precisam ler código dos outros rápido, compilar rápido e instalar fácil.
- Premissas e onde aparecem no qrdrop: simplicidade, concorrência com goroutines e channels, composição com interfaces, erros explícitos, binário único.
- Ligar com legibilidade, facilidade de escrita, confiabilidade e custo.
- Base: docs/analise-go.md §1 e §2.

## 4. Construtores e exemplos (Gustavo, 2:00)

- Começar pela tabela de construtores da §3 (30 s), falando com estas palavras os quatro que a planilha pede: tipos de dados, declarações, comandos e funções. Se der tempo, `defer`, interfaces, goroutines e channels.
- Depois, mostrar no editor os 5 exemplos da §4: `progressWriter` (interface implícita), `Hub.Run` (`select` sem mutex), `save` (`defer` e retorno nomeado), `requireToken` (closure) e `//go:embed` com compilação cruzada.
- Um exemplo por vez, uma frase sobre cada.

## 5. Pontos fracos e fechamento (Hendrick, 1:30)

- Erro verboso: 57 `if err != nil` no código. Fica claro onde falha, mas polui a leitura.
- Generics chegaram tarde (2022). Não tem set na biblioteca padrão, então o hub usa `map[chan Event]struct{}`.
- Coletor de lixo: não serve pra quem precisa de latência muito baixa. Pra gente não pesou, o gargalo é a rede.
- Sem enum nem tipo soma: o estado do upload virou `Done`, `Err` e `SHA256` soltos no `Event`.
- Pro qrdrop isso pesou pouco.
- Fechar mostrando o site, a release com os binários e o repositório. Agradecer.
- Base: docs/analise-go.md §5.

## Antes de apresentar

- [ ] Não usar o Wi-Fi da UnB: ele isola os aparelhos e o celular não acha o PC (`ERR_ADDRESS_UNREACHABLE`). Usar o roteador do celular
- [ ] Liberar a porta no firewall do PC que vai apresentar (no Ubuntu: `sudo ufw allow 8080/tcp`)
- [ ] Não mostrar o `qrdrop.local` no Chrome do Android: ele tenta abrir em https e dá erro. Usar o QR (IP)
- [ ] Fonte do terminal grande
- [ ] Binário da release baixado no PC que vai apresentar
- [ ] Vídeo aberto, caso a demo falhe
- [ ] Ensaiar uma vez cronometrando

## Perguntas prováveis

**Por que não usaram um framework, tipo Gin?**
A biblioteca padrão (`net/http`) já faz o que a gente precisa e deixa a linguagem mais à mostra.

**Como o celular acha o PC?**
O QR tem o IP do PC na rede local. O `qrdrop.local` (mDNS) é uma alternativa.

**E se dois arquivos chegam ao mesmo tempo?**
Cada requisição roda numa goroutine. Os nomes são criados com `O_CREATE|O_EXCL`, então dois arquivos nunca sobrescrevem um ao outro.

**Por que o hub não precisa de mutex?**
Só uma goroutine mexe no mapa de inscritos. O resto conversa com ela por channel.

**Como impede que outra pessoa na rede mande arquivo?**
Token aleatório de 128 bits no link do QR. A comparação é em tempo constante (`crypto/subtle`).

**Arquivo de 2 GB estoura a memória?**
Não. O upload é em streaming, e tem um teste que manda 150 MB e confere que a memória quase não cresce.

**Por que Go e não Python ou Java?**
Concorrência pronta na linguagem, servidor HTTP na biblioteca padrão e um binário só pra cada sistema, sem instalar nada.

**Teve algum problema com a linguagem?**
A release falhou no macOS porque o Go 1.22 já tá fora de suporte e não roda no macOS novo. O `go` no go.mod é só a versão mínima, então a gente passou a compilar com o Go 1.27 e manteve o 1.22 como mínimo.

**Acharam bug testando?**
Sim, dois bons pra falar de Go:
- Ordem dos `defer`: eles rodam do último pro primeiro. O `defer` que diminuía o contador de uploads ativos foi registrado antes do que publica o evento final, então rodava depois. O evento saía com o upload ainda contado como ativo, e um teste falhava de vez em quando. A correção foi diminuir o contador dentro do mesmo `defer`, antes de publicar.
- Relógio monotônico: o `-ttl` usava `context.WithDeadline`, que conta o tempo pelo relógio monotônico, e esse relógio para quando o notebook suspende. O link continuava valendo depois do horário mostrado. Agora a gente confere o relógio de parede a cada segundo (`time.Now().Round(0)` tira a leitura monotônica).

**O celular Android achava o `qrdrop.local`?**
No começo não. O Android pergunta pelo nome de uma porta qualquer, e o mDNS só respondia no grupo multicast, onde ele não escuta. Agora responde direto pra quem perguntou. Mas o Chrome tenta abrir `.local` em https, então na prática o QR com o IP é o caminho.
