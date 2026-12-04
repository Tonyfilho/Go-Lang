package main

import (
	"fmt"
	"sync"
	"unsafe"

	"sync/atomic"
)

/**Criamos um Nó ou melhor uma fila, onde o Nó é um ponteiro*/
type Node struct {
	value int
	next  *Node
}
type LockFreeQueeu struct {
	head *Node
	tail *Node
}

func NewLockFreeQueeu() *LockFreeQueeu {
	node := &Node{}
	return &LockFreeQueeu{head: node, tail: node}
}

func (q *LockFreeQueeu) Enqueeu(value int) {
	/**Criando o NÓ com o valor recebido da função*/
	node := &Node{value: value}
	/**teremos  um for para percorrer toda fila, a calda e o proximo*/
	for {
		tail := q.tail
		next := tail.next

		/**Quando usamos uma Fila, temos um pacote chamado Atomic Compare*/
		/**Neste caso consiguiremos fazer o Queeu e o DeQueeu usando a atomics*/
		if atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&tail.next)),
			/**O Atomic comparará o Proximo com Nó com valor Atual que vem de VALUE*/
			unsafe.Pointer(next),
			unsafe.Pointer(node)) {

			/**Feito a comparação pegaremos o valor do penultimo*/
			atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&q.tail)),
				unsafe.Pointer(tail), unsafe.Pointer(node))

			return

		}

	}

}

/**Aqui no Dequeeu retornaremos um int e um boolean*/
func (q *LockFreeQueeu) Dequeeu() (int, bool) {
	for {
		head := q.head
		tail := q.tail
		next := head.next

		if head == tail {

			if next == nil {
				return 0, false

			}
			atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&q.tail)), unsafe.Pointer(tail), unsafe.Pointer(next))
		} else {
			value := next.value
			if atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&q.head)), unsafe.Pointer(head), unsafe.Pointer(next)) {
				return value, true
			}

		}

	}

}
func main() {
	fmt.Println("Criaremos uma Fila e usaremos Ponteiros")

	// Criando a fila
	queue := NewLockFreeQueeu()

	// Criando o WaitGroup
	var wg sync.WaitGroup

	// Adicionando 3 tarefas ao WaitGroup
	wg.Add(3)

	// Criando as goroutines
	go func() {
		defer wg.Done()
		queue.Enqueeu(1)
	}()

	go func() {
		defer wg.Done()
		queue.Enqueeu(2)
	}()

	go func() {
		defer wg.Done()
		queue.Enqueeu(3)
	}()

	// Esperar que todas as inserções terminem
	wg.Wait()

	fmt.Println("\nTodas as inserções foram concluídas!")

	// Retirar os elementos da fila
	for {

		value, ok := queue.Dequeeu()

		if !ok {
			fmt.Println("Fila vazia!")
			break
		}

		fmt.Printf("Dequeue Value: %d\n", value)
	}

	fmt.Println("Fim do programa")


}
