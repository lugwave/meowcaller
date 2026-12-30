# Por que este fork existe

Este é um fork de [purpshell/meowcaller](https://github.com/purpshell/meowcaller)
(MIT, de Rajeh Taher) usado pelo CRM da Lugwave. **Todo o crédito é do projeto
original** — a pilha de VoIP do WhatsApp e o codec MLOW em Go puro são trabalho
dele, publicado de graça.

## O que este fork muda

A branch [`whatsmeow-base`](../../tree/whatsmeow-base) — a que o CRM consome — é
o `main` do upstream com **três camadas** por cima, cada uma em commits próprios:

1. **A base** (um commit, mecânico): o caminho de import volta de
   `github.com/polymorfa/hypermeow` para `go.mau.fi/whatsmeow`. Nenhuma linha de
   lógica muda nesse commit.
2. **Os PRs carregados** (um commit por PR, com a autoria de quem escreveu):
   consertos abertos no upstream, ainda não mergeados, sem os quais a chamada de
   voz não tem áudio de entrada no nosso uso. **Aqui a lógica muda.**
3. **Patches nossos** (um commit cada): o encerrar só local (desde
   12/10/2026), o `recover()` nas goroutines e nos ganchos da lib, os testes
   do código de vários relays e o lock que não fica preso depois de um panic
   (desde 16/10/2026), o áudio de saída da chamada recebida esperar o
   `Answer()` (desde 17/10/2026), o `recover()` na goroutine que o #50 sobe
   (desde 30/10/2026), o SRTCP de SSRC desconhecido logado em Debug, não
   como falha de autenticação (desde 06/11/2026), e o Opus nativo nas
   chamadas 1:1 de áudio, opcional e desligado por padrão (`WithAudioCodec`,
   desde 16/11/2026), e a conexão com o relay que completa depois do fim da
   chamada ser fechada (desde 30/12/2026). Não são PRs do upstream — é
   lógica escrita por nós, pequena, e a intenção é propô-la lá. **Aqui a
   lógica também muda.**

Até 12/10/2026 este arquivo prometia que o fork "não muda uma linha de lógica".
**Essa promessa deixou de valer** com a camada 2, e a de que "nada de lógica
nossa mora aqui" deixou de valer com a camada 3. O que continua valendo: toda
mudança de lógica está identificada abaixo, num patch versionado, com o porquê
e o critério de saída — os PRs do upstream saem quando ele os mergear; o patch
nosso sai quando o upstream tiver o equivalente.

A `main` deste fork acompanha o `main` do upstream (hypermeow) e só acrescenta
as ferramentas: este arquivo, `scripts/regenerar-base-whatsmeow.sh` e
`patches-lugwave/`. Ela **não** leva os PRs aplicados — ninguém a consome, e
aplicá-los ali só criaria uma segunda cópia para manter.

## PRs do upstream carregados

Os patches estão em [`patches-lugwave/`](patches-lugwave), no formato do
`git format-patch`, já portados para a base whatsmeow. Aplicam na ordem do
número do arquivo, misturados com os nossos (ver a seção seguinte): o 0002
depende do 0001 (os dois mexem na mesma struct), e o 0004 e o 0005 vêm
depois do 0003 porque foram aplicados por cima dele.

| # | PR | Título | Head | Autor | Arquivo |
| --- | --- | --- | --- | --- | --- |
| 1 | [#26](https://github.com/purpshell/meowcaller/pull/26) | Bind every offered relay so phone callers don't go deaf after accept (fixes #21, #22) | `3494d987fa8d` | @pedrobartolini | `0001-upstream-pr26-relay-fanout.patch` |
| 2 | [#43](https://github.com/purpshell/meowcaller/pull/43) | engine.go: start inbound media on the offer so a late answer keeps inbound audio | `8b2a046b6396` | @Michsantozz | `0002-upstream-pr43-midia-na-oferta.patch` |
| 4 | [#46](https://github.com/purpshell/meowcaller/pull/46) | engine: an offer gate and an exported hook check | `931b695258ec` | @viktorvillalobos | `0004-upstream-pr46-portao-por-oferta.patch` |
| 5 | [#47](https://github.com/purpshell/meowcaller/pull/47) | engine: a reject from the account's own device does not end an inbound call | `808116a43280` | @viktorvillalobos | `0005-upstream-pr47-reject-de-outro-aparelho.patch` |
| 10 | [#50](https://github.com/purpshell/meowcaller/pull/50) | engine: keep an answered inbound call through an error ack on its accept | `b3c338029b5b` | @sanjuniperodee | `0010-upstream-pr50-erro-no-ack-do-accept.patch` |
| 14 | [#63](https://github.com/purpshell/meowcaller/pull/63) | relay: sign with a cross-region relay's xtoken_id — **já mergeado lá** | `0466cd1cd789` | @purpshell | `0014-upstream-pr63-xtoken-id.patch` |
| 15 | [#74](https://github.com/purpshell/meowcaller/pull/74), parte do 1º commit | engine: answer relaylatency with the callee's own relay — **já mergeado lá** | `3bce7019ccf4` | @adalenv | `0015-upstream-pr74-xlatency.patch` |
| 16 | [#74](https://github.com/purpshell/meowcaller/pull/74), 2º commit | engine: close the call's relay connection when its media ends — **já mergeado lá** | `8be1d6ebe833` | @adalenv | `0016-upstream-pr74-fecha-relay.patch` |

### #26 — liga todos os relays da oferta

Numa chamada 1:1 a lib ligava um único relay da oferta. O aparelho de quem liga
elege o relay dele pelas próprias medições logo depois do accept; quando a
escolha não coincide, a voz de entrada para depois de poucos pacotes. O PR liga
e aloca em **todos** os relays ofertados, transmite para todos, junta a entrada
atrás de um filtro de replay (SSRC, seq), e só responde `relaylatency` de relay
que está na oferta — para a eleição não cair num relay para o qual não temos
token. Chamadas em grupo seguem com um relay só.

O PR traz junto três consertos menores, que vieram com ele: toggle de vídeo só
depois que o `<accept>` saiu; orientação (CVO) carimbada no vídeo de saída;
oferta velha, reentregue da fila offline, ignorada (mais de 90 s).

Aplicou limpo sobre a base: o PR não toca em import do whatsmeow.

### #43 — sobe a mídia de entrada na oferta

O relay só faz a ponte do áudio de quem liga quando a nossa alocação vem logo
depois da oferta. Atender alguns segundos depois deixava só o áudio de saída. O
PR sobe a mídia já no `onOffer`, com a chamada ainda tocando; o `mute_v2` que
chega antes do atender é guardado e o `Answer()` manda o `<accept>` a partir
dele; entre o `Answer()` e o primeiro RTP de entrada, quem chegar por último
marca a chamada como ativa.

O que o port tem de diferente do diff do PR: o import do teste novo reescrito
para `go.mau.fi/whatsmeow`; e o grupo de campos novos de `engineCall`, que
conflitava com os campos do #26, posto depois deles.

**Efeito colateral corrigido pelo patch nosso 0009:** o PR sobe também o
**áudio** (RTP de silêncio e SRTCP) na oferta, e o celular de quem liga conta a
chamada como conectada a partir do áudio que recebe — a recusada aparecia lá como
"ligação efetuada". O 0009 mantém da oferta só o transporte, o allocate e o
keepalive, e segura o áudio até o `Answer()`.

### #46 — portão por oferta (`WithOfferGate`) e `HookError`

Com o #43 a mídia sobe em **toda** oferta de entrada, e quem hospeda a lib não
tinha como recusar uma antes disso. `WithOfferGate(fn)` é consultada no
`onOffer` antes de qualquer coisa — antes de decifrar a chave, do
`<preaccept>` e da mídia — com `CallID`, `From`, `Creator`, `Group` e
`Video`. Recusada, a oferta não deixa rastro: o aparelho fica tão quieto
quanto um whatsmeow sem pilha de chamada, e o `OnIncomingCall` não dispara.
`Client.HookError()` diz se o gancho nos handlers do whatsmeow entrou.

O CRM usa o portão para não subir mídia de oferta de vídeo (a ponte é só de
áudio), de grupo, e acima do teto de chamadas simultâneas do processo; e o
`HookError` para recusar toda oferta da conexão quando o gancho não entrou.

Port: só o import do hypermeow reescrito (`logging.go` e
`offer_gate_test.go`). Aplicou limpo sobre o #43, que mexe no mesmo `onOffer`.
Sem medição com chamada real — o portão é anterior a tudo que fala com o
WhatsApp, e o teste do PR cobre a recusa.

### #47 — o `<reject>` de outro aparelho da conta não encerra a chamada de entrada

Numa chamada de entrada, o `<reject>` que chega a este aparelho vem de outro
aparelho da mesma conta recusando só por si (o autor o viu com
`reason="unavailable"`); quem liga segue chamando e encerra com
`<terminate>`. A lib derrubava a chamada com qualquer `<reject>`. Agora o de
entrada só é logado; a de saída não muda (ali é o contato recusando).

Port: só o import do teste. **Risco:** se o `<terminate>` de uma chamada
recusada por outro aparelho se perder, a mídia fica de pé até quem hospeda a
lib a encerrar — no CRM, a rede de segurança (prazo da linha e varredura); e
o CRM, enquanto a linha dele der a recusa como desfecho, encerra a mídia
localmente junto com ela. **Não validado com chamada real**: que a recusa da
conta inteira chega aos irmãos como `<terminate reason="rejected_elsewhere">`
(e não como `<reject>`) é o que o CRM supõe e o que a chamada real tem de
confirmar.

### #50 — a chamada de entrada já atendida não cai com o ack de erro do `<accept>`

Num número de WhatsApp Business em **coexistência** (app + Business Platform), a
Meta mantém um aparelho hospedado na conta, `<lid>:99@hosted.lid`, que recusa
**toda** chamada de entrada vinda de celular — o #47 já impede que esse
`<reject>` encerre a chamada. Atendida a chamada, o servidor responde ao nosso
`<accept>` com `<ack class="call" error="500">`, mas quem liga **recebeu** o
accept: o celular dele mostra a chamada conectada e fica em "reconectando"
quando a lib derruba a mídia (o `onCallAck` encerrava a chamada com qualquer ack
de erro). Chamada vinda do WhatsApp Desktop de quem liga não é recusada pelo
aparelho hospedado e não leva o ack de erro.

Agora o ack de erro de uma chamada **de entrada 1:1 cujo `<accept>` já saiu** é
só logado (código e tipo do ack, sem JID) e a chamada segue. Para o caso
contrário — o erro querer dizer que o accept não pegou —, um guarda espera
`acceptErrorAckGrace` (6 s): sem áudio de entrada decodificado depois do ack
(o de antes não conta), a chamada é encerrada com `server:<código>`, como
antes. Chamada tocando, de saída e de grupo não mudam. O PR foi separado do #49
a pedido nosso, com o guarda que sugerimos lá.

Port: o `CHANGELOG.md` fica de fora (o do fork não tem o contexto do hunk), e
o bloco novo do `engine.go` fica depois das funções do 0009 — conflito só de
posição. O `recover()` da goroutine do guarda é o patch nosso 0011.

**Riscos:** quem liga no **mudo** na hora do accept pode não mandar áudio nos
primeiros 6 s, e o guarda encerraria uma chamada que pegou — perguntado no PR.
**Sem medição nossa com chamada real**: nenhum número nosso roda coexistência
com chamada pelo QR. O autor validou ao vivo (Android, iPhone e macOS como quem
liga); o guarda em si, só pelo teste de unidade (`accept_error_ack_test.go`).

### #63 e #74 — trazidos do `main` de lá sem regenerar a base (30/12/2026)

Os dois já estão no `main` do upstream (07/12 e 29/12/2026). Entram aqui como
patch porque a base ainda é o `c48c3e2`, de 06/09; **saem na próxima
regeneração**, que já os traz.

- **#63**: o relay de outra região traz o token no `xtoken_id`. A lib lia só o
  `token_id`, caía no 0 e assinava o allocate com o token de outro relay; o
  relay recusa com 452, segundo o PR.
- **#74, `xlatency`**: quem liga mede esse mesmo relay em `xlatency`, e a lib
  devolvia 0 ms para ele — o melhor da eleição. Somados, os dois podiam levar a
  chamada para um relay que nos recusou. Agora o valor volta como veio.
- **#74, fechar o relay**: uma leitura parada num relay quieto segurava a
  goroutine da mídia e as conexões (uma por relay da oferta) depois do fim da
  chamada, atendida ou não. Reproduzido aqui com relay local.

**Fica de fora do #74:** responder o `relaylatency` com um único relay, o da
nossa mídia (com o #26 ligamos todos os da oferta); e encerrar a chamada pelo
aviso de "já encerrada" em forma de oferta (o CRM já trata esse aviso e encerra
a mídia com `EndLocal`).

**Sem medição com chamada real**: nunca vimos, nas nossas, um relay de outra
região na oferta.

### A medição que justifica carregar os dois (12/10/2026, staging do CRM)

Chamada de voz recebida numa conexão QR, atendida por uma pessoa pela ponte de
mídia do CRM. Quem liga sempre ouviu o atendente; o problema era a entrada.

| Cenário | Áudio de entrada |
| --- | --- |
| Base pura, atendendo tarde (5,7–19 s depois da oferta) | **0 pacote** em 5 chamadas |
| Base pura, atendendo já na oferta | entram **5 pacotes** (~300 ms) e a voz para |
| Com o #26 e o #43 | **3 chamadas com áudio dos dois lados até o fim** |

Cada PR cobre uma das duas primeiras linhas: o #43 a do atender tardio, o #26 a
dos 5 pacotes. Um sem o outro não resolve.

### Riscos conhecidos

- **O transporte sobe em TODA oferta, atendida ou não** (#43). Cada chamada que
  toca abre sockets, aloca nos relays da oferta — em todos, por causa do #26 — e
  mantém keepalive até a chamada terminar, mesmo que ninguém atenda. É custo de
  rede por chamada tocando, não só por chamada atendida. Desde o 0009 o
  codificador não roda enquanto toca (o áudio espera o `Answer()`).
- ~~**O `audio_duration` do interlocutor passa a contar antes do accept**~~
  (#43) — **resolvido pelo 0009** (17/10/2026, medido com chamada real): com o
  áudio segurado até o `Answer()`, a recusada e a não atendida chegam sem
  `audio_duration`, e a atendida bate com o aceite.
- **O #43 valida o caminho novo só por teste unitário** na parte da passagem
  ordenada pelo lock (palavras do próprio PR); a nossa validação com chamada
  real são as 3 chamadas acima — pouco para chamar de soak.
- **Os dois PRs estão abertos e podem mudar** antes do merge. O que está aqui é
  o head da tabela, não o que vier a ser mergeado.

### Critério de saída

Um PR sai daqui **quando o upstream o mergear** — não antes, e não fica depois.
O script de regeneração cobra isso sozinho: se um patch já está no upstream, ou
não aplica mais, ele **para** e diz qual. Aí:

1. apague o arquivo de `patches-lugwave/` na `main` e tire a linha da tabela;
2. se o patch seguinte dependia dele, refaça-o sobre a nova base
   (`git format-patch`);
3. rode o script de novo.

Para carregar um PR novo: aplique-o sobre a `whatsmeow-base`, commite com
`--author` de quem escreveu, gere o arquivo com
`git format-patch --no-signature --zero-commit -1` em `patches-lugwave/` (o
prefixo numérico define a ordem), e documente-o aqui — PR, head, o que resolve,
a medição e os riscos.

## Patches nossos (não são PRs do upstream)

| # | Título | Autor | Arquivo |
| --- | --- | --- | --- |
| 3 | Encerrar só local (`Call.EndLocal`) e o `<accept>` de outro aparelho da conta encerra a chamada de entrada | Lugwave | `0003-lugwave-encerrar-local.patch` |
| 6 | `recover()` nas goroutines de mídia e nos ganchos do whatsmeow | Lugwave | `0006-lugwave-recover.patch` |
| 7 | Testes do código de vários relays: fanout, filtro de replay e filtro de `relaylatency` | Lugwave | `0007-lugwave-testes-relays.patch` |
| 8 | O lock do engine não fica preso depois de um panic de parse; a guarda não espera por ele para sempre; avisos sem o número | Lugwave | `0008-lugwave-lock-apos-panic.patch` |
| 9 | O áudio de saída da chamada recebida espera o `Answer()` (`WithInboundEarlyMedia`) | Lugwave | `0009-lugwave-audio-ate-atender.patch` |
| 11 | `recover()` na goroutine do guarda do #50 | Lugwave | `0011-lugwave-recover-guarda-pr50.patch` |
| 12 | SRTCP de um SSRC fora dos streams da chamada vai para Debug; o Warn fica para HMAC que não confere | Lugwave | `0012-lugwave-srtcp-ssrc-desconhecido.patch` |
| 13 | Opus nativo nas chamadas 1:1 de áudio (`WithAudioCodec`): capability sem o índice 31, `voip_settings` no `<accept>` e gopus no lugar do MLow | Lugwave | `0013-lugwave-opus-nativo.patch` |
| 17 | A conexão que completa depois do fim da chamada também fecha; `recover()` no fechamento; fim normal da mídia em Debug | Lugwave | `0017-lugwave-conexao-tardia.patch` |

As seções abaixo até "Por que não adotamos o hypermeow" são do 0003; o 0006, o
0007, o 0008, o 0009, o 0011, o 0012, o 0013 e o 0017 estão nas seções seguintes
a ele.

Aplica depois dos dois PRs (mexe no `engine.onAccept` e no `livecall.go`, que
eles não tocam nesses pontos).

### O que faz

1. **`Call.EndLocal(reason string) error`** — `finishCall` sem stanza nenhuma:
   a mídia para, o `OnEnd` dispara com o motivo dado (vazio vira `"local"`), e
   nem quem liga nem os outros aparelhos da conta veem nada. Idempotente: numa
   chamada que já acabou não faz nada e o `OnEnd` não dispara de novo.
2. **`engine.onAccept`** — o `<accept>` de uma chamada de **entrada** 1:1 que
   vem de **outro aparelho da própria conta** encerra a chamada aqui,
   localmente, com o motivo `accepted_elsewhere`. "Outro aparelho da própria
   conta" é: mesmo usuário e servidor de um dos JIDs da conta (o de telefone
   ou o LID) com `Device` diferente do nosso — o celular é o device 0, um
   aparelho conectado nunca é.

Não muda: o caminho de saída (o `<accept>` de uma chamada que nós fizemos segue
sendo "o peer atendeu"), chamada em grupo, e chamada que este aparelho já
atendeu.

### Por quê

Com o #43 a mídia sobe em **toda** oferta e a lib não tem teto de tempo: ela só
para no `finishCall`. E a lib só sabia encerrar falando com o WhatsApp —
`Reject` manda `<reject>`, `Hangup` manda `<terminate>`. Para o CRM isso deixava
dois casos sem saída segura:

- **a chamada que ninguém atendeu pelo CRM e cujo `<terminate>` se perdeu.** A
  mídia ficava de pé até o restart. Cancelá-la com `Reject`/`Hangup` é mandar
  um sinal numa chamada que pode estar viva em outro lugar — ainda tocando no
  celular do cliente (ele pararia de tocar; quem liga veria "recusada") ou já
  em conversa nele. Com `EndLocal` o CRM cancela a mídia e não manda nada;
- **a chamada atendida no celular pareado.** A lib ignorava o `<accept>` de
  toda chamada que não fosse de saída; a mídia só parava se o
  `<terminate reason="accepted_elsewhere">` do servidor chegasse. Se ele se
  perdia, a lib transmitia silêncio ao relay durante a conversa inteira do
  celular.

### Riscos conhecidos

- **Não validado com chamada real.** Os testes são de unidade
  (`end_local_test.go`); que o WhatsApp entrega aos aparelhos irmãos o
  `<accept>` de quem atendeu, e com que `from`, foi lido no CRM (o evento
  `CallAccept` já é tratado lá como "atendida no aparelho"), não medido aqui.
- Se a comparação de JID falhar para algum formato de `from` que não previmos,
  o comportamento é o de antes (o accept é ignorado) — o erro é para o lado
  seguro.
- `EndLocal` numa chamada que este aparelho **atendeu** deixa o outro lado numa
  ligação muda até ele desistir: para chamada em conversa o certo continua
  sendo `Hangup`.

### Critério de saída

Sai quando o upstream tiver um encerrar local e tratar o accept de outro
aparelho da conta — por PR nosso ou de outra pessoa. **Vale propor ao
upstream**: o #47 (o `<reject>` de outro aparelho da conta não encerra a
chamada de entrada) é do mesmo assunto, e os dois juntos fecham o ciclo de vida
da chamada de entrada num aparelho conectado.

## 0006 — `recover()` nas goroutines de mídia e nos ganchos do whatsmeow

Um processo que hospeda a lib costuma levar muitas sessões do whatsmeow — no
CRM, todas as conexões de todas as empresas. Um panic numa goroutine que o Go
não recupera derruba todas elas, não só a chamada. O whatsmeow recupera panic
em handler de **evento**, mas não em handler de **nó** (o gancho `<ack>`/`<call>`
da lib roda numa goroutine crua da fila de handlers dele), e nada recuperava as
goroutines que a mídia sobe.

O que muda (`panic_guard.go`, e um `defer` em cada ponto):

- toda goroutine de uma chamada — `runMedia`, envio, keepalive, vigia de
  silêncio, RTCP, mixer de grupo — recupera o panic, loga com a pilha (nível
  erro) e **encerra a chamada** com o motivo `media_panic`
  (`EndReasonMediaPanic`), numa goroutine nova: quem entrou em panic pode
  estar segurando o lock do engine, e a guarda não pode travar nele;
- o encerramento segue a regra do `EndLocal`: chamada de **entrada ainda
  tocando aqui** (ou na sala de espera do grupo) acaba só localmente — pode
  estar tocando nos outros aparelhos; chamada **atendida aqui** e toda chamada
  **de saída** levam também o `<terminate>`, para o outro lado não ficar numa
  ligação muda;
- a ligação a um relay que entra em panic vira "relay não conectou"; o leitor
  de um relay do fanout que entra em panic vira "aquele relay caiu" (os
  outros seguem);
- o gancho `<call>` que entra em panic devolve o nó ao handler do próprio
  whatsmeow (que manda o ack e gera o evento de sempre); o `<ack>` só loga;
- o handler de eventos da lib recupera o próprio panic: sem isso, o recover do
  whatsmeow pularia os handlers que o hospedeiro registrou depois do dela.

**O que o 0006 NÃO cobre:** as goroutines que o **pion** sobe por dentro (DTLS,
SCTP, DataChannel — o laço de leitura do `dtls.Conn`, os temporizadores e o
`readLoop` da associação SCTP). Elas não são da lib, e um panic numa delas
ainda derruba o processo. O que a lib protege é a chamada ao pion
(`relay.ConnectRelayMedia` e o `Recv` de cada relay), não o que o pion faz em
goroutine própria.

**Riscos conhecidos:** um panic com o lock do engine seguro deixaria o lock
preso — o processo sobrevive, mas as chamadas daquela conexão param (e, como o
handler de eventos da lib espera o lock, o despacho de eventos daquela conexão
também). O 0008 tira desse caminho o que pode dar panic (o parse de dado da
rede) e faz as guardas sondarem o lock em vez de esperarem por ele. Os testes
(`panic_guard_test.go`) provocam panics de verdade (escrita em mapa nil,
ponteiro nil) nas guardas; não há como provocar um panic dentro do `runMedia`
sem relay de verdade.

**Critério de saída:** quando o upstream tiver recover equivalente.

## 0007 — testes do código de vários relays

O #26 trouxe três peças sem teste automatizado — a lib as marca "NOT
VALIDATED: live-relay only". O 0007 testa as três (`relay_fanout_test.go`):

- **fanout**: contra relays **locais** que falam a mesma pilha (UDP, DTLS,
  SCTP, DataChannel pré-negociado — `relay.ConnectRelayMedia` de verdade): o
  envio vai a todos, o allocate de cada relay vai só a ele, o envio de grupo
  só ao primeiro, a entrada de todos é juntada, um relay que cai não derruba a
  chamada e o último que cai fecha o fanout; e o `connectAndAllocateAll` liga
  cada endpoint distinto da oferta (o FNA primeiro, numa chamada de entrada),
  pula o duplicado e o que não tem token, e manda a cada relay o allocate com
  o token dele;
- **filtro de replay** (SSRC, seq): a segunda e a terceira cópias caem, outro
  SSRC é outro fluxo, colisão de slot no anel de 1024 e a volta do seq;
- **filtro de `relaylatency`**: só se responde relay que está na oferta; sem
  oferta para comparar, responde-se tudo (o comportamento de antes); chamada de
  saída não responde.

A única linha de código fora de teste: o `onRelayLatency` passa a enviar pelo
`transmitCallNode`/`nextCallNodeID` do engine — que, com um whatsmeow de
verdade, são exatamente o `SendNode`/`GenerateMessageID` de antes — para o
teste ver o que foi respondido. **O que estes testes não dizem:** que os relays
do WhatsApp nos aceitam; isso continua sendo só chamada real.

## 0008 — o lock do engine depois de um panic

Por cima do 0006, da revisão independente do CRM:

- o que vem da rede — `voip_settings`, `capability`, `<relay>`, atributos do
  `mute_v2` — é parseado **antes** de pegar `e.mu` no `onOffer`, `onAccept`,
  `onCallAck` e `onCallRaw`. Era parseado com o lock seguro e sem `defer`: um
  panic ali deixava o lock preso para sempre. (`applyVoipSettingsCodec` vira
  `voipSettingsCodec`, que só devolve o codec.) Os trechos de grupo não foram
  revistos um a um — o CRM recusa oferta de grupo no portão;
- `abortAfterPanic` e as guardas dos handlers sondam `e.mu` com `TryLock` por
  até 1 s; sem conseguir, logam em nível erro `engine lock still held after a
  panic … restart the host process` e seguem, em vez de ficar paradas no
  `Lock`;
- o handler de eventos só formata o tipo do evento no recover, não a cada
  evento;
- os dois avisos de rekey levam o `peer_lid` mascarado (`maskJID`, só os 4
  últimos dígitos) — aviso sai no log de produção de quem hospeda a lib.

Testes em `panic_lock_test.go`.

## 0009 — o áudio de saída da chamada recebida espera o `Answer()`

Por cima do #43 (e de todos os anteriores).

### O que faz

Na chamada **recebida 1:1**, o padrão passa a ser `EarlyMediaHoldAudio`: da
oferta, a lib mantém o que o relay precisa para fazer a ponte do áudio de quem
liga num atender tardio — transporte (DTLS/SCTP/DataChannel), allocate em todos
os relays e o keepalive allocate+ping de 1 Hz — e **segura o RTP de áudio e o
SRTCP até o `Answer()`**; a entrada segue sendo lida. No `Answer()` o envio
começa do zero (primeiro número de sequência, primeiro timestamp). O `<accept>`
adiado volta a sair do `mute_v2` de quem liga, que agora chega **depois** do
`Answer()` (a ordem de antes do #43); se ele não vier em 3 s, o `<accept>` sai
mesmo assim, com aviso no log.

`WithInboundEarlyMedia(fn)` escolhe por oferta; `EarlyMediaFull` é o #43 como
proposto (áudio desde a oferta) e fica **só como rollback**. Saída e grupo não
mudam. Logs: a liberação no `Answer()` e o primeiro RTP/SR enviado e recebido
levam `since_offer_ms`/`since_answer_ms` (Info). Única mudança fora disso: o
`sendAccept` passa pelo `transmitCallNode` do engine — com um whatsmeow de
verdade, o mesmo `SendNode` de antes — e pelo `GenerateRequestID` de sempre.

### Por quê

O celular de quem liga começa o relógio da chamada quando o nosso áudio chega:
nas chamadas reais de 17/10/2026 (Android 2.26.40.76) o `audio_duration` do
`<terminate>` bateu, ao milissegundo, com o tempo desde o `mute_v2` dele, que
saía ~0,7 s depois da oferta — o `<preaccept>` (em +3 ms) não era o gatilho, e
o primeiro sender report nosso só sai em +1,5 s. Com o #43, a recusada vinha com
`audio_duration="13328"` e aparecia como "ligação de voz efetuada"; a não
atendida com `44745`; a atendida com ~15 s a mais que o CRM; e o aparelho
pareado dizia "atendida em outro dispositivo".

### A medição (17/10/2026, staging do CRM, quem liga com WhatsApp Web conectado)

| Chamada | Resultado com o 0009 |
| --- | --- |
| atendida pelo CRM | `mute_v2` de quem liga 0,48 s **depois** do `Answer()`; `<accept>` adiado saiu dele; primeiro RTP de entrada 311 ms depois do `Answer()`; áudio dos dois lados (entrada 9,54 s em 18 s); duração no celular igual à do CRM |
| recusada pelo CRM | `<terminate>` **sem** `audio_duration` (antes: 13328); "não atendida" em quem ligou, "chamada de voz perdida" no pareado (antes: "atendida em outro dispositivo") |
| quem ligou desistiu aos 13 s | `<terminate>` sem `audio_duration` (antes: 44745); a mídia parou na hora |
| atendida no celular pareado | `terminate accepted_elsewhere`, a mídia parou na hora |

O A/B foi feito com uma branch experimental (tag
`lugwave-exp-audio-ate-atender-1`) que também tinha "segurar só o RTP" e "nada
antes do atender" — removidas por não servirem para nada depois da medição.

### Riscos conhecidos

- **O fallback de 3 s não foi exercitado** com chamada real: o `mute_v2` veio
  sempre em ~0,5 s. Se um aparelho não mandar `mute_v2`, o `<accept>` sem ele é
  território não medido.
- Uma amostra: um aparelho de quem liga (Android 2.26.40.76), uma rede. iPhone e
  WhatsApp Desktop como quem liga não foram medidos.

### Testes

`early_media_hold_test.go`: a mídia de verdade contra um relay local (o
`fakeRelay` do 0007) conta STUN, RTP e RTCP antes e depois do `Answer()` nos dois
modos; o padrão sem a opção; o `<accept>` no `mute_v2` depois do `Answer()`, o
fallback sem `mute_v2` e nenhum fallback no rollback.

### Critério de saída

Sai quando o upstream tiver o equivalente — o #43 com o áudio segurado até o
`Answer()`, ou uma opção para isso. **Vale propor no próprio #43**: é a resposta
à pergunta que deixamos lá ("o que quem liga vê durante o toque").

## 0011 — `recover()` na goroutine do guarda do #50

O #50 sobe uma goroutine por ack de erro (`guardAcceptErrorAck`), que espera 6 s
e pode encerrar a chamada. Ela ganha o mesmo `defer e.recoverMedia` das outras
goroutines de uma chamada (0006): um panic ali loga com a pilha e encerra a
chamada, em vez de derrubar o processo e com ele todas as conexões.

**Critério de saída:** sai junto com o 0010, quando o upstream mergear o #50 —
ou antes, se o upstream ganhar recover equivalente.

## 0012 — SRTCP de SSRC desconhecido não é falha de autenticação

O laço de recepção logava `peer SRTCP failed authentication` (Warn, uma vez por
chamada) para duas coisas diferentes:

- o pacote cujo SSRC **não é de nenhum participante** — o registry não acha o
  receptor e devolve falha **sem testar o HMAC**;
- o pacote de SSRC conhecido cujo **HMAC não confere** (chave errada, ou pacote
  adulterado).

O primeiro caso foi o visto no CRM, uma vez, com `ssrc=1`, no aceite da primeira
chamada de saída real (12/10/2026). SSRC 1 não sai da derivação HKDF dos
participantes: é RTCP de fora do plano de streams (provavelmente do relay), e o
RTP, com chaves da mesma derivação, autenticou a chamada inteira. O pion/srtp não
participa desse caminho.

Agora o registry diz por que recusou (`unprotectSRTCP`; o `UnprotectSRTCP`
exportado segue com a mesma assinatura, por cima dele). SSRC desconhecido vai
para **Debug**, uma vez por chamada, com o evento de diagnóstico `unknown_ssrc`;
HMAC que não confere num SSRC conhecido segue **Warn**, como antes. Nenhum
pacote passa a ser aceito ou descartado de outro jeito — só muda o nível do log.

Teste: `srtcp_unknown_ssrc_test.go` (pacote válido, HMAC adulterado no SSRC do
participante, e o mesmo pacote com `ssrc=1`).

**Critério de saída:** quando o upstream separar os dois casos — vale propor lá,
é uma mudança pequena e sem efeito em quem não lê o log.

## 0013 — Opus nativo nas chamadas 1:1 de áudio (`WithAudioCodec`)

### O que faz

Uma opção nova, `WithAudioCodec(func(AudioCodecRequest) AudioCodec)`, escolhe por
chamada 1:1 de áudio o codec que **este** aparelho negocia: `AudioCodecMlow` (o
padrão, e o de toda chamada sem a opção) ou `AudioCodecOpus`, o Opus padrão do
WhatsApp, no PT 120 com relógio RTP de 16 kHz e pacote de 60 ms. É o mesmo
enquadramento RTP do MLow: timestamps, playout e cadência não mudam.

A escolha é feita antes de sair a primeira stanza e vale para a chamada inteira
(`engineCall.wire`). Com Opus:

- o `<offer>` (originar) e o `<preaccept>` vão com a capability **sem o índice 31**
  (`use_mlow_codec_v1`): o byte 5 do blob passa de `0xbb` para `0x3b`
  (`signaling.CapabilityStandardOpusOffer`/`…Preaccept`);
- o `<accept>` passa a levar a capability sem o índice 31 **e** o
  `<voip_settings uncompressed="1">` com `use_mlow_codec_v1=false` e
  `enable_48khz_rtp_clock=false` (`signaling.StandardOpusVoipSettings`). O `<accept>`
  de MLow continua **sem** capability, como antes;
- o laço de mídia troca o `MlowEncoder`/`MlowDecoder` por um encoder e um decoder
  **gopus** (`thesyncim/gopus v0.1.1`, Go puro, a mesma versão que o CRM já usa na
  ponte): 60 ms, 16 kHz, mono, VoIP, 24 kbps. O decoder nunca falha: pacote recusado
  vira um quadro de silêncio, como no MLow, e aceita pacote de 120 ms.

Grupo, link de chamada e vídeo **ficam sempre em MLow**, diga a opção o que disser:
o codec do grupo é por participante, e o blob de vídeo sem MLow não foi validado.

O campo `engineCall.codec`, que o upstream preenche a partir do `<voip_settings>` do
servidor, continua só sendo logado. Este patch não o usa.

### Por quê

O CRM transcodifica cada quadro: Opus do navegador ⇆ PCM ⇆ MLOW. Medido em
15/11/2026 (`golang:1.26`, `--cpus=1.5`, `GOMAXPROCS=1`, EPYC 9354P):

| por quadro de 60 ms | tempo |
| --- | ---: |
| a ponte inteira hoje (`BenchmarkQuadroDaPonte` do CRM) | 6,40 ms ≈ 10,7% de um núcleo |
| MLOW encode | 5,63 ms (3.852 alocações, 1,65 MB) |
| MLOW decode | 0,16 ms |
| Opus encode 60 ms (gopus) | 0,52 ms (1 alocação) |
| Opus decode 60 ms (gopus) | 0,04 ms |

Com Opus nativo a ponte cai para ~1,2 ms por quadro (~2% de um núcleo; a soma das
partes medidas). O MLOW encode sozinho é ~86% do custo de hoje.

O mecanismo vem do `oxidezap/whatsapp-rust` (MIT, só leitura, nunca dependência):
`wacore/src/stanza/call.rs` (`CAPABILITY_INDEX_MLOW_V1 = 31`,
`without_mlow_capability`, `standard_opus_voip_settings`) e
`voip_control/signaling_plan.rs` (`build_answer_signaling`). Lá foi validado com
chamada real Android ↔ CLI nos dois sentidos (PR #1050, 17/07/2026). A causa raiz que
esse PR registra é a razão do `voip_settings`: limpar o bit troca só o **encoder** do
Android, e o decoder dele só sai do MLow com o overlay no `<accept>`.

A regra do cliente oficial, que o whatsapp-rust reproduz em
`mlow_after_peer_capability`, é que o MLow só vale se o aparelho local **e** todo peer
anunciam o índice 31. Quem o limpa leva a chamada inteira para o Opus, qualquer que
seja o anúncio do outro lado.

### Testes

- `signaling/standard_opus_test.go`: os bytes dos dois blobs, a leitura do índice 31
  (`CapabilityHasMlow`, inclusive blob truncado e de outra versão) e o preaccept com
  blob escolhido;
- `opus_codec_test.go`:
  - o codec vai e volta a 60 ms;
  - o payload Opus não é tomado por DTX/priming pela camada RTP;
  - o decoder aceita pacote vazio, lixo e 120 ms;
  - as fábricas escolhem o codec certo;
  - a opção, o preaccept e o `<accept>` seguem o codec (o MLow igual a antes), e o
    overlay é lido como Opus pelo `ParseVoipSettings`;
  - uma chamada em Opus sobe a mídia contra o relay local e manda RTP de áudio.

### Riscos conhecidos

- **Nenhum teste diz que o WhatsApp aceita.** A prova de terceiros é só Android
  recebendo. iPhone, Desktop e Web estão sem medição, e também a chamada **originada**
  em Opus (o caminho de saída do whatsapp-rust só funcionou em 23/10/2026, #1098).
- O `<accept>` do Opus leva capability, e o do MLow foi deixado sem ela de propósito
  ("capability+both-rates fails"). Aqui ele vai com **uma** taxa só, como o do
  whatsapp-rust, mas só a chamada real confirma.
- Uma chamada 1:1 em Opus que vire grupo no meio continua decodificando Opus. O CRM
  recusa grupo no portão (#46).

### Critério de saída

Sai quando o upstream tiver caminho de mídia Opus (issue #14). Validado com chamada
real, vale propor lá: o dono já respondeu no #14 que há clientes que rejeitam MLow.

## 0017 — a conexão que completa depois do fim da chamada

Em volta do fechamento do #74 (0016), três pontos:

- a chamada que acaba, ou o prazo de 12 s que vence, enquanto um relay ainda
  está conectando deixava sem dono a conexão que completasse depois. Agora ela é
  fechada ao completar;
- o fechamento pelo fim do contexto roda numa goroutine crua
  (`context.AfterFunc`): ganha `recover()`, como as do 0006;
- o laço de mídia agora volta em todo fim de chamada, e `media ended` sairia em
  Warn em toda chamada normal. Quando a causa é o fim da chamada, a linha é
  `media stopped with the call`, em Debug.

Testes em `relay_release_test.go`, contra relay local. **Não validado com
chamada real. Não conferido:** se a conexão a um relay que nunca responde é
largada em algum momento pelo pion — a lib só deixa de esperar por ela.

**Critério de saída:** quando o upstream fechar a conexão atrasada. Vale propor.

## Por que não adotamos o hypermeow

Desde 06/09/2026 o meowcaller importa o hypermeow — um fork do whatsmeow, do
mesmo autor. O commit que fez a troca diz textualmente *"No code changes"*: foi
reescrita de caminho, por conveniência de infraestrutura do autor, não mudança de
API. Nós verificamos: desfeita a reescrita, o `main` compila, passa no `vet` e
passa na suíte de testes contra o whatsmeow.

O whatsmeow é a base de toda a mensageria de todas as empresas do CRM. O
hypermeow tem 4 migrações de banco a mais (a mudança é de mão única por conexão
— voltar exigiria repear cada número por QR), não tem release publicado (todas
as versões estão retratadas, "use @main") e tem mantenedor único. Trocar isso
para viabilizar chamada de voz seria o rabo abanando o cachorro.

## Como regenerar

```bash
git checkout main
./scripts/regenerar-base-whatsmeow.sh [versão-do-whatsmeow]
```

O script, rodado a partir da `main`:

1. busca o upstream e recria a `whatsmeow-base` sobre o `main` dele;
2. refaz a reescrita de import, pina a versão do whatsmeow que o CRM usa e roda
   **build, vet e a suíte de testes** — o canário de que o meowcaller passou a
   depender de algo que só existe no hypermeow;
3. commita a base e aplica cada `patches-lugwave/*.patch` com `git am`, um
   commit por patch, **parando** se algum já estiver no upstream ou não aplicar;
4. roda build, vet e testes de novo, agora com os patches.

A versão do whatsmeow tem de ser a mesma que `apps/api/go.mod` do CRM pina.

Subir só o whatsmeow, sem regenerar, também é commit comum no topo da
`whatsmeow-base`: `go mod edit -require=go.mau.fi/whatsmeow@<versão>`, `go mod
tidy`, build, vet e `go test -race ./...`, tag nova — foi assim em 23/10/2026
(0722 → `b2b1e71`). Na `main`, troque junto o padrão do
`regenerar-base-whatsmeow.sh`, para a próxima regeneração não voltar à versão
velha. Os comentários `Source of truth` do código apontam para permalinks do
whatsmeow no commit em que o upstream os escreveu: não são a versão pinada, e
não se mexe neles.

Regenerar recria a branch, então publicá-la é um `git push -f origin
whatsmeow-base`. **Antes disso, todo commit que algum `go.mod` do CRM pina tem
de ter tag**: a pseudo-versão só resolve (fora do cache do proxy) enquanto o
commit for alcançável por alguma branch ou tag, e o CRM em produção pode estar
pinado num topo antigo.

As tags são `lugwave-v0.0.N`, uma por topo que o CRM pinou, em ordem:

| Tag | Commit | Quem pina |
| --- | --- | --- |
| `lugwave-v0.0.1` | `a57027d` | produção desde a 1.50.18 (#26 e #43) |
| `lugwave-v0.0.2` | `101663a` | rascunhos #3366/#3367 do CRM (+ encerrar local) |
| `lugwave-v0.0.3` | `26f53bf` | primeira versão do #3459 do CRM (+ #46, #47, recover e testes) |
| `lugwave-v0.0.4` | o topo seguinte de 16/10/2026 | #3459 do CRM depois da revisão (+ 0008) |
| `lugwave-v0.0.5` | o topo de 17/10/2026 | release 1.50.20 do CRM (+ 0009, o áudio espera o `Answer()`) |
| `lugwave-v0.0.6` | o topo de 23/10/2026 | PR #3646 do CRM (o whatsmeow sobe de 0722 para `b2b1e71`, o `main` de 17/10/2026; nenhum patch muda) |
| `lugwave-v0.0.7` | o topo de 30/10/2026 | o CRM antes do 0012 (+ #50 e 0011, o ack de erro do `<accept>` na coexistência) |
| `lugwave-v0.0.8` | o topo de 06/11/2026 | o CRM antes do 0013 (+ 0012, o SRTCP de SSRC desconhecido em Debug) |
| `lugwave-v0.0.9` | o topo de 16/11/2026 | a produção até a 1.51.9 (+ 0013, o Opus nativo por `WithAudioCodec`, desligado por padrão) |
| `lugwave-v0.0.10` | o topo de 30/12/2026 | o CRM a partir deste topo (+ #63 e partes do #74, o relay de outra região e a conexão que fecha com a chamada, e o 0017) |

Fora da sequência, `lugwave-exp-audio-ate-atender-1` segura o topo da branch
experimental `exp/segurar-audio-ate-atender`, que só a branch homônima do CRM
pinou para o A/B de 17/10/2026; nenhuma branch de release a usa.

O prefixo `lugwave-` é de propósito: não é uma versão semver do módulo para o
Go, então a tag só segura o commit e não muda como o CRM o referencia (segue
pela pseudo-versão `v0.0.0-<data>-<sha12>`). Ao pinar um topo novo no CRM,
crie a tag seguinte nele e empurre (`git push origin lugwave-v0.0.N`).

Entre uma regeneração e outra, um PR novo pode entrar como commit comum no topo
da `whatsmeow-base` (push normal, sem `-f`) — foi assim que o #26, o #43 e o
patch nosso do encerrar local entraram em 12/10/2026 —, desde que o patch
correspondente vá junto para `patches-lugwave/` na `main`.

## Como o CRM consome

```
// apps/api/go.mod
replace github.com/purpshell/meowcaller => github.com/lugwave/meowcaller v0.0.0-<data>-<sha12>
```

A versão é a pseudo-versão do commit do topo da `whatsmeow-base`: o `replace`
não aceita SHA puro. Para obtê-la:

```bash
go list -m -f '{{.Version}}' github.com/lugwave/meowcaller@<sha>
```

A linha `module` continua sendo a do upstream, então o `replace` clássico de fork
funciona e nenhum import do nosso lado muda.

## Contribuir de volta

Conserto ou medição nossa que sirva ao projeto de origem **vai para o upstream**,
não fica aqui. Conserto que entra lá é conserto que não mantemos. A medição
acima é material para comentar no #26 e no #43.

Ver `docs/upstreams.md` no monorepo do CRM.
