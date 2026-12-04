package main

import (
	"fmt"
	"sync"
)

func main() {
	// Antes de usar GoRoutines
	fmt.Println(" partir da versão 1.25 deixaremos de usar alguns metodos do async...")
	var wg sync.WaitGroup

	// wg.Add(1)

	//go func(wg *sync.WaitGroup) {
	wg.Go(func() {
		// defer wg.Done()
		fmt.Println("Processando GoRoutines sem Add(), Done() e sem Parâmetros e sem Ponteiros...")

	})
	//}(&wg)
	wg.Go(func() {
		// defer wg.Done()
		fmt.Println("Processando GoRoutines sem Add(), Done() e sem Parâmetros e sem Ponteiros...")

	})
	wg.Go(func() {
		// defer wg.Done()
		fmt.Println("Processando GoRoutines sem Add(), Done() e sem Parâmetros e sem Ponteiros...")

	})

	wg.Wait()

	fmt.Println("Processamento finalizado!")

}
