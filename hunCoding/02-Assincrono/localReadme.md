#### Dados Assícronos em GoLang GouRoutines

#### 01 Aula Ponteiros

https://www.youtube.com/watch?v=FLIWsfS9gTg&list=PLm-xZWCprwYQz7Di62Z93zGHyLC-HkFpb

https://github.com/HunCoding/golang-basics/tree/main/ponteiros

## 02 Aula Go Routines Concorrencia Paralelismo Threads

# Como funcionam as GOROUTINES, concorrência/paralelismo e threads - GoLang Assíncrono #go #async

https://www.youtube.com/watch?v=PMM5Fia9O4g&list=PLm-xZWCprwYQz7Di62Z93zGHyLC-HkFpb&index=3

Hoje falamos sobre as tão usadas e queridas, goroutines. Com elas temos infinitas possibilidades de utilização e de possíveis melhorias em performance ja que quando se trata de goroutines, estamos falando tambem de concorrência

#### 02B Aula Colocando a mão na massa com as GOROUTINES! - GoLang Assíncrono #go #async #goroutine

https://www.youtube.com/watch?v=jDb_cinrDYA&list=PLm-xZWCprwYQz7Di62Z93zGHyLC-HkFpb&index=3

Depois do video passado super teorico, hoje aprendemos a usar as goroutines no nosso código. Com elas temos infinitas possibilidades de utilização e de possíveis melhorias em performance ja que quando se trata de goroutines, estamos falando tambem de concorrência.

https://github.com/HunCoding/golang-asynchronous

# 01Exemplo sem GoRoutines

# 02Exemplo com GoRoutines

# 03Exemplo >GouRoutines com diferentes variantes For Functions Call

# 04Exemplo Função anonima com GoRoutines

# 05Exemplo como fazer com q Varias GoRoutnes printasse o mesmo Valor ?

Neste caso usaremos ponteiros

# 06Exemplo de Client-Server

/**Imagine que temos um servidor e queremos executar várias tarefas em concorrencia ou seja varias conexoes\*/
/**Para vermos temos que instanciar mais de 1 terminal*/
/\*\*1 NO server e outro no client, e veremos o Server trabalhar*/

# No Client

/**Criaremos uma função mustCopy() q temos Writer, quem é o Write é StOut, ou seja a saida
do terminal */
/*Ou seja pega o que vem lado do Server "responce from server" e Lança no Teminal do Cliente**/

# saida

responce from server  
responce from server  
responce from server  
responce from server  
responce from server

E se tivermos VARIOS CLIENTES conectados no terminal ?

/**Se abrimos ouitro terminal no Cliente e rodarmos , ele rodará mais imprimirá Porque?\*/
/**Porque temos 1 Serve q emite 1 conexão e codigo fica travado\*/

Caso, paremos o terminal onde esta printando, o que n\ao printa passa a printar. Ou seja como so tinhamos 1 conexão e assim que ela pára, ele automaticamente cuida da outra.

# NO serve o HangleConn() esta preso dentro do FOR por Não ser uma GoRoutine

# Obs. Imagem 07

handleConn(conn)

## Como fazer com que haja mais de 1 conexão ao mesmo tempo? É ai que entra a GoRoutine

/\*_Agora para cada conexão criada bo SERVER dentro FOR, ele cria um GoRoutine e Espera para Criar Outra GoRoutine_/

# Obs. Imagem 07B e 7C mostra a Concorrencia funcionando pela GoRoutine

    go handleConn(conn)

#### Aula03 Mutex

https://github.com/HunCoding/golang-asynchronous/tree/main/mutex

# imagem 01

/**Usaremos Mutex quando queremos compartilhar a mesma variavel com varias GoRoutines e ter o valor iqual a todas, muito parecido com Ponteiro e GoRoutines\*/
/**Imagine 1 variavel normal sem ser o channel e 10 goRoutines ficam escrevendo e lendo concorrentemente, é Mutex q garante a segurança da atruibuição de valores, pois sem ele concorrentemente cada GoRoutine teria um valor diferente*/
/\*\*O que o Mutex faz: Ele fecha(Bloqueia) a variavel impedindo que outra GoRoutine leia enquanto alguem estiver atribuindo valor nesta variavel, com isto é feito um bloqueio onde somente 1 GoRoutine por escrever e ler por vez.*/

# Imagem 01B

/_Qual a diferença entre Channel e Mutex?, pois o Mutex parece com channels, mas não são_/
/**Channels passam copias de valores\*/
/**Channels trabalham com GoRoutines*/
/\*\*Channels trabalham com Assícronos usando Buffer entre GoRoutines*/

/**MUTEX, trabalha com Caches\*/
/**MUTEX, trabalha com Estado de uma variavel*/
/\*\*MUTEX é um Concurrent Safe fazendo que um varial Mutex poder ser ALTERADA apenas por 1 GoRoutine por vez*/

# Imagem 02

/**Usaremos MUTEX em caso de REUNITLIZAÇÃO de valores entre GoRoutine\*/
/**Sync.MUTEX Disponibiliza acesso exclusivo p recursos compartilhados, ou seja mais de uma variavel pode LER ao mesmo tempo. \*/

/\*_Seção Critica pode ser usar de 2 formas, uma delas é com defer _/

## Sintax

mu.lock()
localVariavel += amount
mu.Unlock()

# ou Neste ex, o defer será o ultimo a execultar no seu codigo

mu.Lock()
defer mu.Unlock()
localVariavel -= amount

# Imagem 03

/\*_Sync.RMutexm permite q várias GoRoutine LEIAM ao mesmo tempo, mas somente 1 vai GRAVAR_/

## Sintax

/**Cria o lock, lê o valor(return) e libera o lock do Mutex\*/
/**O Ideal seria criar um GetBalance e comportilhar entre as GoRoutines\*/
mu.RLock()
defer mu.RUnlock()
return localBalance

#### Aula04 Channels

