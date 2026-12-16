package main

import "fmt"

/***Exemplo básico***/
func exemploBasico(a, b, c int) {
	fmt.Println("Exemplo básico de função")
	sum:= a + b + c
	avg:= sum / 3
	fmt.Println("Soma:", sum)
	fmt.Println("Média:", avg)
}
func main() {
	fmt.Println("Introdução a Algoritmos")
	exemploBasico(10, 20, 30)

}