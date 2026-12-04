package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Lock Free : Usando Mutex como exemplo padrão")
	/**1º Criaremos um contador*/
	counter := 0
	/**2º temos q ter o WaitGroup, para garantir q todas terminem*/
	var wg sync.WaitGroup
	/**3º criamos o Mutex e resolveremos o problema de concorrencia*/
	var mu sync.Mutex

	for i := 0; i < 1000; i++ {
		/**temos 10 ou 1000s GoRotunes em memoria usando a mesma Var*/
		wg.Add(1)
		go func() {
			/**Por padrão antes de atribuirmos usaremos o mutex*/
			mu.Lock()
			defer wg.Done()
			counter++
			mu.Unlock()
			}()
		}
		wg.Wait()
		fmt.Printf("Fim do programa e contador de tem: %d\n", counter)
}