/**Channels é a forma q temos de compartilhar dados entre as GoRoutines\*/
/**Channels é usado para organizar a execução de GoRoutines*/
/\*\*No Exemplo de GoRoutines e Ponteiros tinhamos a situação q assim que mudarmos o valor do Ponteiro era atualizada a GoRoutines, o problema desta abordagem é que se o dado vem de fora da aplicação Ex: uma API teremos problema de time, ou seja a GoRutines passa a ficar bloqueante*/

/\*_Em Channels podemos fazer q um GoRoutine ESPERE o valor enquando não foi abastecido, o que acontece é que a GoRoutine q envia, manda o valor para Channel e com isto não precisa esperar e ficar bloqueada_/

/\*_Na Imagem 01C temos 1 channel de string com buffered 1, a variavel é instanciada com a função MAKE() e enviaremos uma mensagem como Exemplo de "ping". Em outra lugar da aplicação em outra GoRoutine poderemos receber esta mensagem. Ou seja tenho 2 GoRoutines e no meio um Canal() comunicando as 2s_/

# OBS: Muito parececido com Pipe do RXJS

# Ou Seja para eu passar um valor de uma GoRoutine para outra e o valor ficar sempre atualizado mandamos o valor pelo Canal q no final deste Canal teremos um outra GoRoutine esperando algo. Então temos Entrada de Dados e Saida de Dados.

# Channels Directions imagem 02 Canal <-"Dados" ou chTest := <- Canal

## Quando a SETA esta a DIREITA o Channel é ABASTECIDO ou ENTRA no Channel

## Quando a SETA esta a ESQUERDA o Channel é o ABASTECEDOR ou SAI do Channel p um variavel

# Obs:Podemos ter Channels normais ou especificar o tipo

/\*_com o operador "<-" podemos determinar se é entrada(Envio) de dados ou saida (Recebimento) QUANDO usamos como PARAMETRO de FUNÇÂO _/

# OBS: O Channels tem as funções READ e WRITE

/\*_Desta forma podemos determinar q o paramentro SO ENVIA ou SÓ RECEBE, imagine q queremos boquear q algume coloque valor mas somente receba!_/

# Seta depois do Channel <- "dados" quer dizer q so pode INSERIR ou ATRIBUIR dados (CHANNEL ENVIAR o VALOR)

# Seta antes do localVariavel <-Channel quer dizer q so pode RECEBER dados (CHANNEL RECEBER o VALOR) ou seja a variavel RECEBE o dado de CHANNEL

/\*_Imagine q queira criar o Package ou um biblioteca e queira compartilhar onde quem for usar só pode RECEBER ou seja LER nunca Gravar_/

# UnBuffered Channels são canais criados sem por o tamanho

# Obs: Imagem 03

/**Não existe buffer entre quem envia e quem recebe\*/
/**É usado para dados SÍNCRONOS, ou seja a GoRoutine Remetente fica bloqueda ate q a GoRoutine Destinatário recebe os dados.\*\*/

## OBS: o Buffer é a capacidade de informação q é comportada dentro do Channel

/\*_Ex: Se colocar o Buffer de 3, que dizer que o limite de WRITE da GoRoutine será no máximo 3 GoRoutines escrevendo concorrentemente . Ou 3 valores na FILA de execução deste Channel_/

## OBS: Um canal pode ser Síncrono ou Assíncrono, caso for UnBufferd ele se torna Síncrono

/\*_Um Channel UnBuffered só a eceita que dados sejam inseridos caso HAJA um consumidor. Ex: Caso coloque uma string em um Channel, este dados ficará bloqueado ate que tenha um GoRoutine para receber ou consumir_/

# Buffered Channels são Assícronos ou seja existe um Buffer entre a Entrada e Saida do Canal

# Imagem 04

## OBS um Buffered Channel é Assíncrono enquanto haja Buffer, caso todos o Buffed fiquem cheios ela passa a ser UnBuffered.

/**Neste caso poder DEFENIR o tamanho do Buffer**/
/**No Buffered Channel é a indicação do numero de elementos q podem ser enviados sem que a GoRoutine DESTINATARIO esteja pronta para receber valores\*/
/**Neste caso não precisamos de um consumidor, isto ficará no Buffer do Channel**/
/**Isto ficará em um LISTA chamada SendQuee e ReceverQuee\*\*/

# Channels são Bloqueantes imagem 05

/**O Channel espera uma GoRoutine que seja Remetente e um Destinatário estar pronto sem isto não há fluxo de dados \*/
/**O Channel é o responsavel de avisar a GoRoutine se por ou não novos dados ou seja Write e receber um novo dado\*/

## OBS Cuidados com Channels imagem 06

/**nil é o valor padrão na criação de um Channel\*/
/**Caso criarmos um Channels assim: var localChannel chan interface{} ele será nulo*/
/\*\*Se Criamos com a Função Make() para evitar isto*/

# OBS: Se tentarmos Ler ou escrever em um Channel nulo, o codigo fica BLOQUEADO.

## OBS Cuidados com Channels imagem 06B

/**Fechar um Channel "close()" vai quebrar o codigo ao receber um PANIC\*/
/**Sempre tenha CERTEZA que um Channel foi inicializado!!!\*\*/

# Função Close(ch)

/\*_será usada quando não tem mais valores para serem enviados_/

# Value, ok := <- Imagem 08, podemos pegar o valor de 2 formas, com o sem a variavel OK

/***Neste caso temos o Valor ou seja os dados e o OK*/
/**Se dentro da variavel OK tivermos TRUE quer dizer: Ainda temos dados a receber*/
/\*\*Se dentro da variavel OK tivermos FALSE quer dizer: A função Close() fechou o Canal*/

# OBS: Podemos ter multiplos retorno no GO, por isto podemos ter Valor, OK\*/

# Range Channels

/\*_É a forma q temos de dar um Loop no Channel, Itera os valor recebidos, o look encerra automaticamente e NÃO permite usar multiplo retorno, ou seja a variavel OK_/

/\*_O Range não tem a variavel OK, pois só aceita valores diferente de NIL e com isto não faz sentido ter o OK, visto que nunca seria usado _/

