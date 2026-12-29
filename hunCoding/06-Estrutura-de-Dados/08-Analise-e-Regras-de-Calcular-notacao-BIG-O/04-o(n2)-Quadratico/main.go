package main

import (
	"fmt"
)

func temDuplicados(s []int) bool {
	fmt.Println("O(n²) — quadrático - Loop dentro de loop, cada um percorrendo n.")
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ { // Loop dentro de loop, cada um percorrendo n.
			if s[i] == s[j] {
				return true
			}
		}
	}
	return false

}

func temDuplicadosMap(s []int) bool {
	fmt.Println("O(n) — linear - A versão O(n) usa um map:.")
	fmt.Println("Troca memória (o map) por velocidade. Esse é o trade-off clássico: tempo vs espaço.")
	vistos := make(map[int]bool)
	for _, v := range s {
		if vistos[v] {
			return true
		}
		vistos[v] = true
	}

	return false

}

func main() {
	fmt.Println("O que é Big O, em uma frase? Big O é uma notação matemática usada para descrever o desempenho ou complexidade de um algoritmo em termos do tamanho da entrada.")
    souDuplicado := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
    fmt.Println("Resultado tem duplicados: ", temDuplicados(souDuplicado))
	fmt.Println()

	fmt.Println("Resultado tem duplicados (versão O(n)): ", temDuplicadosMap(souDuplicado))
	fmt.Println()


}
