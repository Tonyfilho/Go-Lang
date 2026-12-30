package main

import (
	"fmt"
)

func fibonacciExponencial(n int) int {
	fmt.Println("Cada elemento dobra o trabalho. Exemplo: Fibonacci recursivo ingênuo.")
	fmt.Println("fib(40) faz ~1 bilhão de chamadas. Inviável. ")
	if n <= 1 {
		return n
	}
	return fibonacciExponencial(n-1) + fibonacciExponencial(n-2)
}

func fibonacciExponencialIterativo(n int) int {
	fmt.Println("A versão iterativa é O(n), enquanto a versão recursiva é O(2ⁿ).")
	/**1. Caso base (n <= 1)*/
	/*Se n = 0 → retorna 0*/
	/*Se n = 1 → retorna 1**/
	/**Isso cobre os dois primeiros valores da sequência, que não precisam de cálculo.*/
	if n <= 1 {
		return n
	}
	/**2. Inicialização*/
	/**a = F(0) = 0*/
	/**b = F(1) = 1*/
	/**A ideia é que, a cada iteração, a e b representem dois valores consecutivos da sequência
	, e vamos "deslizando" essa janela para frente.*/
	a, b := 0, 1

	/**3. Iteração*/
	/**Para cada número de 2 até n, calculamos o próximo número da sequência.*/
	/**Começamos em i = 2 porque F(0) e F(1) já estão em a e b.*/
	/**A linha a, b = b, a+b faz uma atribuição simultânea (ou  multiple assignment..)
	 Isso é crucial: o Go avalia o lado direito antes de atribuir, então:*/
	 /**novo a = antigo b*/
	 /**novo b = antigo a + antigo b*/
	for i := 2; i <= n; i++ {
		/**OBS: Se fosse feito em duas linhas separadas (a = b; b = a+b), daria errado, 
		porque a já teria sido sobrescrito.*/
		a, b = b, a+b
	}
	return b

}

func main() {
	fmt.Println("O que é Big O, em uma frase? Big O é uma notação matemática usada para descrever o desempenho ou complexidade de um algoritmo em termos do tamanho da entrada.")
	fmt.Println("O(2ⁿ) — exponencial")

	fmt.Println("Exemplo: Fibonacci recursivo ingênuo. Cada elemento dobra o trabalho. fib(40) faz ~1 bilhão de chamadas. Inviável. Saida: vamos por somente 4", fibonacciExponencial(4))

	fmt.Println("Versão iterativa:")
	fmt.Println("Exemplo: Fibonacci iterativo. O(n). Saida: ", fibonacciExponencialIterativo(40))

	fmt.Println()


}