#### Aula05 Wait Groups

https://github.com/HunCoding/golang-asynchronous/tree/main/wait-groups

# Entendendo o uso de WAIT GROUPS em GO - GoLang Assíncrono #go #async #goroutines

/**WaitGroup é uma função do package async que trabalha junto com as GoRoutines**/
/\*_A Grande utilidade é fazer aplicação rodar sem bloquear as GoRoutines e sem ficarem sem resposta, pois o codigo parou a execução, algo q ja vimos este comportamento_/

/**Vamos supor q que temos um Backend e vamos fazer 5 chamadas para salvar no Banco de Dados, e cada vez que chamamos o banco isto demora 2Segundos então temos 10Segundos, algo ruim p uma aplicação\*/
/**A solução seria concorrencia usando GoRoutines, mas como ja vimos se colocarmos as 5 GoRoutines p funcionar ao mesmo tempo, veremos q o codigo terminará antes da execução das GoRoutines, Ja vimos este comportamento, pois depois do fim do programa as GoRoutines morrem sem serem execudadas\*/

/\*_Ou Seja tinhamos 1 problema de demorar 10 Segundos e quando colocamos GoRoutines no Lugar e as mesmas morrem sem execução, criamos outro problema_/

# 1º Exemplo faremos sem GoRoutines

fazendo linha por linha

# Exemplo02 faremos com GoRoutine mas SEM WaitGROUP

/\*_Onde veremos o comportamento que o metodo main() terminará antes q as GoRoutines exexutem!_/

# Exemplo03 faremos com GoRoutines e WaitGROUP

/**A função WaitGroup falará com a função Main(), olha temos 5 GoRoutines e preciso q espere...\*/
/**Algo assim só fecha o Main() quando a ultima GoRoutine falar que pode! É algo assim\*/

/**OBS: Caso pessemos um numero ha menos no Add() ex: Add(3), o Wait() so vai esperar 3 GoRoutines**/
/**OBS: Caso passemos um numero há mais no Add() Ex: 10, teremos um erro fatal e um deadLock**/

#### Aula06 Select em GoRoutines

https://github.com/HunCoding/golang-asynchronous/tree/main/select
/**O Select em GoRoutines é bem parecido com SwitchCase\*/
/**O SELECT é um keyword de decisões usando o Select com GoRoutines**/
/**Imagine q temos 3 chamadas em GoRoutine ao mesmo tempo e quem responder 1º utilizaremos, colocaaremos as 3 chamadas em Channels e quem receber 1º utiliza e cancela s outras\*/

## exemplo01

/**Entendendo o funcionamento do SELECT\*/
/**Ex: Imagine q dentro do Select temos uma GoRoutine que irá receber time.out de 2S ou outra GouRoutine que receberá um valor de uma API, caso a API demore mais de 2S, o time.Out setará o valor na GoRoutine e fechará o Select e com isto podemos proteger o codigo em situações de demora. \*/

## exemplo02 com Select For eterno e fatal.erro

/**Neste exemplo temos o retorno não só do 1º, mas de todos a medida q os canais recebem valores\*/
/**O Problema nas abordagem que o FOR gerará um error, pois continuará a esperar outras GoRoutines\*/

## exemplo03 com Select For eterno e fazer a comunição Não bloqueante

/**Para resolver a questão bloqueio, podemos criar context.done()\*/
/**E Colocar um Context, pois todo Context é um canal dentro de um Case\*/

#### Aula07 Atomic em GoLang

https://github.com/HunCoding/golang-asynchronous/tree/main/atomic

# Imagem 01A

/**ATOMICS é uma forma de sincronisar recursos em GoRoutines\*/
/**Porque é muito usado em aplicações Assícronas em numeros Inteiros normamente em Contadores*/
/\*\*Resumidamente o ATOMIC é uma operação q não pode ser feita pela METADE, ou se faz ou não faz! Isto n tem a ver com a operação , e sim com o estado, alterado ou mantido? Ou seja o estado de uma variavel é ATOMICO somente quando é alterado ou não, não meio alterado*/

# Imagem 02

/**Exemplos de Atomico: Ligar a luz! \*/
/**Exemplos de NÃO Atomico: encher um copo de agua! Mas o copo esta pela metade? Transbordando ? ou Cheio? esta vendo a diferença? _/
/\*\*Ou seja ou uma tarefa será feita ou não feita_/

# Imagem 03

/**UINT que dizer valores sem SINAL, e so podem ser valores positivos\*/
/**Temos variaões Uint8, 16, 32 e 64*/
/\*\*São Muito usado para IDs numericos*/

# Imagem 04

/**O Package Atomic em GOLang:\*/
/**Em Go, o package Atomic fornece formas primiticas de baixo nível*/
/\*\* Usaremos quando precisarmos comprtilhar uma variavel entre GoRoutines*/

# Imagem 05

/**Operações atomicas de baixo nivel em memoria para GoRoutines\*/
/**Operações não bloqueantes para GoRoutines*/
/\*\*Contadores Atomicos para GoRoutines*/

## Sintaxe onde passamos o Ponteiro da Variavel

# atomic.AddUint64(&ops,1)

# value := atomic.LoadUint65($ops)

# Exemplo SemAtomic

/\*_temos as saidas variadas_/
// Counter: 50000
// Counter: 50000
// Counter: 49442
// Counter: 49994

# Exemplo ComAtomic

/\*_O Problema é corrigo, so temos Counter: 50000_/

#### Aula08 Sync Once

https://github.com/HunCoding/golang-asynchronous/tree/main/once

/** Sincronizando execução de funções em GoLang\*/
/**Sinc Once é uma função que garante q uma função seja executada somente uma VEZ\*/

# Imagem 01B

/\*_Tudo que tiver dentro do escopo once.Do() somente é executado 1vez_/

# Imagem 01C

/\*_Utilize ONCE caso queira IDEMPOTÊNCIA, mesmo q tenhamos vais GoROutines Usando a mesma FUNÇÃO, o ONCE permitirar que somente seja executada 1VEZ_/

