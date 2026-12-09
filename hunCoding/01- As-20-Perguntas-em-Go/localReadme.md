Referências:
Stack or Heap? Going Deeper with Escape Analysis in Go (Syntactic‑Sugar)
https://syntactic-sugar.dev/blog/nested-route/go-escape-analysis

Estruturas internas do scheduler (G, M, P):
https://go.dev/src/runtime/HACKING

Modelo M:N no scheduler do Go:
https://www.kelche.co/blog/go/golang-scheduling/

Scheduler de goroutines (modelo M:N):
https://www.ardanlabs.com/blog/2018/08/scheduling-in-go-part2.html

#### È uma aula sobre as 20 perguntas que um senior tem de saber responder

### 01 como funciona o scheduler de goRotunes ?

/_O que quem perguntou quer saber é: Como o scheduler faz para criar as goRotunes dentro do projeto**/
/**Go Usa o modelo M:N onde M são as gorotunes e N são as threads do sistema disponiveis para a aplicação Go_/
/\*_O que o schedule faz: È gerenciar as goRoitines e suspender a execução para otimizar o uso de threads dentro do S.O_/

# Demos saber sobre:

# Preempção COOPERATIVA:

/**🤝 Preempção Cooperativa (O Passado do Go), No Go, até a versão 1.13\*/
/**O Problema: Se uma goroutine entrasse em um loop muito longo (sem chamar outras funções), ela nunca passaria por um ponto de checagem. Ela ficaria "girando" e monopolizando o processador (P), impedindo que outras goroutines rodassem naquele thread\*/

# Preempção PREMPTIVA:

/\*_⚡ Preempção Preemptiva (O Presente do Go)_/

/\*_A preempção preemptiva (ou não-cooperativa) é a interrupção forçada. O agendador não pede licença; ele simplesmente interrompe a execução da goroutine, salva o estado e coloca outra para rodar, garantindo que nenhuma goroutine monopolize a CPU por tempo indeterminado._/

### 02 Quais são os impactos do Garbage Collector em sistema de baixa latencia? E como mitigar esses impactocos

/*_O GC é muito usado no Go, mas pode fazer pauzar nbos gerenciamento causando Latencias, podemos usar a variável do GC para gerenciar isto
lá no Main.go, ou evitando loops críticos evitando variaveis temporárias em muitos lugares, usar menos alocação dinamica_*/

/**_O conselho que você ouviu está correto, mas precisa ser entendido com a lógica do GC do Go: o GC do Go é um coletor de "marcação" (mark), e seu trabalho principal é rastrear ponteiros para descobrir quais objetos ainda estão "vivos". Portanto, tudo o que aumenta a quantidade de objetos "vivos" ou a frequência de alocação vai, consequentemente, aumentar a carga sobre o GC_ */

# 🔄 Evitar "loops críticos" (Hot Loops): Reduzir alocações desnecessárias dentro de loops

/**"Loops críticos" geralmente se referem a loops executados com muita frequência (como loops que processam milhões de requisições ou iteram sobre grandes quantidades de dados). Dentro desses loops, se você alocar memória dinamicamente a cada iteração (por exemplo, criar um novo objeto, criar uma nova slice, converter strings, etc.), estará gerando uma enorme "taxa de alocação".\*/
/**A frequência de disparo do GC do Go é diretamente proporcional à taxa de alocação de memória. Se você alocar memória freneticamente dentro de um loop crítico, o GC será acionado com muito mais frequência, consumindo CPU. Se você conseguir evitar essas alocações dentro do loop (por exemplo, reutilizando variáveis já existentes, usando sync.Pool, ou pré-alocando buffers fora do loop), conseguirá reduzir drasticamente a pressão sobre o GC.\*/

# 📦 "Variáveis temporárias": Reduzir a fuga de objetos de curta duração

