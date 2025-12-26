package main

import (
	"fmt"
)

func main() {
	func() {
		fmt.Println("Executando uma função anônima")
	}()

	total := func() int {
		return sum(1, 2, 3, 4, 5) * 2
	}()

	fmt.Println(total)
	fmt.Println(sum(1, 2, 3, 4, 5))
}

func sum(numeros ...int) int { // parâmetro variádico
	total := 0
	for _, numero := range numeros {
		total += numero
	}
	return total
}
