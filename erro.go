package nucleo

// CodigoErro é um identificador estável para classificar falhas sem interpretar
// a mensagem destinada a diagnóstico.
type CodigoErro string

const (
	CodigoIdentificadorInvalido CodigoErro = "IDENTIFICADOR_INVALIDO"
	CodigoValorInvalido         CodigoErro = "VALOR_INVALIDO"
	CodigoMoedaInvalida         CodigoErro = "MOEDA_INVALIDA"
	CodigoEscalaInvalida        CodigoErro = "ESCALA_INVALIDA"
)

// Erro contém código estável e mensagem em português sem repetir a entrada.
type Erro struct {
	Codigo   CodigoErro
	Mensagem string
}

func (e *Erro) Error() string { return e.Mensagem }

func novoErro(codigo CodigoErro, mensagem string) *Erro {
	return &Erro{Codigo: codigo, Mensagem: mensagem}
}
