package main





import (
	"fmt"

)

type Computer struct {
	Brand string `json:"brand"`
	Model string `json:"model"`
	Price float64 `json:"price"`
	Memory `json:"memory"`
}

type Memory struct {
	Size int `json:"size"`
	Type string `json:"type"`
}


func main() {
	// Antes de usar GoRoutines
	fmt.Println(" Antes da versão 1.25 temos um update no Json, que nos permite fazer o processamento de forma mais simples e direta...")


	fmt.Println("Processamento finalizado!")

}