# Imagem 02 Onde usar ?

/**Imagine q tenhamos uma função. Ex: Init da sua aplicação q é usada por varias GoRoutines, para que sua aplicação seja iniciada somente 1 VEZ\*/
/**Mesmo que varias GoRoutines use esta função, somente a 1ª que chamar terá permissão de execução\*/

## OBS: É Marcado uma Flag na função q bloqueia a execução , por baixo dos panos é usado o MUTEX, mas aqui de forma facilitada

# Exemplo 01 Sem Once

/\*_O Codigo será executado 20x_/

# Imagem 03

Executando o Codigo do Init....
Executando o Codigo do Init....
Executando o Codigo do Init....

# Exemplo 02 Com Mutex no lugar do Once

# Imagem 04

/\*_Aqui para fazer funcionar, temos que criar uma Flag, um If etc, é so um exemplo como o ONCE faz por debaixo dos panos_/

# Exemplo 03 Com Mutex no lugar do Once

/\*_A forma mais FÁCIL é usar o ONCE!!_/

# Imagem 05

/\*_Dentro da classe Once, veremos algums funções_/

# done que é uint32 que será a nossa Flag

# m que é Mutex

# Imagem 05B e 05C

/\*_A função Do() recebe como paramentro uma Função_/

#### Aula09 Sync.Cond()

## YNC.COND - SINCRONIZANDO EXECUÇÃO DE GOROUTINES | Golang Assincrono #go #sync #conditinal

https://www.youtube.com/watch?v=M9hQdtJfkfE&list=PLm-xZWCprwYQz7Di62Z93zGHyLC-HkFpb&index=10

https://github.com/HunCoding/golang-asynchronous/tree/main/signal

# Imagem 01B

/**O Cond é um Sinal q ajuda a execução de algumas GoRoutines ou não*/
/*Hoje aprendemos um assunto bem legal a respeito de sincronizar execução de goroutines nas quais precisamos fazer com que compartihe valores e condições**/
/**E desta forma podemos sincronizar uma ou varias GoRoutines\*/
/**Ex: Como se tivessemos um conteiner de >GoRoutines q ficam esperando um condição ser verdadeira para serem executadas.\*/

/**Imagine um GoRoutine q só pode executar aparti do momento q uma codição for satisfeita. Ex: 1 GoRoutine chama uma API ou MicroService e a Outra GoRoutines pega este valores e salva em BD\*/
/**Neste caso teriamos q fazer com que a GoRoutine q vai salvar no DB fique esperando a GoRoutine que vai na API buscar os dados*/
/\*\*Temos varias forma de fazer, desde usar um Select ou IF*, mas a forma mais otimizada é usar o Sync.Cond()/

# Imagem 02 temos um exemplo usando o Mutex, muito verboso.

/**Poderiamos usar o Mutex ou Channels\*/
/**Uma das formas de fazer um For Infinito e comparar tamanho enquanto ele for vazio, depois dar um Lock() somente para 1 GoRoutine Gravar _/
/\*\*Ou seja acada 100 miliS ficaremos checando dentro do FOR se alguma GoRoutine gravaou algo_/

# Image 02B

/\*_Criamos assim um problema performatico, pois estamos dando um look infinito, acada 100 Ms tem que checar um Map etc_/

# Imagem 02C

/**Precisamos suspender um execução de uma GoRoutine ate q ela recebe um Signal ou uma condição seja especifica\*/
/**Com isto precisamos de alguma forma avisar a GoRoutine suspendida já é hora de voltar a executar\*/

# Imagem 02D

/**O CHANNEL ajudaria , pois só vai gravar a entrada se houver saida!\*/
/**Ja que um CHANNEL pode ter Buffed, posto ficar esperando varios valores\*/

# Imagem 02E

/\*_Se tivermos muitos CHANNEL e muitas GoRoutines? Fica inviavel dentro do codigo_/

# Imagem 03

/**Criaremos uma Var que recebe um valor de um Ponteiro Sync:Cond**/
/**Utilizamos o construtor sync.NewCond() q recebe uma inteface Sync.Locker()
\*/
/**Criamos uma var q recebe a interface do Mutex\*/

# m := sync.Mutex{}

/\*_Criamos o construtor newCond() q recebe a Ref. da interface_/

# c:= sync.NewCond(&m)

# Imagem 04 e 04B

/**Criada a Variavel c:= sync.NewCond(&m) temos agora 3 Metodos\*/
/**1º e o mais Importante\*/

# C.Wait()

/**Suspende a execução da GoRoutine na qual foi executada e libera o Lock() do Mutex automaticamente, por isto que recebe como paramentro do Mutex\*/
/**Não preciso me preocupar quando ficará bloqueado pelo Lock()_/
/\*\*Só Retorna o valor somente quando for "Acordado usando as funções BroadCast ou Signal"_/
/\*_A GoRoutine bloqueada, retorna para Loop para validar novamente o valor logo depois do fim do Wait()_/

# C.Signal()

https://github.com/HunCoding/golang-asynchronous/tree/main/signal

## OBS: Aqui no Signal a 1º GoRoutine q chamou o c.Wait() será a 1º q será notificada pelo Signal

# Imagem 04C

/*Acorda uma GoRoutines q espera em C\*\*/
/*Signal procura a GoRoutine q tiver esperando pro mais tempo e notifica/avisa ela 1º, o Signal vai usar FiFo**/
/\*Signal é ideal para poucas GoRoutines, quando for muitas é melhor o Broadcast**/
/\*1º Saida \*\*/

## OBS: Os tempo de atribuição são Randomicos

Valores: [ ]
Valores: [ g ]
Valores: [ c g ]
Valores: [ c d g ]
Valores: [ c d g h ]
Valores: [ b c d g h ]
Valores: [a b c d g h ]
Valores: [a b c d g h j]
Valores: [a b c d g h i j]
Valores: [a b c d e g h i j]
Valores: [a b c d e f g h i j]

