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
	var meuArray [100]int

	meuArray[0] = 1
	meuArray[1] = 5
	meuArray[2] = 10
	meuArray[3] = 15
	meuArray[4] = 20
	meuArray[5] = 25
	meuArray[6] = 30
	meuArray[7] = 35
	meuArray[8] = 40
	meuArray[9] = 45
	meuArray[10] = 50

	fmt.Println(len(meuArray))             // pegando o tamanho do array
	fmt.Println(meuArray[len(meuArray)-1]) // pegando o último elemento do array

	fmt.Println(meuArray[2])

	for i, v := range meuArray {
		fmt.Println("O valor do índice é:", i, "e o valor é:", v)
	} // iterando sobre o array
}
