package base

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
)

var (
	ErrColecao       = errors.New("coleção desconhecida na base do painel")
	ErrID            = errors.New("id de documento inválido")
	ErrDados         = errors.New("o documento precisa ser um objeto JSON")
	ErrGrande        = errors.New("o documento passa de 1 MB; divida a planilha em partes menores")
	ErrNaoEncontrado = errors.New("documento não encontrado")
	ErrValorContrato = errors.New("o valor por unidade do contrato precisa ser maior que zero e no máximo R$ 100.000")
	ErrQtdContrato   = errors.New("as unidades contratadas precisam ser um número inteiro de 1 a 100.000")
	ErrUFDiesel      = errors.New("estado do diesel desconhecido: use a sigla (ex.: sp) ou br para a média Brasil")
	idValido         = regexp.MustCompile(`^[A-Za-z0-9._~-]{1,200}$`)
)

func validarColecao(c string) error {
	if !slices.Contains(Colecoes, c) {
		return ErrColecao
	}
	return nil
}

func validarDocumento(colecao, id string, dados []byte) error {
	if err := validarColecao(colecao); err != nil {
		return err
	}
	if !idValido.MatchString(id) {
		return ErrID
	}
	if len(dados) > TamanhoMaximo {
		return ErrGrande
	}
	d := bytes.TrimSpace(dados)
	if len(d) == 0 || d[0] != '{' || !json.Valid(d) {
		return ErrDados
	}
	return nil
}

func validarMudancaPremissas(m MudancaPremissas_t) error {
	if m.ValorEquip != nil && (*m.ValorEquip <= 0 || *m.ValorEquip > 100000) {
		return ErrValorContrato
	}
	if m.Qtd != nil && (*m.Qtd < 1 || *m.Qtd > 100000 || *m.Qtd != math.Trunc(*m.Qtd)) {
		return ErrQtdContrato
	}
	if uf := normalizarUF(m.UF); m.UF != nil && UFsDiesel[uf] == "" {
		return ErrUFDiesel
	}
	return nil
}

// ValidarPremissas confere a mudança sem gravar (o cadastro confere antes de criar o cliente)
func ValidarPremissas(m MudancaPremissas_t) error { return validarMudancaPremissas(m) }