/\*2º Saida , será diferente da 1º \*\*/

## OBS: Os tempo de atribuição são Randomicos

Valores: [ ]
Valores: [ d ]
Valores: [ b d ]
Valores: [ b d g ]
Valores: [ b d g j]
Valores: [a b d g j]
Valores: [a b d g i j]
Valores: [a b d f g i j]
Valores: [a b d e f g i j]
Valores: [a b d e f g h i j]
Valores: [a b c d e f g h i j]
/\*_No SIGNAL() para cada letra inseriada, ele PRINTA e CHECA se tem espaço e manda um SINAL_/

# Imagem 05 com Signal

/\*_Exemplos de codigo_/

# C.BroadCast()

## OBS: Aqui no BroadCast caso haja 100 GoRoutine com c.Wait() serão as 100º q serão notificada pelo Signal ao mesmo tempo.

https://github.com/HunCoding/golang-asynchronous/tree/main/broadcast

# Imagem 04D

/**A diferença do Signal() é que em Broadcast(), todas as GoRoutines utilizam a var C e executaram o C.Wait() \*/
/**É permitido mas não necessario da GoRoutine que chamar o BroadCast() ficar com o lock ativo*/
/\*\*Imagine q tenha 100 GoRoutines. O Signal vai 1 por uma procurando q está em lock(), mas BroadCast acorda a todas */

## OBS: o UnLock() é automatico, pois ja passamos a interface por Paramentro.

# Imagem 06 com BroadCast

/\*_O Broadcast emite o sinal com milionesiomo de segundo de diferença_/
GoRoutines01 wait
GoRoutines02 wait
GoRoutines03 wait
Main()....GoRoutine ...Mundando Valor da SharedRSC.....
Main()....GoRoutine Broadcast().....
2026-10-30 19:01:39.210669 +0000 GMT m=+2.000999701
Sinal BroadCast emitido em SharedRSC GoRoutines01 true
2026-10-30 19:01:39.2112463 +0000 GMT m=+2.001577001
Sinal BroadCast emitido em SharedRSC GoRoutines02 true
Fim do Main().......

#### Aula10 Sync vs Async

/\*_Imagine uma lista de 100 indices, caso queria printar na ordem usarmeos o fluxo Sincrono, mas caso queira printar todos juntos usaremos o Assincrono_/

# Imagem 01 Sync vs Async

/**Veremos neste topico a diferença entre um projeto Syncrono e Assyncrono\*/
/**Veremos se temos ganho de performace\*/
https://github.com/HunCoding/golang-asynchronous/tree/main/syncVsAsync

https://www.youtube.com/watch?v=8keTdKWi91w&list=PLm-xZWCprwYQz7Di62Z93zGHyLC-HkFpb&index=13

/\*_Hoje entendemos na teoria como conseguimos definir nossa aplicação para seguir uma arquitetura assincrona ou sincrona, pois é algo que tem de ser deffinido antes mesmo de definir o que vai ser feito no codigo, pois essa decisão altera toda a arquitetura do sistema_/

# Imagem 02 Fluxo Sincrono

/**É um modelo Unithread\*/
/**O Fluxo Syncrono so pode começar uma nova tarefa quando terminar a tarefa atual, há não ser que a nova tarefa seja invocada pela tarefa atual\*/

# Imagem 03 Fluxo Assincrono

## Em nosso caso é a GoRoutine

/**É um modelo Mutithread*/
/***É aplicavel a Redes e Communicação/
/**É uma arquitetura sem bloqueio\*/
/**Varia operações assincronas podem ser executadas ao mesmo tempo\*/

# Imagem 04 Quando usar o Sincrono ?

/**Diferentemente da programação Assincrona, a Sincrona é bastante direta e fácil de escrever não requer rastreamento tipo, canal, waitGroup e buffer etc. O Sincrono é bem simples\*/
/**Neste caso o que devemos saber se as tarefas executadas pode ser indendentes sem interrpmper uma as outras\*/

## /\*_Exemplo de quando não deveriamos usar _/

/**Imagine um exemplo hipotetico de uma API q busca todos estados ou seja 27 as cidades em ordem alfabetica montarimos uma lista de estados e cidades, se usasemos Assincronos ou seja GoRoutines teriamos q usar 27 GoRoutines q fariam tudo concorrentemente e com isto na hora de juntas todos os valores como foi Assincronos isto montaria uma lista desordenada tendo que ordenar e levar mais tempo **/

# Imagem 05 Quando usar o Assincrono ?

/**Usamos o Assincrono quando temos tarefas independentes q tenham papel crítico\*/
/**Projetos com um grande numero de iterações*/
/\*\*Projetos onde não precisamos de sequencia fixas*/

## Exemplo

/**Imagines um array de 1.000.000 fotos onde precisamos gerar um thumbnail \*/
/**Ao invez de fazer isto de forma sincrona 1 por vez, podemos dividir isto em 100 GoRoutines e com isto cada uma ficar com 10.000 , olhe o tempo que pouparemos*/
/\*\*Ou seja guanharemos performace com o Assicrono*/
/**Os Principais uso são:\*/
/**Quando temos uma Iteração gigante onde podemos dividir entre GoRotines estas tarefas**/
/**Quando precisamos chamar algo, sem que precisamos de uma resposta\*/

# Imagem 06 exemplo de um request Sincrono

/**Neste caso um CRUD que faremos em Go\*/
/**No Exemplo da imagem não faz sentido usar Assincrono*/
/\*\*Temos uma ordem, usuario -> Requisição -> Controller -> Service -> Repository -> Banco de dados*/

# Imagem 07 exemplo de uma requisição Assincrona

/**Neste exemplo temos uma equipe de produtos\*/
/**E temos um banco com usuários*/
/\*\*Imagine q a equipe de produtos quer enviar um email para alguns clientes especificos desta base, Ex: Uma promoção*/
/**Ou seja será uma lista fechada com algusn clientes especiais e enviaremos o mesmo email so mudando o destinatario e o nome\*/
/**Nest caso faz sentido pois temos uma lista gigante de email q temos de enviar e todos os email não em ordem de envio, precisamos de PERFORMACE, então neste caso as GoRoutines entrariam\*\*/

