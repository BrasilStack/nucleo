package nucleo

import (
	"math/big"
	"strings"
)

const escalaMaxima uint8 = 18

// Decimal armazena um coeficiente inteiro e uma escala decimal explícita.
// Campos privados evitam mutação acidental de big.Int por consumidores.
type Decimal struct {
	coeficiente big.Int
	escala      uint8
}

// Dinheiro é um valor decimal exato com moeda textual e escala explícita.
// Não executa arredondamento, conversão cambial ou validação de tabela ISO.
type Dinheiro struct {
	valor Decimal
	moeda string
}

// NovoDinheiro cria um valor decimal sem expoente, com exatamente escala casas
// fracionárias, e código de moeda ASCII de três letras maiúsculas. A sintaxe do
// código não prova que ele esteja atribuído por uma tabela externa.
func NovoDinheiro(valor, moeda string, escala uint8) (Dinheiro, error) {
	if escala > escalaMaxima {
		return Dinheiro{}, novoErro(CodigoEscalaInvalida, "escala deve estar entre 0 e 18")
	}
	if !codigoMoedaSintatico(moeda) {
		return Dinheiro{}, novoErro(CodigoMoedaInvalida, "moeda deve conter três letras ASCII maiúsculas")
	}
	decimal, err := novoDecimal(valor, escala)
	if err != nil {
		return Dinheiro{}, err
	}
	return Dinheiro{valor: decimal, moeda: moeda}, nil
}

// Decimal retorna a representação decimal canônica sem expoente.
func (d Decimal) String() string {
	var absoluto big.Int
	absoluto.Abs(&d.coeficiente)
	digitos := absoluto.String()
	if d.escala > 0 {
		precisa := int(d.escala) + 1
		if len(digitos) < precisa {
			digitos = strings.Repeat("0", precisa-len(digitos)) + digitos
		}
		ponto := len(digitos) - int(d.escala)
		digitos = digitos[:ponto] + "." + digitos[ponto:]
	}
	if d.coeficiente.Sign() < 0 {
		return "-" + digitos
	}
	return digitos
}

func (d Decimal) Escala() uint8 { return d.escala }

func (d Dinheiro) Valor() Decimal { return d.valor }

func (d Dinheiro) Moeda() string { return d.moeda }

func novoDecimal(valor string, escala uint8) (Decimal, error) {
	if valor == "" {
		return Decimal{}, novoErro(CodigoValorInvalido, "valor decimal vazio")
	}
	negativo := valor[0] == '-'
	if negativo {
		valor = valor[1:]
	}
	if valor == "" || strings.Count(valor, ".") > 1 {
		return Decimal{}, novoErro(CodigoValorInvalido, "valor deve ser decimal sem expoente")
	}
	partes := strings.Split(valor, ".")
	inteiro := partes[0]
	frac := ""
	if inteiro == "" || !todosDigitos(inteiro) {
		return Decimal{}, novoErro(CodigoValorInvalido, "parte inteira deve conter dígitos ASCII")
	}
	if len(partes) == 2 {
		frac = partes[1]
		if fracVazioOuInvalido(frac) {
			return Decimal{}, novoErro(CodigoValorInvalido, "parte fracionária deve conter dígitos ASCII")
		}
	}
	if len(frac) != int(escala) {
		return Decimal{}, novoErro(CodigoValorInvalido, "quantidade de casas decimais deve ser igual à escala")
	}
	coeficiente, ok := new(big.Int).SetString(inteiro+frac, 10)
	if !ok {
		return Decimal{}, novoErro(CodigoValorInvalido, "valor decimal inválido")
	}
	if negativo {
		coeficiente.Neg(coeficiente)
	}
	var d Decimal
	d.coeficiente.Set(coeficiente)
	d.escala = escala
	return d, nil
}

func fracVazioOuInvalido(valor string) bool { return valor == "" || !todosDigitos(valor) }

func todosDigitos(valor string) bool {
	for i := 0; i < len(valor); i++ {
		if !asciiDigito(valor[i]) {
			return false
		}
	}
	return valor != ""
}

func codigoMoedaSintatico(valor string) bool {
	if len(valor) != 3 {
		return false
	}
	for i := 0; i < len(valor); i++ {
		if !asciiMaiuscula(valor[i]) {
			return false
		}
	}
	return true
}
