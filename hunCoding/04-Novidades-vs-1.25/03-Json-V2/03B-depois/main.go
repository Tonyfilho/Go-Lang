package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Computer struct {
	Brand string  `json:"brand"`
	Model string  `json:"model"`
	Price float64 `json:"price"`

	Memory `json:",inline"`

	DataDaCompra time.Time `json:"dataDaCompra,format:DateOnly"`

	MapOther map[string]any `json:"unknown"`
}

type Memory struct {
	Size int    `json:"size"`
	Type string `json:"type"`
}

func main() {
	// Antes de usar GoRoutines
	fmt.Println(" partir da versão 1.25 temos um update no Json, que nos permite fazer o processamento de forma mais simples e direta...")
	/**Usaremos o JSON com as novas funcionalidades da versão 1.25**/

	jsonData := `
{
    "brand": "Dell",
    "model": "XPS 13",
    "price": 1299.99,
    "size": 16,
    "type": "DDR4",
    "dataDaCompra": "2023-10-01T00:00:00Z",
    "ssd": true,
    "features": ["Touchscreen", "Backlit Keyboard"]
}
	`
    var computer Computer
	err := json.Unmarshal([]byte(jsonData), &computer)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Computer: %+v\n", computer)


	fmt.Println("Processamento finalizado!")

}
