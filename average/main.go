package main

import (
	"fmt"
)

func main() {

	var (
		a float64
		b float64
		c float64
	)

	const (
		pesoA = 2.0
		pesoB = 3.0
		pesoC = 5.0
	)

	fmt.Scan(&a)
	fmt.Scan(&b)
	fmt.Scan(&c)

	MEDIA := float64(0)
	MEDIA = (a*pesoA + b*pesoB + c*pesoC) / (pesoA + pesoB + pesoC)
	fmt.Printf("MEDIA = %.1f\n", MEDIA)

}
