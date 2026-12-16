package main

import "fmt"

/**Exemplo Facil*/
/**Temos um Número n e queremos somar todos os números de 1 a n**/
/**Temos a Variável sum que armazena a soma */
/**Temos um For Loop que itera de 1 a n */
/**Em cada interção somaremos os valores e atribuiremos a sum */
/**Ou seja será 1 + 2 + 3 + ... + n */

func exemploFacil(n int) (sum int) {
	for i := 1; i <= n; i++ {
		sum += i
	}
	fmt.Println("Soma dos números de 1 a", n, "é:", sum)
	return sum

}

/**Exemplo Difícil*/
/**Temos um Número n e queremos somar todos os números de 1 a n**/
/**Temos a Variável localN que armazena a soma */
/**Usamos a Fórmula da Soma dos n primeiros números naturais: n * (n + 1) / 2 */
/**Usaremos o exemplo nº 4*/
/*4 +1 = 5 **/
/*4 * 5 = 20 **/
/*20 / 2 = 10 **/
/**Desse modo, sem for e sem iterar, bastando usar a fórmula, mas bem mais Performatico */
func exemploDificil(n int) int {

	localN := n * (n + 1) / 2
	fmt.Println("Soma dos números de 1 a", n, "é:", localN)
	return localN

}

func main() {
	fmt.Println("Diferentes formas de fazer a mesma coisa")
	exemploFacil(5)
	exemploDificil(5)
}
