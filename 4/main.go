package main

import (
	"fmt"
) // importar pacotes

const a = "Hello, World!"

type ID int // criando um novo tipo

var (
	b bool    = true
	c int     = 18
	d string  = "Guilherme"
	e float64 = 1.2
	f ID      = 1
) // escopo global

func main() {
	fmt.Printf("O tipo de E é %T", f) // verificar tipo e valor de algo
}
