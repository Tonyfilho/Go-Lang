#### Introdução a Estrutura de Dados Ou DSA
## Na programação, DSA é a abreviação de Data Structures and Algorithms (Estruturas de Dados e Algoritmos). Refere-se à combinação central de "estruturas de dados" e "algoritmos" em ciência da computação
https://github.com/HunCoding/data-structures-go

/*PlayList de Estrutura de Dados em GO**/
### Aula 01
https://www.youtube.com/watch?v=wSpGkpMmtDk&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO

# Imagem 01
/**Um recado de quem sabe muito*/
# Imagem 02
/**POrque estudar estrutura de dados ?*/
/*Conhecendo conseguirá criar soluções eficientes e otimizadas p problemas do mundo real**/
/**Conhecendo as Ferramentas Map, List Strings fica mais fácil desenvolver Soluções Lógicas do caso*/
# Imagem 03
/**Quanto tempo leva para dominar o DSA ?*/
/***Precisa se dedicar de 4 a 8 meses de Prática do DSA*/
/**Demora a entender, Arvore, Listas, HashTables e outros*/

# Imagem 04
/**O que veremos ?**/
/***Os Tipos, Linear e Não Linear*/
## Linear : Linked List, Lista ligada, Lista, Array, Slice, Queeu(Fila) Stack(Pilha), Lista Dublamente ligada, Lista Circulares etc.
##  Não Linear : Tree(Árvore), Graph(Grafo)

# Imagem 05
/**Exemplo de Linear: Um Array*/
/**Começa no indice 0 e vai ate (n-1), onde N é o tamanho do Array*/

# Imagem 05B
/**Exemplo de Não Linear*/
/**àrvore é Não linear porque não armazena Seguenciamente, é Hierárquica, os elementos são organizados em varios Níveis*/


### Aula 02 Introdução à algoritmos | DSA em GoLang #2
https://www.youtube.com/watch?v=o3dtf8nCzkA&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=3
# Imagem 01 
/**Introdução aos algoritimos*/
# Imagem 02
/**Algoritimos é um conjunto de instruções em programação**/
/**No dia dia, poderiamos dar o exemplo de um livro de receita onde temos uma passo  a passo de uma forma de fazer um CHÁ*/
/**Esquenda a agua*/
/**Colocar o Chá na caneca*/
/**Adicionar agua quente*/
/**Adicionar Chá em outras canecas*/
/**Perguntar se alguem quer acuçar? Se sim adicione. Senão, não faça mnada*/
/**Saboreie...*/
/**As coisas q irão a contecer no Algoritimo, serão as que forem escrita no codigo**/
## Em resulmo é conjunto de instruções Olhe o exemplo da aula no arq. main.go
/**Somar os 3 numeros e por em uma Var*/
/**Criar a media da soma e por em uma Var*/
/**Printar*/

### Aula03 Introdução à análise de algoritmos | DSA em GoLang #3

https://www.youtube.com/watch?v=hTJf86YYT5w&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=3

# Imagem 01B
/**Como ja sabemos um Algoritmo é um conjunto de instruções*/
/**Algoritomo são um conj. de comando q resolvem o um problema, podemos encontrar varias forma de fazer a mesma coisa e com perfomace diferente mas no mesmo lugar*/
# Obs: Não existe apenas 1 forma de resolver um certo problema Ex:
/**Somar numeros naturais ate N.*/
/**Ou seja independente do numero, tem que somar, se por 10 seria 1+2+3+4 e for 15 seria 1 + 2+3+4+5 */
# Veja o codigo no main.go
/**O fácil será MENOS Performatico*/
/**O Dificil será MAIS Performatico*/
# Imagem 02
/**Com isto temos as considerações a fazer */
# O que é melhor complexidade de Tempo ou de Espaço ?

### Aula04 Complexidade de tempo | DSA em GoLang #4
https://www.youtube.com/watch?v=cqSLSVIHhJs&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=5

/**O que é a Time Complexity*/
/**Aqui vemos o Time Complexity, quanto maior o PayLoad, maior o tempo de execução na função menor performatica**/
# Imagem 01
/**È a Forma simples de ter uma noção de quanto tempo seu algoritimo levaria p terminar a execução.*/
/**Ou seja quanto mais INPUT mais tempo ele vai demorar*/
/**O Input recebido nos ajuda a ter uma ideia de como o algoritmo vair performar
# Veja o codigo no main.go
Ex: se for um numero maior, tende a demorar mais*/
/**Veja a saida no terminal*/

/**Complexidade de tempo FindSum(99999999999)
Soma dos números de 1 a 99999999999 é: 932355974711512064
Tempo de execução **mais** Performático: 0*/

/**Complexidade de tempo FindSumIterate(99999999999)
Soma dos números de 1 a 99999999999 é: 932355974711512064
Tempo de execução **menos** Performático: 21753477*/

### Aula05 Complexidade de Espaço | DSA em GoLang #5
# Imagem 01
https://www.youtube.com/watch?v=rmO7JoCUsck&list=PLm-xZWCprwYTEKad8bM1H0kxHxDMlzXeO&index=5
/**O que seria Space Complexity ?*/
# Imagem 02
/**Seria a possivel quantidade de memoria que um Algoritmo utiliza para terminar sua execução*/
/**È a Medida de espaço em RAM para executar uma algoritmo*/
/**Ou seja alem do tempo de execução temos o Quanto de Memoria usamos para Executar*/
# Imagem 03
/**O(1) Significa q o espaço usado é constante, não importa o tamanho de entrada*/
/**O(n) Significa q os espaço aumenta linearmente com o tamanho da entrada*/
# Obs: O(n) sempre vai demorar mais e vai usar mais memoria
/**Se o Input é UNICO será O(1), mas se Input for dinamico ou seja sem muda, ele será O(n)*/

