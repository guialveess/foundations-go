package main

var (
	c int     = 18
	d string  = "Guilherme"
	e float64 = 1.75
) // escopo global

func main() {
	a := "X" // atribuindo pela primeira vez
	a = "Guilherme"
	println(a)
	falarNome()
}

func falarNome() {
	var a string
	println("Meu nome é "+d, ", tenho", c, "anos e", e, "de altura.", a)
}