#### Aula 11 GoRoutines vs Funcoes Syncs

## Obs: ## OBS tem q dar o "go mod init + nome" para criarmos o packages

https://github.com/HunCoding/golang-asynchronous/tree/main/syncVsAsync/mongodb
/**Nesta aula veremos se vale apena usar GoRoutine e ter um Chanel ao invez de ter um Função Sync ?\*/
/**Nesta aula veremos se vale ou não termos Assync no lugar de Sync*/
/\*\*Usaremos um funcção q faz uma conexão ao banco de dados, usaremos mySQL no champ*/
/\*_Teremos um senario básico onde uma aplicação salva um usuario em um banco de dados_/

## OBS.. Falta instalr o DOCKER e fazer

#### Aula 12 é um desafio logico com o uso do Mutex

/\*_É um desafio de logica usando Mutex_/

# Imagem 01

/**Cada filosofo precisa pensar OU comer! E entre cada um há um garfo e cada filosofo precisa de 2 garfos para comer\*/
/**Ou Seja se um filosofo for comer, ele precisa do garafo da direita e da esquerda*/
/\*\*Ou Seja quando usarmos o garfo, o filosofo ao lado so pode pensar!*/

# Imagem 02 explica tudo

/_Os Filosofos passam a maior parte do tempo pensando, ou seja os garfos ficaram sem uso**/
/**Quando 1 Filosofo deside comer , ele deve tentar pegar os garfos da esquerda e da direita_/
/**Temos que fazer os Filosofos pensar e comer sem causar problemas, pois causam DEADLOCKs\*/
/**A ideia é evitar conflitos entre os Filosofos*/
/\*\*saida no terminal, observe que somente 2 conseguem pegar os garfos e que não tem ordem certa por ser Go Routines*/
/\*_o restante espera..._/
Filósofo 2 está pensando...
Filósofo 1 está pensando...
Filósofo 4 está pensando...
Filósofo 5 está pensando...
Filósofo 3 está pensando...
Filósofo 2 está tentando pegar o garfo da esquerda...
Filósofo 2 pegou o garfo da esquerda (posição 2).
Filósofo 2 está tentando pegar o garfo da direita...
Filósofo 2 pegou o garfo da direita (posição 3).
Filósofo 2 está comendo...
Filósofo 3 está tentando pegar o garfo da esquerda...
Filósofo 1 está tentando pegar o garfo da esquerda...
Filósofo 1 pegou o garfo da esquerda (posição 1).
Filósofo 1 está tentando pegar o garfo da direita...
Filósofo 4 está tentando pegar o garfo da esquerda...
Filósofo 4 pegou o garfo da esquerda (posição 4).
Filósofo 4 está tentando pegar o garfo da direita...
Filósofo 4 pegou o garfo da direita (posição 5).
Filósofo 4 está comendo...
Filósofo 5 está tentando pegar o garfo da esquerda...
Filósofo 2 terminou de comer. Refeições: 1
Filósofo 2 está devolvendo o garfo da esquerda...
Filósofo 2 está devolvendo o garfo da direita...
Filósofo 3 pegou o garfo da esquerda (posição 3).
Filósofo 3 está tentando pegar o garfo da direita...
Filósofo 1 pegou o garfo da direita (posição 2).
Filósofo 1 está comendo...
Filósofo 4 terminou de comer. Refeições: 1
Filósofo 4 está devolvendo o garfo da esquerda...
Filósofo 4 está devolvendo o garfo da direita...
Filósofo 5 pegou o garfo da esquerda (posição 5).
Filósofo 5 está tentando pegar o garfo da direita...
Filósofo 3 pegou o garfo da direita (posição 4).
Filósofo 3 está comendo...
Filósofo 1 terminou de comer. Refeições: 1
Filósofo 1 está devolvendo o garfo da esquerda...
Filósofo 1 está devolvendo o garfo da direita...
Filósofo 5 pegou o garfo da direita (posição 1).
Filósofo 5 está comendo...
Filósofo 3 terminou de comer. Refeições: 1
Filósofo 3 está devolvendo o garfo da esquerda...
Filósofo 3 está devolvendo o garfo da direita...
Filósofo 5 terminou de comer. Refeições: 1
Filósofo 5 está devolvendo o garfo da esquerda...
Filósofo 5 está devolvendo o garfo da direita...

#### Aula 13 Processando THUMBNAILS de imagens utilizando Goroutines e Waitgroups em GoLang!

## Obs: tem q dar o "go mod init + nome" para criarmos o packages

https://www.youtube.com/watch?v=neVAU4DPqIc&list=PLm-xZWCprwYQz7Di62Z93zGHyLC-HkFpb
/\*_esta é uma tarefa onde gastamos tempo de processamento, então é um otimo modelo de uso de GoRoutines_/

/**Aprenderemos como fazer o processamento*/
/*O Objetiuvo é transformar as imagens grandes em imagens pequenas com qualidade menor**/
/**temos 2 exemplos com e sem GoRoutines*/
/*No 1º exemplo tivemos 3825 Milissegundos**/
/_No 2ª exemplo tivemos 948 Milissegundos_/

#### Aula 14 Processando Gerenciando erros dentre várias funções assíncronas em GoLang

## OBS tem q dar o "go mod init + nome" para criarmos o packages

https://www.youtube.com/watch?v=K8w4xCX18Cg&list=PLm-xZWCprwYQz7Di62Z93zGHyLC-HkFpb&index=17
https://pkg.go.dev/golang.org/x/sync/errgroup
https://github.com/HunCoding/golang-basics/blob/main/errgroup/main.go

