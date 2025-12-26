package main

import (
	"fmt"
)

func main() {

	var (
		a int
		b int
	)

	SOMA := int(0)

	fmt.Scan(&a)
	fmt.Scan(&b)

	SOMA = a + b

	fmt.Println("SOMA =", SOMA)
}
