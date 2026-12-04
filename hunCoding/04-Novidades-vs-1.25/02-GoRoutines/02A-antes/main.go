package main

import (
	"fmt"
	"sync"
)

func main() {
	// Antes de usar GoRoutines
	fmt.Println("Antes tinhamos que usar as GoRoutines desta forma com o async...")
	 var wg sync.WaitGroup
	 /**Poderiamos usar um For de 3 ou repetir o processo 3x */
	/**Tinhamos de criar o add*/
	 wg.Add(1) 
	 /*colocaremos um ponteiro para o WaitGroup como paramentro**/
	go func(wg *sync.WaitGroup) { 
		/**tinha que ser criado o done*/
		defer wg.Done()
		fmt.Println("Processando...")
	}(&wg)
	 wg.Add(1) 
	 /*colocaremos um ponteiro para o WaitGroup como paramentro**/
	go func(wg *sync.WaitGroup) { 
		/**tinha que ser criado o done*/
		defer wg.Done()
		fmt.Println("Processando...")
	}(&wg)
	 wg.Add(1) 
	 /*colocaremos um ponteiro para o WaitGroup como paramentro**/
	go func(wg *sync.WaitGroup) { 
		/**tinha que ser criado o done*/
		defer wg.Done()
		fmt.Println("Processando...")
	}(&wg)
	/**tinha que ser criado o wait no final*/
	wg.Wait()

	fmt.Println("Processamento finalizado!")

}