package main

import (
	"fmt"
	"runtime"
)



func main() {

	fmt.Println(" Quantas variaveis rodando no MaxProcs?")
     /**temos uma variavel */
	 runtime.GOMAXPROCS(1)
	 /**temos duas variaveis */
	 runtime.GOMAXPROCS(2)	

	 runtime.NumCPU()
	 fmt.Println("Numero de CPUs MaxProcs: ", runtime.GOMAXPROCS(1))
	 fmt.Println("Numero de CPUs: ", runtime.NumCPU())


	 

	fmt.Println("Processamento finalizado!")

}
