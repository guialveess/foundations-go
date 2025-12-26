package main

import "fmt"

func main() {
	// for i := 0; i < 10; i++ {
	// 	fmt.Println(i)
	// }

	// numeros := []string{"um", "dois", "três"}
	// for k, v := range numeros {
	// 	fmt.Println(k, v)
	// }

	i := 0
	for i < 100 {
		fmt.Println(i)
		i++

		if i == 50 {
			fmt.Println("Chegou no 50")
		}
	}
}