/_ErrGroup é a forma comum para se resolver problemas em Go em forma Assincrona**/
/**No caso de quando temos Channels temos um objeto onde temos o valor e o erro, desta forma podemos controlar_/
/**Dentro de cada objeto de cada channel se temos valor ou error, desta forma é custoso ficar olhando desta forma o que veio no objeto\*/
/**O ErrGroup é a forma mais fácil que temos de tratar um grupo GoRoutines ou Grupo de processo assincronos e seus errors*/
/\*\*Usaremos um exemplo onde temos 3 URLs para dar um get*/
/**Exemplo01. Nesta abordagem temos problemas\*/
/**Imagine q não pudesse dar o PANIC mas saber quem errou para ter outra abordagem Ex: mudar de rota em caso de error\*/

## Exemplo02 daremos uma solução funcional mas não tão boa

/**Criaremos channel para cada url\*/
/**Criaremos um switch Case para cada URl*/
/\*\*Criaremos um FOR eterno e dentro temos q por o Select*/
/**Dentro do For um Select para cada channel*/
/***temos que ter muito codigo para tentar fazer mesmo que ErrGroup faz*/
/\*\*observamos o tanto de codigo q temos de fazer sem o errGroup*/

## Exemplo03 aplicaremos o ErrGroup no mesmo codigo, removendo os selects for etcs

# temos q fazer uma importação da biblioteca "golang.org/x/sync/errgroup"

# Caso a IDE não baixe temos q dar um go mod tidy "golang.org/x/sync/errgroup"

/**Não precisamos de channels\*/
/**Não precisamos waitGroup*/
/\*\*Não precisamos de goRoutines Anonimas */
/_Somente usamos o ErrGroup**/
/**saida com erro_/

# Erro ao fazer requisição Get para https://x.comnn: Get "https://x.comnn": dial tcp: lookup x.comnn: no such host

# Erro encontrado: Get "https://x.comnn": dial tcp: lookup x.comnn: no such host

## O Exemplo04 É um codigo um pouco diferente mas complexo onde temos o uso errGroup

# Tudo começa com Interface de Error, que gerencia os erros no ciclo do codigo

/**Criaremos uma função de gerar Tasks de acertos ou erros aleatorios\*/
/**Criaremos a Var de errGroup*/
/\*\*Criaremos uma var de Contexto para controlar tempo de execução ou fechar */
/\*saida no prompt\*\*/
Processamento bem-sucedido para 4
Processamento bem-sucedido para 5
Processamento bem-sucedido para 3
Processamento bem-sucedido para 14
Processamento bem-sucedido para 1
Processamento bem-sucedido para 2
Processamento bem-sucedido para 7
Processamento bem-sucedido para 13
Processamento bem-sucedido para 6
Processamento bem-sucedido para 12
Processamento interrompido devido a error: erro aleatório ao processar 11
Total as tarefas concluidas: 10/20

/\*desta forma podemos saber quantas tarefas deu certo e quem deu errado sem o uso do channel\*\*/

## 1. O problema que errgroup resolve

\*_Imagine que você dispara 20 tarefas ao mesmo tempo (20 goroutines). Cada uma pode:terminar com sucesso, ou terminar com erro. Sem ajuda, você teria que criar manualmente: um sync.WaitGroup para esperar todas terminarem, um canal (chan error) para cada goroutine reportar erro, uma variável protegida por mutex para saber se já houve erro, lógica para cancelar as outras quando uma falhar. O pacote golang.org/x/sync/errgroup junta tudo isso em uma única struct chamada errgroup.Group. Ele é basicamente:"Um WaitGroup que também captura o primeiro erro que aparecer e cancela o resto."_/

# Imagem 01 Anatomia do ErrGroup do errGroup

# Imagem 02 o que acontece por dentro(visão simplificada)

/**g.Go(f) → executa f numa nova goroutine e registra essa goroutine no grupo (internamente chama wg.Add(1)).Quando f termina, o errgroup:chama wg.Done(),
se f retornou um error != nil, guarda esse erro (só o primeiro, os demais são descartados).g.Wait() → bloqueia até que todas as goroutines chamem Done() (igual sync.WaitGroup.Wait()), e então devolve o erro guardado (ou nil)\*/
/**Ponto-chave para iniciante: g.Wait() NÃO para no primeiro erro. Ele espera todas as goroutines terminarem. Só devolve o erro depois. Se você quer parar as outras antes, precisa cancelar o contexto (é exatamente o que seu código faz com cancel()).\*\*/

# Imagem 03 Linha do tempo no main()

# ctx, cancel := context.WithCancel(context.Background())

# defer cancel()

/**Cria um "sinal de parada". cancel() liga esse sinal. ctx.Done() é o canal que "acende" quando o sinal é ligado.**/

# semaphore := make(chan struct{}, 5)

/\*_Canal com buffer 5 = só 5 goroutines rodando ao mesmo tempo. As outras ficam bloqueadas tentando semaphore <- struct{}{}._/

# var g errgroup.Group

# var mu sync.Mutex

# completedTasks := 0

/\*_g agrupa as goroutines. mu protege completedTasks (porque 20 goroutines escrevem nele)._/

# Imagem 03B

