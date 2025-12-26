package main

import "fmt"

func main() {
	var (
		a int
		b int
	)

	PROD := int(0)

	fmt.Scan(&a)
	fmt.Scan(&b)

	PROD = a * b

	fmt.Println("PROD =", PROD)

}
