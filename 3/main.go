package main

type ID int

var (
	c int     = 18
	d string  = "Guilherme"
	e float64 = 1.75
	f ID      = 1
) // escopo global

func main() {
	println(f)
}

func x() {
}