/**Variáveis temporárias" referem-se àquelas variáveis intermediárias criadas apenas para uso momentâneo. Em Go, se uma variável local "escapa" (escape) para fora de seu escopo (por exemplo, sendo retornada como ponteiro, ou capturada por uma goroutine), o compilador a alocará no heap, em vez de na stack.\*/
/**Objetos no heap são gerenciados pelo GC, enquanto objetos na stack são liberados automaticamente com o retorno da função, sem custo para o GC. Portanto, a ideia central de "usar menos variáveis temporárias" é: evitar que variáveis temporárias desnecessárias escapem para o heap. Por exemplo, ao usar goroutines dentro de loops, a forma como você captura as variáveis do loop pode fazer com que variáveis temporárias adicionais sejam alocadas no heap. Reduzir essas variáveis temporárias desnecessárias significa reduzir a quantidade de objetos que o GC precisa escanear e gerenciar.\*/

# 💾 "Usar menos alocação dinâmica": Reduzir objetos no heap gerenciados pelo GC

/\*_Alocação dinâmica (new, make, ou fazer variáveis escaparem) significa criar objetos no heap. Esses são exatamente os alvos que o GC precisa gerenciar. Quanto mais objetos no heap, mais tempo o GC leva para escanear e rastrear ponteiros._/

## A documentação oficial do Go sugere algumas técnicas específicas:

/**Usar tipos de dados menores: Por exemplo, usar int8 em vez de int.\*/
/**Reduzir o número de ponteiros em objetos: Objetos que não contêm ponteiros (como []byte) não são escaneados pelo GC, portanto uma slice de 1GB praticamente não afeta o tempo de GC. Substituir ponteiros por índices é uma boa técnica._/
/\*\*Usar sync.Pool para reutilizar objetos temporários: Isso pode reduzir o número de alocações e diminuir a pressão sobre o GC._/

## 🏊 O que é sync.Pool?

sync.Pool é uma estrutura do pacote sync que funciona como um "pool de objetos reutilizáveis" — um cache temporário de objetos que você quer reaproveitar em vez de alocar de novo.

# Imagem 01 Problema

/\*_Se você recebe 10.000 requisições por segundo, são 10.000 alocações de 4KB por segundo. O GC vai trabalhar muito._/

# Imagem 02 Solução

/**Agora, em vez de alocar 4KB por requisição, você reutiliza os buffers. O GC tem muito menos trabalho.\*/
/**saidas\*/
/**→ Criando novo Trabalhador (pool vazio)
Usando: Ana
Usando: Bia ← repare: NÃO imprimiu "Criando novo" de novo**/

# Imagem 📊 Resumo conectando tudo


## ⚠️ Quando NÃO usar sync.Pool
/**Objetos que precisam persistir: o GC pode limpar o pool a qualquer momento.**/
/**Objetos baratos de alocar: se criar um int ou uma struct minúscula, o overhead do pool pode ser maior que o ganho.**/
/**Quando a legibilidade importa mais: sync.Pool adiciona complexidade. Use só onde há pressão real de alocação (loops críticos, servidores de alta vazão, parsers, etc.).**/


### 03 Como fazer Profiling e BeachMarking para identificar gargalos em um programa concorrente em Go ?
# Temos um ferramenta do Go Proof 
/**Conseguiremos usar o BeachMarking do pacoste Text , criando um aquivo Ex: _text e com isto temos as funções de BeachiMarking */
/**Temos o pacote Profiling do Go que podemos executar com o menos Bentch*/
/*Isto verifica quanto de memoria esta sendo usado em alta latencia ou carga ou o uso de CPU**/

### 04 O que são Reace Condidions e como o Go ajuda a indentificalas
/**Race Condidions é quando temos multiplas GoRoutines acessando a mesma Variavel ou dados compartilhado **/
# Para identificar temos uma FLAG para rodar junto com o go run -race
/** -Race é a flag usada quando precisamo identificar race condidinos*/

### 05 Como implementar um Pool de GoRoutine e quais são as boas proticas para isto ?
/*O Uso de Pool de GoRoutines serve para que NÃO seja criado GoRoutines infinitamente, Ex: para evitar q criasse 1.000.000 de GoRoutines**/
/*GoRoutines são leves, mas muitas são onerosas ao codigo, temos q por um limite uma Pool é usado para isto**/
/**Usaremos uma syncronia de mensagem usando Channels e Buffers*/
/**Podemos usar Workes, fazermos GoRoutines OUVEM os CHANNELS q viram WORKS, algo parecido com uma Lista ou Fila dentro do Codigo*/
# Desta forma criaremos menos GoRoutines

