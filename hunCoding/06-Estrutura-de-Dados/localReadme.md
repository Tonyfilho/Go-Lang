#### Introdução a Estrutura de Dados Ou DSA

## Na programação, DSA é a abreviação de Data Structures and Algorithms (Estruturas de Dados e Algoritmos). Refere-se à combinação central de "estruturas de dados" e "algoritmos" em ciência da computação

https://github.com/HunCoding/data-structures-go

/\*PlayList de Estrutura de Dados em GO\*\*/

### Aula 01

https://www.youtube.com/watch?v=wSpGkpMmtDk&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO

# Imagem 01

/\*_Um recado de quem sabe muito_/

# Imagem 02

/**POrque estudar estrutura de dados ?*/
/*Conhecendo conseguirá criar soluções eficientes e otimizadas p problemas do mundo real**/
/\*_Conhecendo as Ferramentas Map, List Strings fica mais fácil desenvolver Soluções Lógicas do caso_/

# Imagem 03

/**Quanto tempo leva para dominar o DSA ?*/
/***Precisa se dedicar de 4 a 8 meses de Prática do DSA*/
/\*\*Demora a entender, Arvore, Listas, HashTables e outros*/

# Imagem 04

/**O que veremos ?**/
/_\*\*Os Tipos, Linear e Não Linear_/

## Linear : Linked List, Lista ligada, Lista, Array, Slice, Queeu(Fila) Stack(Pilha), Lista Dublamente ligada, Lista Circulares etc.

## Não Linear : Tree(Árvore), Graph(Grafo)

# Imagem 05

/**Exemplo de Linear: Um Array\*/
/**Começa no indice 0 e vai ate (n-1), onde N é o tamanho do Array\*/

# Imagem 05B

/**Exemplo de Não Linear\*/
/**àrvore é Não linear porque não armazena Seguenciamente, é Hierárquica, os elementos são organizados em varios Níveis\*/

### Aula 02 Introdução à algoritmos | DSA em GoLang #2

https://www.youtube.com/watch?v=o3dtf8nCzkA&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=3

# Imagem 01

/\*_Introdução aos algoritimos_/

# Imagem 02

/**Algoritimos é um conjunto de instruções em programação**/
/**No dia dia, poderiamos dar o exemplo de um livro de receita onde temos uma passo a passo de uma forma de fazer um CHÁ\*/
/**Esquenda a agua*/
/\*\*Colocar o Chá na caneca*/
/**Adicionar agua quente\*/
/**Adicionar Chá em outras canecas*/
/\*\*Perguntar se alguem quer acuçar? Se sim adicione. Senão, não faça mnada*/
/**Saboreie...\*/
/**As coisas q irão a contecer no Algoritimo, serão as que forem escrita no codigo\*\*/

## Em resulmo é conjunto de instruções Olhe o exemplo da aula no arq. main.go

/**Somar os 3 numeros e por em uma Var\*/
/**Criar a media da soma e por em uma Var*/
/\*\*Printar*/

### Aula03 Introdução à análise de algoritmos | DSA em GoLang #3

https://www.youtube.com/watch?v=hTJf86YYT5w&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=3

# Imagem 01B

/**Como ja sabemos um Algoritmo é um conjunto de instruções\*/
/**Algoritomo são um conj. de comando q resolvem o um problema, podemos encontrar varias forma de fazer a mesma coisa e com perfomace diferente mas no mesmo lugar\*/

# Obs: Não existe apenas 1 forma de resolver um certo problema Ex:

/**Somar numeros naturais ate N.\*/
/**Ou seja independente do numero, tem que somar, se por 10 seria 1+2+3+4 e for 15 seria 1 + 2+3+4+5 \*/

# Veja o codigo no main.go

/**O fácil será MENOS Performatico\*/
/**O Dificil será MAIS Performatico\*/

# Imagem 02

/\*_Com isto temos as considerações a fazer _/

# O que é melhor complexidade de Tempo ou de Espaço ?

### Aula04 Complexidade de tempo | DSA em GoLang #4

https://www.youtube.com/watch?v=cqSLSVIHhJs&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=5

/**O que é a Time Complexity\*/
/**Aqui vemos o Time Complexity, quanto maior o PayLoad, maior o tempo de execução na função menor performatica\*\*/

# Imagem 01

/**È a Forma simples de ter uma noção de quanto tempo seu algoritimo levaria p terminar a execução.\*/
/**Ou seja quanto mais INPUT mais tempo ele vai demorar\*/
/\*\*O Input recebido nos ajuda a ter uma ideia de como o algoritmo vair performar

# Veja o codigo no main.go

Ex: se for um numero maior, tende a demorar mais*/
/\*\*Veja a saida no terminal*/

