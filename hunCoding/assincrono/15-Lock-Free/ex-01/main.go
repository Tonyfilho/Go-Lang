package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Lock Free : Quando Evitar Mutexes é Melhor")
	/**1º Criaremos um contador*/
	counter := 0
	/**2º temos q ter o WaitGroup, para garantir q todas terminem*/
	var wg sync.WaitGroup
	
	/**temos um for onde criaremos 10 Goroutines e cada uma alterará o valor do counter*/
	/*Fim do programa e contador de tem: 10*/
	/**Sempre retornará 10 pois a execução é rapida, mas quando fazemos 1000 Goroutines o negocio muda
	/**Temos a bendita conconrencia**/
	/**Fim do programa e contador de tem: 985 deveriamos ter 1000*/
	for i := 0; i < 1000; i++ {
		/**temos 10 ou 1000s GoRotunes em memoria usando a mesma Var*/
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++
			}()
		}
		wg.Wait()
		fmt.Printf("Fim do programa e contador de tem: %d\n", counter)
}
