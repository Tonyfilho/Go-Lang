package main

import (
    "fmt"
    "sync"
)

type Trabalhador struct {
    Nome string
    Buffer []byte
}

var pool = sync.Pool{
    New: func() any {
        fmt.Println("→ Criando novo Trabalhador (pool vazio)")
        return &Trabalhador{Buffer: make([]byte, 1024)}
    },
}

func main() {
    // 1) Pool vazio: New é chamado
    t1 := pool.Get().(*Trabalhador)
    t1.Nome = "Ana"
    fmt.Println("Usando:", t1.Nome)

    // 2) Devolve ao pool
    t1.Nome = ""            // boa prática: limpar antes de devolver
    pool.Put(t1)

    // 3) Próximo Get REUTILIZA o mesmo objeto (sem alocar!)
    t2 := pool.Get().(*Trabalhador)
    t2.Nome = "Bia"
    fmt.Println("Usando:", t2.Nome)

    // 4) Se devolvermos e o GC rodar, o pool pode ser limpo.
    //    Nesse caso, o próximo Get chamaria New de novo.
    pool.Put(t2)
}