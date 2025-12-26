package math

func Sum[T int | float64](a T, b T) T {
	return a + b
}

var A int = 10

type Carro struct {
	Marca string
}

func (c Carro) Buzinar() string { // esse c é a instância do Carro
	return ("Carro Buzinando!")
}
