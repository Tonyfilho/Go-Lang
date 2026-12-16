package main

import (
	"fmt"
	"time"
)

/**Exemplo Fácil*/
/**Aqui ele NÃO é performatico, imagine q coloquemos 1000000*/
/**Vai ter q iterar ate chegar no valor de n*/
/*Quanto maior o numero, mais iterações serão necessárias*/
/**Desse modo, a complexidade temporal é O(n)*/

func findSumIterate(n int) (sum int) {
	for i := 1; i <= n; i++ {
		sum += i
	}
	fmt.Println("Soma dos números de 1 a", n, "é:", sum)
	return sum

}


/**Exemplo Difícil*/
/**Aqui ele é performatico, imagine q coloquemos 1000000*/
/**Sem for e sem iterar, bastando usar a fórmula*/
/**A complexidade temporal é O(1)*/
func findSum(n int) int {

	localN := n * (n + 1) / 2
	fmt.Println("Soma dos números de 1 a", n, "é:", localN)
	return localN

}

func main() {
	fmt.Println("Complexidade de tempo FindSum(99999999999)")
	timeStart := time.Now()
	findSum(99999999999)
	timeEnd := time.Now()
	fmt.Println("Tempo de execução **mais** Performático:", timeEnd.Sub(timeStart).Microseconds())
	fmt.Println("-----------------------------------------------------")
	
	fmt.Println("Complexidade de tempo FindSumIterate(99999999999)")
	timeStart2 := time.Now()
	findSumIterate(99999999999)
	timeEnd2 := time.Now()
	fmt.Println("Tempo de execução **menos** Performático:", timeEnd2.Sub(timeStart2).Microseconds())

	//exemploFacil(5)
}