/**O loop dispara 20 goroutines de uma vez (todas entram no g).\*/
/**Mas o semáforo limita: no máximo 5 executam o trabalho ao mesmo tempo._/
/\*\*i := i é necessário antes do Go 1.22 (loop var compartilhada)._/

# Imagem 03C

/**Se alguém já cancelou → sai rápido.\*/
/**Senão, executa a tarefa._/
/\*\*Se a tarefa falha → cancela o contexto e retorna o erro (o errgroup guarda)._/
/\*_Se ok → incrementa o contador com proteção do mutex._/

# Imagem 03D

/**g.Wait() bloqueia até todas as 20 goroutines terminarem (as que ainda não começaram por causa do semáforo também esperam e terminam rápido, via ctx.Done()).\*/
/**Se qualquer uma falhou → err != nil (só o primeiro erro é retornado)._/
/\*\*Se todas passaram → nil._/

## Imagem 04 Resulmo mental (guarde isso)

# Conceito # Papel

g.Go(f): "rode f em paralelo e me avise quando terminar"
f retorna error: É assim que a goroutine "reporta" falha
g.Wait(): "espere todas as goroutines do grupo terminarem; me dê o primeiro erro (ou nil)"
ctx.Done() + cancel(): Mecanismo extra para avisar as outras a pararem antes de terminar naturalmente
semaphore : Mecanismo separado para limitar quantas rodam ao mesmo tempo
/_Wait() não cancela nada, não para nada. Ele só espera e coleta o primeiro erro. O cancelamento é papel do context._/

## O Exemplo 04B Versão "limpa" equivalente (para comparar) com exemplo 04

/\*_Note que sumiu o cancel() manual — errgroup.WithContext faz isso pra você._/

# imagem 05 mostra um erro simulado entre a GoRoutine 03 e a 07

## O Exemplo 05 é o mesmo ou seria o mesmo codigo do Ex04 e 04B sem ErrGroup

# O que você teve que fazer na mão (e o errgroup faz pra você)

/_Passo manual Equivalente no errgroup_/
/_wg.Add(1) antes de cada go g.Go(...) já faz_/
/_defer wg.Done() g.Go(...) já faz_/
/_Criar errCh := make(chan error, N) interno_/
/_Enviar errCh <- err (e nil no sucesso) return err / return nil_/
/_Goroutine extra go func(){ wg.Wait(); close(errCh) }() interno_/
/_Loop for err := range errCh coletando o 1º erro g.Wait() retorna direto_/
/_Guardar firstErr com lógica de "só o primeiro" interno_/
/_Chamar cancel() quando falha automático com errgroup.WithContext_/

# Ou seja: o errgroup é literalmente esse bloco de código empacotado numa struct. Nada de mágico.

# imagem 06 Por que close(errCh) precisa de uma goroutine separada?

# imagem 07 O errgroup também tem esse "problema" do primeiro erro?

## Exemplo 06 ErrGroup e g.SetLimite()

# imagem 08 g.SetLimit(n) (errgroup tem isso desde a v1.1.0 — substitui o semáforo!).

/_limite de concorrência: substitui o chan struct{} semáforog.SetLimit(maxTasks)_/

# imagem 08B O que desapareceu em relação à versão do curso

/\*_Diferente do semáforo manual (que bloqueava dentro da goroutine), o SetLimit bloqueia o loop principal quando já há N goroutines rodando:_/

# imagem 08C

/\*_Consequência: menos goroutines criadas ao mesmo tempo (mais leve), mas o loop for fica mais lento. No seu caso (20 tarefas) é irrelevante — mas vale saber._/

/\*_Sim, por um motivo sutil: quando uma tarefa falha, errgroup chama cancel(). As goroutines já rodando veem ctx.Done() no select e saem. As que ainda estão no loop esperando vaga (g.Go bloqueado) também são liberadas — mas vão executar a função e cair direto no case <-ctx.Done(): return ctx.Err(). Por isso o select no começo da função ainda faz sentido: evita chamar processTask à toa._/

# imagem 09 resulmo

/\*_A lógica de negócio (processTask, contador, mensagens) é idêntica nas três. A diferença é só quanto encanamento você escreve à mão. É exatamente esse o valor do errgroup: você foca na tarefa, ele cuida da orquestração._/

# Quando não usar SetLimit

/**Se você quer que todas as 20 goroutines comecem imediatamente e o controle seja só dentro delas (comportamento do curso) → semáforo manual.\*/
/**Se você precisa de prioridade ou ordem específica de execução → SetLimit não te dá isso._/
/\*\*Se o limite é 1 (execução sequencial) → nem precisa de errgroup; um for simples resolve._/

#### 15 LockFree Programming em Go: Quando Evitar Mutexes é Melhor
/**Temos a demora por causa do lock em 1000 Counter, é aqui q começa os problema de uso de Lock()*/

https://www.youtube.com/watch?v=8JOrxl0KkDs&list=PLm-xZWCprwYQz7Di62Z93zGHyLC-HkFpb&index=23

/**falaremos de outras forma de trabalhar com conconrrencia mas sem Mutex**/
/**_Esta aula mostraremos como criar um codigo sem ter tantos Locks no projeto_/
/\*A base do Mutex é temos varias GoRoutines q alteram a mesma variavel. E temos q criar um mecanismo neste caso Mutex que usa o Lock para que este valor não seja invalido ou com informações erradas ou seja valor desatualizado**/

## Exemplo 01 sem o Mutex e vemos o problema de concorrencia

    /**temos um for onde criaremos 10 Goroutines e cada uma alterará o valor do counter*/
    /*Fim do programa e contador de tem: 10*/
    /**Sempre retornará 10 pois a execução é rapida, mas quando fazemos 1000 Goroutines o negocio muda
    /**Temos a bendita conconrencia**/
    /**Fim do programa e contador de tem: 985 deveriamos ter 1000*/

## Exemplo 02 usaremos o Mutex q é o tradicional
/**Normamente para resolver o problema da concorrencia usaremos Mutex**/
/**Lock Free : Usando Mutex como exemplo padrão*/
/*Fim do programa e contador de tem: 1000*/
/**Temos a demora por causa do lock em 1000 Counter, é aqui q comça os problema de uso de Lock()*/

## Exemplo 03  usaremos o Atomic quando for uma var de Int e ref de memoria
/**Usaremos o Atomic no lugar do lock com a referencia de memoria*/
/**Lock Free : Usando Mutex como exemplo padrão **/
/*Fim do programa e contador de tem: 1000 mas com menos tempo*/

## Exemplo 04  usaremos usaremos Lock-Free
# Como mudar isto ?

/**Porque não usamos um formato assincrono internamente dentro de uma fila?**/
/**Criaremos uma fila interna com o Atomic*/
/**O CompareAndSwapPointer só troca o valor de um ponteito, Si o valor for iqual ao valor esperado*/
/**Ou seja não permite adicionar ou mudar um valor, caso não seja o que foi adicionado*/