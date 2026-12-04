#### Versão do Go 1.25 algumas mudanças e updates
## 01 GarbatColection
/*1ª GarbatColection se tornou sendo a a dcumentação 10% masi performatico*/

##  02 GoRoutines 
# Ex02A é o padrão ate antes do update
/**Este era o padrão quando usamos em Works , onde temos varias goRoutines sendo usada dentro de uma função*/
/*Colocamos um For de any works e criamos any goRoutines**/

# Ex02B
/*Qual foi a melhora q temos nesta versão?: **/
/**Aparti da versão 1.25 ja não precisamos chamar o Add() e Done()*/
/**o inves de termos uma função anomima usaremos a wg.Go()**/
/**Não precisamos mais receber o async no paramentro*/



## 03 Json Versão2
/**Houve uma update na versão do Json*/
/**Sumularemos uma condição hipotetica onde temos temos uma struct de um computador e temos um Json vindo*/

# Ex03A temos o padrão usado antes da versão 1.25

# Ex03B temos o Nov padrão usado depois da versão 1.25

/**01- Quando usamos struct dentro de struct, podemos aqgora por a anotação json:, inline para  mostrar que temos um objeto dentro de outro Memory `json:",inline"`*/
/**02- Podemos formatar o padrão horas usando DataDaCompra time.Time `json:"dataDaCompra,format:DateOnly */
/**03 É a opção de não mapear todos os campos de um Json recebido*/
/**Neste caso teremos um Map de (Ex: string) do tipo ANY, map[string]any `json:"unknown"`*/
/*Todos os campos que não mapeamos Ex: Brand, MOdel, Price , Memory, DataDaCompra IRÃO se jogados dentro de MapOther**/

/*O Map se encontra zerado, pois temos que usar o comando **/
# set GOEXPERIMENT=jsonv2 
# go run main.go go run main.go
/**saida: Computer: {Brand:Dell Model:XPS 13 Price:1299.99 Memory:{Size:16 Type:DDR4} DataDaCompra:2023-10-01 00:00:00 +0000 UTC MapOther:map[]}*/
## Obs: mesmo rodando set GOEXPERIMENT=jsonv2 e go run main.go a variavel Map continua vazia nesta versão

## 04 Variaveis de Cors rodando no Max Procs
/**Este é um pacote que é runTime*/
/*Esta mudança vem para ser usada com o Docker, onde que antes quando setavamos a quantidade de CPUs na linha de comando do Docker isto não funcionava **/

