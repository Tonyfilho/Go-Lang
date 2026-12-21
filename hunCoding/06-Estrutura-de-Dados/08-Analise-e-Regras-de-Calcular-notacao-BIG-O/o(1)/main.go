package main

import "fmt"

/**O(1) - Complexidade de tempo constante */
/**O tempo não depende do tamanho da entrada, sempre será a mesma coisa*/

func primeiroElemento(array []int) int {
	return array[0]
}

func main() {
	fmt.Println("O que é Big O, em uma frase? Big O é uma notação matemática usada para descrever o desempenho ou complexidade de um algoritmo em termos do tamanho da entrada.")
	fmt.Println("O (1) - Complexidade de tempo constante")
	fmt.Println("Primeiro elemento do array:", primeiroElemento([]int{1, 2, 3, 4, 5}))
	fmt.Println("Tb é O(1) - Acessar mapa[chave]")
	fmt.Println("Tb é O(1) - append quando há capacidade sobrando")
	fmt.Println("Tb é O(1) - len(s)")
}