### 06 Como funciona o Escape Analysis no compilador do Go e qual o impacto na performance ?
/**Coom é feito analize de scape no Go e como de nos ajudar em questão de performace*/
/*O compilador vai decidir se uma variavel vai para STACK ou se vai para HEAP**/
/**As Variveis que vão para HEAP dão overhead no GC, ou seja acaba estourando o GC pois sempre tem algo para limpar*/
/**O GC basicamente tentar fazer o gerenciamento do que vai para Stack e o que vai para Heap onde será acompanhado pela GC*/
## OBS : Quanto mais coisa no Heap mais trabalho tem para fazer a limpeza
/**Basicamente é para saber como GC trabalha*/

### 07  Quais são as armadilhas comuns ao usar canais com Buffer e como evita las os DEATHLOCKs
/***Canais com Buffer é quando abrimos uma Memoria para pode varios valores no Channel*/
/**Sem BUffer é o padrão entrada e saida, só escrevo e (alguem) ou se houver leitura, e só leio se (alguem ) ou se estiver escrevendo */
# OBS: Se começar a LER em um Channel q NÃO Buffer e vasio ficará com codigo travado para sempre, o mesmo ser for ESCREVER se não tem ninguem para Ler, codigo Travado, preso.
/**Quando tem Buffer, consigo ESCREVER e sair da execução e se consegue LER e esperar  alguem tenha ESCREVER sem ficar travado ou preso */
/**Porem se o Buffer acabar, passa a ser bloqueante, ou seja um DEATHLOCK*/
/**Outro problema é o inverso, onde criamos um Buffer de 1000.000 e não usamos, isto locará muita memoria*/

### 08 Explique o funcionamento do tipo INTERFACE{}/any VAZIA em Go e seus impactos de Perfomance 
/**Interface{} ou Any que é o substituto um tipo de ALIAS, é um forma GENERICA de escrever qualquer TIPO, Ex. Tipo Any do Typescript */
/**Foi criado o ALAIS de ANY, o problema é que será criado um OverHEAD de valores algo com um formato descolhecido */
/**Isto gera o Box and UnBox onde o Go toda hora tem que ler para descobir o que tem nesta tipagem ou fazer CAST no codigo para poder usar o tipo correto */
/**Com isto temos que usar GENERICS, VALIDAÇÔES e CASTING para todos os lados */
/**É recomendado o uso quando recebemos jSON e não precisamos mapear todos os valores, neste caso usamos um MAP de String ANY ou de INTERFACE{} Vazia*/
# Obs: Gera problema de Performace

### 09 Como estruturar um sistema de Microserviços em Go p garantir escalabilidade e resiliência
/**Ou seja como fazer microserviços que seja resiliente, adicione e remova recursos quando necessários*/
## 01º Context
/**Neste caso usaremos o Context em Go que é muito podereso*/
/**O Context será usado para criar deathLine para GoRoutines */
/**O Context para criar o Cancel para matar GoRotunes q não estão sendo usadas, destsa forma melhoraremos o uso de recursos e Performace**/
## 02º Trace Ability
/**Trace Ability cria LOGs e Open Telemetry usando o B3CD com a questão do Zipkin*/
## 3º Secretaker e rate limits
/**Podemos usar Mensaagens assincronas e Filas ao invez de usar metodos comuns que fazem requisisções diretas*/

### 10 QUal o modelo de memória em GO ? E como garantir visibilidade e evitar raceConditions
/**POdemos usar Mutex*/
/**POdemos usar Semaforo */
/*Operações Atomicas em caso de Inteiros**/

### 11 Como lidar com Panics e Recuperar a execução sem perder a integridade do programa ?
/**Nescaso usaremos o RECOVER*/
/***Colocaremos o Recover + defer dentro o Metodo, caso haja um Panic, isto volta para Recover e conseguiremos uma nova execcução*/
/***Temos a biblioteca como Jingonic q ja usa o Recover Ex: Um Router com Recover, caso o repository quebre com Panic, isto iria repercutir no Service e no Router, e 
Jingonic seguraria a execução e não deixaria a aplicação terminar*/

