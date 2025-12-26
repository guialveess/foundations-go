package main

type MyNumber int

type Number interface { // definição de uma constraint(me ajuda a limitar os tipos genericos)
	~int | ~float64 // o ~ ele vai considerar que eu posso usar outro int que não seja exatamente o int
}

func Soma[T Number](m map[string]T) T { // usando generics ou seja tipos genericos
	var soma T
	for _, v := range m {
		soma += v
	}
	return soma
}

func Compara[T comparable](a T, b T) bool {
	if a == b {
		return true
	}
	return false
}

func main() {
	m := map[string]int{"Guilherme": 1000, "Gustavo": 1000}
	m2 := map[string]float64{"Guilherme": 1000.5, "Gustavo": 1000.5}
	m3 := map[string]MyNumber{"Guilherme": 1000, "Gustavo": 1000}
	println(Soma(m))
	println(Soma(m2))
	println(Soma(m3))
	println(Compara(10, 10.0))
}
