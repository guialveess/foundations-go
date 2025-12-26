package main

import "fmt"

type Conta struct {
	saldo int
}

func NewConta() *Conta {
	return &Conta{saldo: 0}
}

func (c Conta) simular(valor int) int { // apenas uma cópia da struct é passada
	c.saldo += valor
	println(c.saldo)
	return c.saldo
}

func main() {
	conta := Conta{saldo: 100}
	conta.simular(200)
	fmt.Printf("O valor do seu saldo é: %v", conta.saldo)
}
