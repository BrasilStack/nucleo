package nucleo

import "fmt"

// CPF preserva a representação textual do identificador e zeros à esquerda.
// A construção verifica somente a forma (11 dígitos), não o dígito verificador
// nem a existência cadastral.
type CPF string

// CNPJ preserva a representação textual do identificador e zeros à esquerda.
// A construção verifica somente a forma estrutural, não o dígito verificador
// nem a existência cadastral.
type CNPJ string

// NovoCPF valida apenas a forma numérica canônica de 11 posições.
func NovoCPF(valor string) (CPF, error) {
	if !somenteDigitos(valor, 11) {
		return "", novoErro(CodigoIdentificadorInvalido, "CPF deve conter exatamente 11 dígitos ASCII")
	}
	return CPF(valor), nil
}

// NovoCNPJ valida somente a forma canônica de 14 posições: doze letras ASCII
// maiúsculas ou dígitos, seguidos por dois dígitos. Não calcula DV, não consulta
// cadastro e não decide se cada letra é emitível pela Receita Federal.
func NovoCNPJ(valor string) (CNPJ, error) {
	if len(valor) != 14 {
		return "", novoErro(CodigoIdentificadorInvalido, "CNPJ deve conter exatamente 14 posições")
	}
	for i := 0; i < 12; i++ {
		if !asciiDigito(valor[i]) && !asciiMaiuscula(valor[i]) {
			return "", novoErro(CodigoIdentificadorInvalido, "as doze primeiras posições do CNPJ devem ser letras ASCII maiúsculas ou dígitos")
		}
	}
	if !asciiDigito(valor[12]) || !asciiDigito(valor[13]) {
		return "", novoErro(CodigoIdentificadorInvalido, "as duas últimas posições do CNPJ devem ser dígitos ASCII")
	}
	return CNPJ(valor), nil
}

func (cpf CPF) String() string { return string(cpf) }

// Formatado devolve a máscara visual conhecida para uma forma de CPF válida.
// Para o valor zero ou inválido, devolve a representação armazenada sem pânico.
func (cpf CPF) Formatado() string {
	if len(cpf) != 11 {
		return string(cpf)
	}
	return fmt.Sprintf("%s.%s.%s-%s", cpf[:3], cpf[3:6], cpf[6:9], cpf[9:])
}

func (cnpj CNPJ) String() string { return string(cnpj) }

// Formatado devolve a máscara visual quando o valor tem 14 posições.
func (cnpj CNPJ) Formatado() string {
	if len(cnpj) != 14 {
		return string(cnpj)
	}
	return fmt.Sprintf("%s.%s.%s/%s-%s", cnpj[:2], cnpj[2:5], cnpj[5:8], cnpj[8:12], cnpj[12:])
}

func somenteDigitos(valor string, tamanho int) bool {
	if len(valor) != tamanho {
		return false
	}
	for i := 0; i < len(valor); i++ {
		if !asciiDigito(valor[i]) {
			return false
		}
	}
	return true
}

func asciiDigito(b byte) bool { return b >= '0' && b <= '9' }

func asciiMaiuscula(b byte) bool { return b >= 'A' && b <= 'Z' }
