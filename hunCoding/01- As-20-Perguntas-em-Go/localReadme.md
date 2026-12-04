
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
/*O que quem perguntou quer saber é: Como o scheduler faz para criar as goRotunes dentro do projeto**/
/**Go Usa o modelo M:N onde M são as gorotunes e N são as threads do sistema disponiveis para a aplicação Go*/
/**O que o schedule faz: È gerenciar as goRoitines e suspender a execução para otimizar o uso de threads dentro do S.O*/
# Demos saber sobre: 
# Preempção COOPERATIVA:
/**🤝 Preempção Cooperativa (O Passado do Go), No Go, até a versão 1.13*/
/**O Problema: Se uma goroutine entrasse em um loop muito longo (sem chamar outras funções), ela nunca passaria por um ponto de checagem. Ela ficaria "girando" e monopolizando o processador (P), impedindo que outras goroutines rodassem naquele thread*/

# Preempção PREMPTIVA:
/**⚡ Preempção Preemptiva (O Presente do Go)*/

/**A preempção preemptiva (ou não-cooperativa) é a interrupção forçada. O agendador não pede licença; ele simplesmente interrompe a execução da goroutine, salva o estado e coloca outra para rodar, garantindo que nenhuma goroutine monopolize a CPU por tempo indeterminado.*/


### 02 Quais são os impactos do Garbage Collector em sistema de baixa latencia? E como mitigar esses impactocos
 /**O GC é muito usado no Go, mas pode fazer pauzar nbos gerenciamento causando Latencias, podemos usar a variável do GC para gerenciar isto 
 lá no Main.go, ou evitando loops críticos evitando variaveis temporárias em muitos lugares, usar menos alocação dinamica*/

/**O conselho que você ouviu está correto, mas precisa ser entendido com a lógica do GC do Go: o GC do Go é um coletor de "marcação" (mark), e seu trabalho principal é rastrear ponteiros para descobrir quais objetos ainda estão "vivos". Portanto, tudo o que aumenta a quantidade de objetos "vivos" ou a frequência de alocação vai, consequentemente, aumentar a carga sobre o GC*/
# 🔄 Evitar "loops críticos" (Hot Loops): Reduzir alocações desnecessárias dentro de loops
/**"Loops críticos" geralmente se referem a loops executados com muita frequência (como loops que processam milhões de requisições ou iteram sobre grandes quantidades de dados). Dentro desses loops, se você alocar memória dinamicamente a cada iteração (por exemplo, criar um novo objeto, criar uma nova slice, converter strings, etc.), estará gerando uma enorme "taxa de alocação".*/
/**A frequência de disparo do GC do Go é diretamente proporcional à taxa de alocação de memória. Se você alocar memória freneticamente dentro de um loop crítico, o GC será acionado com muito mais frequência, consumindo CPU. Se você conseguir evitar essas alocações dentro do loop (por exemplo, reutilizando variáveis já existentes, usando sync.Pool, ou pré-alocando buffers fora do loop), conseguirá reduzir drasticamente a pressão sobre o GC.*/

# 📦 "Variáveis temporárias": Reduzir a fuga de objetos de curta duração
/**Variáveis temporárias" referem-se àquelas variáveis intermediárias criadas apenas para uso momentâneo. Em Go, se uma variável local "escapa" (escape) para fora de seu escopo (por exemplo, sendo retornada como ponteiro, ou capturada por uma goroutine), o compilador a alocará no heap, em vez de na stack.*/
/**Objetos no heap são gerenciados pelo GC, enquanto objetos na stack são liberados automaticamente com o retorno da função, sem custo para o GC. Portanto, a ideia central de "usar menos variáveis temporárias" é: evitar que variáveis temporárias desnecessárias escapem para o heap. Por exemplo, ao usar goroutines dentro de loops, a forma como você captura as variáveis do loop pode fazer com que variáveis temporárias adicionais sejam alocadas no heap. Reduzir essas variáveis temporárias desnecessárias significa reduzir a quantidade de objetos que o GC precisa escanear e gerenciar.*/

# 💾 "Usar menos alocação dinâmica": Reduzir objetos no heap gerenciados pelo GC
/**Alocação dinâmica (new, make, ou fazer variáveis escaparem) significa criar objetos no heap. Esses são exatamente os alvos que o GC precisa gerenciar. Quanto mais objetos no heap, mais tempo o GC leva para escanear e rastrear ponteiros.*/
## A documentação oficial do Go sugere algumas técnicas específicas:
/**Usar tipos de dados menores: Por exemplo, usar int8 em vez de int.*/
/**Reduzir o número de ponteiros em objetos: Objetos que não contêm ponteiros (como []byte) não são escaneados pelo GC, portanto uma slice de 1GB praticamente não afeta o tempo de GC. Substituir ponteiros por índices é uma boa técnica.*/
/**Usar sync.Pool para reutilizar objetos temporários: Isso pode reduzir o número de alocações e diminuir a pressão sobre o GC.*/




