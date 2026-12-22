package nucleo

import (
	"errors"
	"testing"
)

func TestCPFPermaneceTextoEPreservaZeroInicial(t *testing.T) {
	cpf, err := NovoCPF("00000000000")
	if err != nil {
		t.Fatal(err)
	}
	if got := cpf.String(); got != "00000000000" {
		t.Fatalf("CPF perdeu zeros: %q", got)
	}
	if got := cpf.Formatado(); got != "000.000.000-00" {
		t.Fatalf("máscara inesperada: %q", got)
	}
}

func TestCPFValidaSomenteForma(t *testing.T) {
	for _, valor := range []string{"", "123", "1234567890A", "１２３４５６７８９０１"} {
		if _, err := NovoCPF(valor); err == nil {
			t.Errorf("esperava erro de forma para %q", valor)
		}
	}
	// O construtor não confere DV nem existência cadastral.
	if _, err := NovoCPF("00000000000"); err != nil {
		t.Fatalf("forma sintática de 11 dígitos foi rejeitada: %v", err)
	}
}

func TestCNPJFormaNumericaESinteticaAlfanumerica(t *testing.T) {
	casos := []struct {
		valor, formatado string
	}{
		{"00000000000000", "00.000.000/0000-00"},
		{"12ABC34501DE35", "12.ABC.345/01DE-35"},
	}
	for _, caso := range casos {
		cnpj, err := NovoCNPJ(caso.valor)
		if err != nil {
			t.Fatalf("NovoCNPJ(%q): %v", caso.valor, err)
		}
		if cnpj.String() != caso.valor {
			t.Errorf("representação foi alterada: %q", cnpj.String())
		}
		if cnpj.Formatado() != caso.formatado {
			t.Errorf("máscara: got %q want %q", cnpj.Formatado(), caso.formatado)
		}
	}
}

func TestCNPJFormaRejeitaComprimentoCaracteresEDVNaoNumerico(t *testing.T) {
	for _, valor := range []string{"", "123", "12abc34501DE35", "12-BC34501DE35", "12ABC34501DEA5"} {
		if _, err := NovoCNPJ(valor); err == nil {
			t.Errorf("esperava erro de forma para %q", valor)
		}
	}
}

func TestErrosTipadosComCodigoEstavel(t *testing.T) {
	_, err := NovoCNPJ("x")
	var erro *Erro
	if !errors.As(err, &erro) {
		t.Fatalf("esperava Erro tipado, recebeu %T", err)
	}
	if erro.Codigo != CodigoIdentificadorInvalido {
		t.Fatalf("código inesperado: %s", erro.Codigo)
	}
}

func TestDinheiroDecimalExatoComEscala(t *testing.T) {
	casos := []struct {
		entrada, esperado string
		escala            uint8
	}{
		{"1234.56", "1234.56", 2},
		{"0.01", "0.01", 2},
		{"-12.3", "-12.3", 1},
		{"90071992547409931234567890", "90071992547409931234567890", 0},
	}
	for _, caso := range casos {
		dinheiro, err := NovoDinheiro(caso.entrada, "BRL", caso.escala)
		if err != nil {
			t.Fatalf("NovoDinheiro(%q): %v", caso.entrada, err)
		}
		if got := dinheiro.Valor().String(); got != caso.esperado {
			t.Errorf("valor: got %q want %q", got, caso.esperado)
		}
		if dinheiro.Valor().Escala() != caso.escala {
			t.Errorf("escala: got %d want %d", dinheiro.Valor().Escala(), caso.escala)
		}
	}
}

func TestDinheiroRejeitaEscalaFormatoEMoedaInvalidos(t *testing.T) {
	casos := []struct {
		valor, moeda string
		escala       uint8
	}{
		{"1.2", "BRL", 0},
		{"1.234", "BRL", 2},
		{"1e3", "BRL", 0},
		{"1,20", "BRL", 2},
		{"1.00", "brl", 2},
		{"1.00", "BR", 2},
		{"1.00", "BRL", 19},
	}
	for _, caso := range casos {
		if _, err := NovoDinheiro(caso.valor, caso.moeda, caso.escala); err == nil {
			t.Errorf("esperava erro para valor=%q moeda=%q escala=%d", caso.valor, caso.moeda, caso.escala)
		}
	}
}