/**Complexidade de tempo FindSum(99999999999)
Soma dos números de 1 a 99999999999 é: 932355974711512064
Tempo de execução **mais\*_ Performático: 0_/

/**Complexidade de tempo FindSumIterate(99999999999)
Soma dos números de 1 a 99999999999 é: 932355974711512064
Tempo de execução **menos\*_ Performático: 21753477_/

### Aula05 Complexidade de Espaço | DSA em GoLang #5

# Imagem 01

https://www.youtube.com/watch?v=rmO7JoCUsck&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=5
/\*_O que seria Space Complexity ?_/

# Imagem 02

/**Seria a possivel quantidade de memoria que um Algoritmo utiliza para terminar sua execução\*/
/**È a Medida de espaço em RAM para executar uma algoritmo*/
/\*\*Ou seja alem do tempo de execução temos o Quanto de Memoria usamos para Executar*/

# Imagem 03

/**O(1) Significa q o espaço usado é constante, não importa o tamanho de entrada\*/
/**O(n) Significa q os espaço aumenta linearmente com o tamanho da entrada\*/

# Obs: O(n) sempre vai demorar mais e vai usar mais memoria

/\*_Se o Input é UNICO será O(1), mas se Input for dinamico ou seja sem muda, ele será O(n)_/

### Aula06 Notações Assintóticas | DSA em GoLang #6

# Imagem 01

https://www.youtube.com/watch?v=EM0AU46zjUA&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=8

/**È aqui q entedemos o que seria o O(1) ou O(n) e outras\*/
/**Porque existem estas anotações e porque existem o O(n) antes de um Numero e porque existe um Numero depois ?\*/

# Imagem 02 O que seria uma análise Assintótica ?

/**É um atecnica usada p avaliar o desempenho de algoritmos. Á medida q o tamanho da entrada cresce p o infinito \*/
/**Ela nos ajuda a entender como o tempo de execução ou espaço necessário se comporta à medida q os problema se tornam cada vez maiores*/
/\*\*As vezes otimizar um aspecto seja tempo ou espaço pode piorar o outro.*/
/\*_O Equilibrio é a forma de solucionar_/

# Imagem 03 As Notações Assintóticaas são formulas matematicas.

/**São Formulas de descrever o tempo de execução de um algoritimo\*/
/**Imagine um carro onde queremos saber a perfomance por Km com 1Litro de gasolina*/
/\*\*Seria algo assim*/

# estrada 25Km/L

# cidade 10Km/L

# cidade e estrada 15Km/L

/\*_A notação Assintótics vai nos ajudar a definir_/

# O pior caso

# O médio caso

# O melhor caso

### Aula08 Analise e regras para calcular notação Big O | DSA em GoLang #8

# Imagem 01

https://www.youtube.com/watch?v=CceOQ-nFSaw&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=7

# Imagem 02 Revisando Notação BIG O (O)

/_\*\*A Notação Big O é mais usada e o que mais precisamos saber_/

# Big O é uma forma de descrever "quanto o tempo (ou memória) de um algoritmo cresce quando a entrada cresce".

/**É a forma de definir o limite SUPERIOR(upper bound) de um algoritimo de execução\*/
/**Isto exemplifica qualo temanho maximo que uma aplicação levaria p executar\*/

# 100s seria 100 Segundos

/\*_Ex: Se colocarmos um algoritmo execute no maximo 100s em seu pior tempo, isso quer dizer q temos um UPPER BOUND, onde não teríamos cenários onde demoraria mais do quue 100s_/

# Imagem 03 Regras da notação BIG O

/\*_Imagine q temos um PC com somente 1 Core e ele executa 1 tarefa de cada vez_/

# Neste caso cada ação de "assign" Ex: (var int x = 5) custa 1 unidade de tempo

/\*_Ou seja cada atribuição de valor em uma vsariavel custa 1 unidade de tempo_/

# Neste caso cada ação de "return" custa 1 unidade de tempo

/**Ou seja retorna x ou qualquer valor custa 1 unidade de tempo\*/
/**Ou seja esta parte do codigo toma 1 unidade de tempo\*/

# Neste caso cada operação aritmética Ex:(x+Y) custa 1 unidade de tempo

/\*_Ou seja para cada operação, Ex. y / x e depois x + 3 , vai custar 1 unidade de tempo_/

# Neste caso cada operação logica Ex: (x && y == true) custa 1 unidade de tempo

/\*_Ou seja x <= y qualquer uma custa 1 unidade de tempo_/

# Outras pequenas operações tb custam 1 unidade de tempo

/**Mas para ordem menores, sempre descosiderá do calculo\*/
/**vamos supor que desse este valor o algoritmo\*/

## T = n(quadrado) + 3n + 1 ==> O(n(quadrado))

