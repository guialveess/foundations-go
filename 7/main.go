package main

import (
	"fmt"
) // importar pacotes

func main() {
	salarios := map[string]int{
		"João":  5000,
		"Maria": 6000}

	fmt.Println(salarios) // mapa inicial

	delete(salarios, "João")

	fmt.Println(salarios) // mapa após deletar João

	salarios["Guilherme"] = 7000

	fmt.Println(salarios) // mapa após adicionar Guilherme

	sal := make(map[string]int) // criando mapa vazio
	fmt.Println(sal)            // mapa com Ana
	sal1 := map[string]int{
		"Pedro": 4000,
		"Ana":   3000,
	}
	fmt.Println(sal1) // mapa com Pedro

	for nome, salario := range sal1 {
		fmt.Printf("O Nome é: %s - Salário: %d\n", nome, salario)
	}

	for _, salario := range sal1 { // blank identifier, para ignorar a chave nome
		fmt.Printf("Salário: %d\n", salario)
	}

}
