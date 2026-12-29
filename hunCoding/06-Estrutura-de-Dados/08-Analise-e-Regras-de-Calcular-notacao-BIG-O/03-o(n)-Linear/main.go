package main

import (
	"fmt"
	"sort"
)



func ordenarSlice(s []int)  {
 sort.Slice(s, func(i, j int) bool { return s[i] < s[j]})
}

func main() {
	fmt.Println("O que é Big O, em uma frase? Big O é uma notação matemática usada para descrever o desempenho ou complexidade de um algoritmo em termos do tamanho da entrada.")
	fmt.Println("O (n log n) - Aparece em ordenação eficiente (merge sort, quicksort no caso médio, sort.Slice do Go).")
	s := []int{1, 50, 0, 4, 2, 3, 5, 6, 7, 8, 9}
	ordenarSlice(s)
	fmt.Println("Slice ordenada:", s)
	fmt.Println("O (n log n) - Você não vê o n log n no código — está dentro da biblioteca. Mas é o custo de ordenar.")

}
