// struct(estrutura) é um tipo de dado composto que agrupa variáveis relacionadas sob um único nome

package main

import "fmt"

type Endereco struct {
	Rua    string
	Cidade string
	Estado string
}

type Pessoa interface { // permite apenas passar métodos, não campos
	Desativar() // significa que qualquer struct que tiver o metodo desativar implementa a interface Pessoa
}

type Cliente struct {
	Nome  string
	Idade int
	Ativo bool
	Endereco
}

func (c Cliente) Desativar() { // toda vez que eu quiser acessar o método Desativar eu preciso de uma instância do Cliente
	c.Ativo = false
}

func desativacao(pessoa Pessoa) {
	pessoa.Desativar()
}

type Empresa struct {
	Nome string
}

func (e Empresa) Desativar() {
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
	wesley.Endereco.Cidade = "Recife"                                                                                            // composição
	fmt.Printf("Seu nome é %s, você tem %d anos e seu status de ativo é %t\n", guilherme.Nome, guilherme.Idade, guilherme.Ativo) // acessando os campos da struct
	wesley.Desativar()                                                                                                           // chamando o método Desativar
	desativacao(wesley)
	minhaEmpresa := Empresa{}
	desativacao(minhaEmpresa)
}
