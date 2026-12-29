package main

import "fmt"

/**O(log n) - Complexidade de tempo logarítmica */
/**O tempo cresce logaritmicamente com o tamanho da entrada*/

func buscaBinaria(s []int, alvo int) int {
	// Implementação de busca binária aqui
	inicio, fim := 0, len(s)-1
	for inicio <= fim {
		meio := (inicio + fim) / 2
		if s[meio] == alvo {
			return meio
		}
		if s[meio] < alvo {
			inicio = meio + 1 //desloca o início para a metade direita
		} else {
			fim = meio - 1 //desloca o fim para a metade esquerda
		}
	}
	return -1 // elemento não encontrado
}

func main() {
	fmt.Println("O que é Big O, em uma frase? Big O é uma notação matemática usada para descrever o desempenho ou complexidade de um algoritmo em termos do tamanho da entrada.")
	fmt.Println("O (log n) - Complexidade de tempo logarítmica")
	fmt.Println("Busca binária em um array ordenado retornando índice 2:", buscaBinaria([]int{1, 2, 3, 4, 5}, 3))
	fmt.Println("Busca binária em um array ordenado não encontrado:", buscaBinaria([]int{1, 2, 3, 4, 5}, 6))
	fmt.Println("O (log n) - Cada passo divide o problema pela metade. Clássico: busca binária.")

}
