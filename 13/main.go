// ponteiros são referencias de endereços de memória

package main

func main() {

	// Memoria -> Endereço -> Valor
	//    1000    -> 0xc0000140b0 -> 10

	a := 10
	var ponteiro *int = &a // & -> endereço de memória
	*ponteiro = 20

	b := &a
	println(b)
	println(*b)

}
