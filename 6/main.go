package main

import (
	"fmt"
) // importar pacotes

func main() {
	s := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	fmt.Printf("len=%d"+" cap=%d v=%v\n", len(s), cap(s), s)             // capacidade, tamanho e valor
	fmt.Printf("len=%d"+" cap=%d v=%v\n", len(s[:0]), cap(s[:0]), s[:0]) // slice vazio
	fmt.Printf("len=%d"+" cap=%d v=%v\n", len(s[:4]), cap(s[:4]), s[:4]) // a capacidade é do início até o índice 4
	fmt.Printf("len=%d"+" cap=%d v=%v\n", len(s[2:]), cap(s[2:]), s[2:]) // ignorei os dois primeiros elementos

	s = append(s, 110)
	fmt.Printf("len=%d"+" cap=%d v=%v\n", len(s), cap(s), s) // dobrando a capacidade com append
}
