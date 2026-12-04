package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	fmt.Println("Lock Free : Usando Atomic como exemplo padrão")
	/**1º Transformaremos o Counter em int64 para usamos Atomic*/
	var counter  int64

	var wg sync.WaitGroup

	//var mu sync.Mutex

	for i := 0; i < 1000; i++ {
		
		wg.Add(1)
		go func() {
		
			defer wg.Done()
			/**Removeremos o lock() e colocaremos o Atomic*/
			/**Passaremos a Ref de memoria, para sempre usar a mesma var*/
			/***e passaremos o valor q queremos adcionar por loop*/
			atomic.AddInt64(&counter, 1)

	
			}()
		}
		wg.Wait()
		fmt.Printf("Fim do programa e contador de tem: %d\n", counter)
}