/**Tudo q for abaixo de n(quadrado) podemos ignorar*/
ficando ==> O(n(quadrado))
/***temos q desconsiderá as constantes/

# Imagem 1A O que é Big O, em uma frase

/**Big O é uma forma de descrever "quanto o tempo (ou memória) de um algoritmo cresce quando a entrada cresce".\*/
/**Não é sobre quanto tempo em segundos. É sobre como o tempo aumenta quando n aumenta.\*/

### Big O by A.I

# imagem 04 O que é Big O, em uma frase

/**Big O é uma forma de descrever "quanto o tempo (ou memória) de um algoritmo cresce quando a entrada cresce".\*/
/**Não é sobre quanto tempo em segundos. É sobre como o tempo aumenta quando n aumenta.\*/

# Exemplo Concreto

## Se n = 10 leva 10 operações, e n = 100 leva 100 operações → cresce linearmente → O(n).

## Se n = 10 leva 100 operações, e n = 100 leva 10.000 → cresce quadraticamente → O(n²).

# Imagem 05 Por que isso importa no dia a dia

/\*_Porque a diferença explode quando n fica grande. Olhe esta tabela (nº de operações aproximado):_/

# Imagem 06 O(1)--Tempo Constantes

## As classes mais comuns (da melhor para a pior)

/**O tempo não depende do tamanho da entrada. Sempre a mesma coisa.*/
/***Tb é O(1)/_
/\*\*Acessar o Mapa[chave]_/
/**Append quando há capacidade sobrando\*/
/**Len(s)\*/

# Imagem 07 O(log n) — Logarítmico

/**Cada passo divide o problema pela metade. Clássico: busca binária.\*/
/**Com 1 milhão de elementos, faz no máximo 20 comparações (porque 2²⁰ ≈ 1 milhão). Muito rápido._/
/* Saida /*
/**Busca binária em um array ordenado retornando índice 2: 2
Busca binária em um array ordenado não encontrado: -1**/

# Imagem 08 O(n) — Linear
/**O tempo cresce proporcional ao tamanho. Você percorre cada elemento uma vez.*/
/**saida*/
/**Soma de todos os elementos em uma slice: 15*/

# Imagem 09 O(n log n) — Quase Linear
/**Aparece em ordenação eficiente (merge sort, quicksort no caso médio, sort.Slice do Go).*/
/**Você não vê o n log n no código — está dentro da biblioteca. Mas é o custo de ordenar.*/

# Imagem 10 O(n ao Quadrado) — O(n²) — quadrático
/**Loop dentro de loop, cada um percorrendo n.**/
/**Se n = 1.000, faz ~500.000 comparações. Se n = 10.000, faz ~50 milhões. Dói.*/

# Imagem 11 O(2ⁿ) — exponencial  
/**Cada elemento dobra o trabalho. Exemplo: Fibonacci recursivo ingênuo.*/
/**. O que é uma "tupla"?
Uma tupla é apenas um conjunto de valores agrupados, na ordem em que aparecem. Não é um tipo especial de dado — é só uma forma de dizer "vários valores juntos, em sequência".
*/


/**Em Go não existe um tipo "tupla" como em Python. O que existe é a atribuição múltipla (multiple assignment): você pode atribuir vários valores a várias variáveis de uma vez só, separados por vírgula:**/
# a, b = b, a+b
/** multiple assignment.**/
/**Aqui, o lado direito (b, a+b) é uma "lista de valores" e o lado esquerdo (a, b) é uma "lista de variáveis". O Go chama isso de atribuição paralela ou atribuição simultânea. Quando eu disse "tupla" antes, foi só uma forma informal de me referir a esse par de valores (b, a+b). Desculpa pela confusão — o termo técnico em Go é multiple assignment.**/

# 2. Por que a, b = b, a+b funciona e a = b; b = a+b não?
## A regra de ouro do Go
/**Primeiro avalia TODOS os valores do lado direito (usando os valores antigos das variáveis).
Só depois atribui esses valores às variáveis do lado esquerdo.
Ou seja, é como se o Go guardasse os resultados "numa gaveta" antes de mexer nas variáveis.*/
# Exemplo concreto: a = 2, b = 3
/**Queremos que o novo a vire 3 (o antigo b) e o novo b vire 5 (2+3).*/
/**Fase 1 — avaliar o lado direito (com os valores antigos):*/
# b → 3
# a+b → 2 + 3 → 5
/**Os valores ficam "guardados": [3, 5]*/
/**Fase 2 — atribuir:*/
# a = 3
# b = 5
/**Resultado: a = 3, b = 5 ✅*/

/*❌ Com duas linhas separadas**/
/**O problema é que a linha 2 usa o novo valor de a (que já foi sobrescrito), e não o antigo.*/
# Imagem 12 e 12B
