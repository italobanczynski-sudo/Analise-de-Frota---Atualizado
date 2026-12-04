package cliente

import (
	"errors"
	"regexp"
	"strings"

	"analisefrota/common/utils"
)

var (
	ErrNomeVazio     = errors.New("informe o nome do cliente")
	ErrNomeLongo     = errors.New("o nome do cliente passa de 120 caracteres")
	ErrTokenVazio    = errors.New("informe o token da API Gobrax")
	ErrTokenEstranho = errors.New("o token tem caracteres que não são de um token; copie de novo, inteiro")
	ErrNaoEncontrado = errors.New("cliente não encontrado")
	ErrSemToken      = errors.New("este cliente ainda não tem token da API salvo")
	ErrNomeRepetido  = errors.New("já existe um cliente com esse nome")
	// a API Gobrax respondeu que o token não vale (401 ou código 61)
	ErrTokenRecusado = errors.New("a API Gobrax não aceitou este token: confira se ele foi copiado inteiro e se é do cliente certo")
	tokenValido      = regexp.MustCompile(`^[A-Za-z0-9._\-+/=]+$`)
)

func validarNome(nome string) error {
	nome = strings.TrimSpace(nome)
	if nome == "" {
		return ErrNomeVazio
	}
	if len([]rune(nome)) > 120 {
		return ErrNomeLongo
	}
	return nil
}

func validarToken(token string) error {
	if token == "" {
		return ErrTokenVazio
	}
	if !tokenValido.MatchString(token) {
		return ErrTokenEstranho
	}
	return nil
}

// ValidarToken confere o token como o SalvarToken confere (depois de limpar espaços e "Bearer"), sem gravar nada.
// O cadastro usa antes de criar o cliente: token recusado não deixa um cliente sem token para trás.
func ValidarToken(token string) error {
	return validarToken(utils.LimparToken(token))
}
