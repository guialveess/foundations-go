package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/guialveess/gomath/math"
)

func main() {
	s := math.Sum(3, 5)
	carro := math.Carro{
		Marca: "Toyota",
	}
	fmt.Printf("Seu carro é um %s \n", carro.Marca)
	fmt.Println("O resultado é:", s)
	fmt.Println(carro.Buzinar())
	id := uuid.New()
	fmt.Println(id)
}
