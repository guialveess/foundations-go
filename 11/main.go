// struct(estrutura) é um tipo de dado composto que agrupa variáveis relacionadas sob um único nome

package main

import "fmt"

type Cliente struct {
	Nome  string
	Idade int
	Ativo bool
}

func verificarStatus(c Cliente) {
	if !c.Ativo {
		fmt.Printf("%s está inativo\n", c.Nome)
	} else {
		fmt.Printf("%s está ativo\n", c.Nome)
	}
}

func main() {
	guilherme := Cliente{
		Nome:  "Guilherme",
		Idade: 25,
		Ativo: false,
	}
	wesley := Cliente{
		Nome:  "Wesley",
		Idade: 30,
		Ativo: true,
	}
	verificarStatus(guilherme)
	verificarStatus(wesley)
	fmt.Printf("Seu nome é %s, você tem %d anos e seu status de ativo é %t\n", guilherme.Nome, guilherme.Idade, guilherme.Ativo)
	fmt.Printf("Seu nome é %s, você tem %d anos e seu status de ativo é %t\n", wesley.Nome, wesley.Idade, wesley.Ativo)
}
