// Package cliente cuida dos clientes acompanhados e do token da API de cada um.
// O token é cifrado antes de ir para o banco e só é decifrado para chamar a API.
package cliente

import (
	"context"
	"errors"
	"strings"
	"time"

	"analisefrota/adapters/gobraxapi"
	"analisefrota/common/cripto"
	"analisefrota/common/utils"
	"analisefrota/environment"
	"analisefrota/modules/cliente/cliente_repo"
)

type Service_I interface {
	Listar(ctx context.Context) ([]Cliente_t, error)
	Buscar(ctx context.Context, id int64) (Cliente_t, error)
	BuscarPorNome(ctx context.Context, nome string) (Cliente_t, error)
	Criar(ctx context.Context, nome string) (Cliente_t, error)
	SalvarToken(ctx context.Context, id int64, token string) error
	// Token devolve o token decifrado, só para chamar a API Gobrax; nunca vai para uma resposta
	Token(ctx context.Context, id int64) (string, error)
	// Excluir apaga o cliente com todos os dados dele; não tem volta
	Excluir(ctx context.Context, id int64) error
	// Conferir pergunta à API Gobrax se o token vale (uma chamada, sem gravar nada); recusa explícita = ErrTokenRecusado
	Conferir(ctx context.Context, token string) (Conferencia_t, error)
}

type cliente_t struct {
	repo  cliente_repo.Repository_I
	chave []byte
	api   gobraxapi.Estatisticas_I
	agora func() time.Time
}

func NewCliente() Service_I {
	return &cliente_t{repo: cliente_repo.NewRepository(), chave: environment.Cfg.Seguranca.ChaveTokensBytes(), api: gobraxapi.NewClient(), agora: time.Now}
}

// NewClienteCom recebe o repositório e a chave (usado nos testes; sem API, Conferir fica inconclusivo)
func NewClienteCom(repo cliente_repo.Repository_I, chave []byte) Service_I {
	return &cliente_t{repo: repo, chave: chave, agora: time.Now}
}

// NewClienteComAPI também recebe a API Gobrax e o relógio (usado nos testes da conferência do token)
func NewClienteComAPI(repo cliente_repo.Repository_I, chave []byte, api gobraxapi.Estatisticas_I, agora func() time.Time) Service_I {
	return &cliente_t{repo: repo, chave: chave, api: api, agora: agora}
}

func (c *cliente_t) Listar(ctx context.Context) ([]Cliente_t, error) {
	rows, err := c.repo.Listar(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Cliente_t, len(rows))
	for i, r := range rows {
		out[i] = deRow(r)
	}
	return out, nil
}

func (c *cliente_t) Buscar(ctx context.Context, id int64) (Cliente_t, error) {
	r, err := c.repo.BuscarPorID(ctx, id)
	return deRow(r), traduzir(err)
}

func (c *cliente_t) BuscarPorNome(ctx context.Context, nome string) (Cliente_t, error) {
	r, err := c.repo.BuscarPorNome(ctx, strings.TrimSpace(nome))
	return deRow(r), traduzir(err)
}

func (c *cliente_t) Criar(ctx context.Context, nome string) (Cliente_t, error) {
	nome = strings.TrimSpace(nome)
	if err := validarNome(nome); err != nil {
		return Cliente_t{}, err
	}
	id, err := c.repo.Criar(ctx, nome)
	if err != nil {
		return Cliente_t{}, traduzir(err)
	}
	return c.Buscar(ctx, id)
}

func (c *cliente_t) SalvarToken(ctx context.Context, id int64, token string) error {
	token = utils.LimparToken(token)
	if err := validarToken(token); err != nil {
		return err
	}
	cifrado, err := cripto.Cifrar(c.chave, token)
	if err != nil {
		return err
	}
	return traduzir(c.repo.SalvarTokenCifrado(ctx, id, cifrado))
}

func (c *cliente_t) Token(ctx context.Context, id int64) (string, error) {
	cifrado, err := c.repo.TokenCifrado(ctx, id)
	if err != nil {
		return "", traduzir(err)
	}
	if len(cifrado) == 0 {
		return "", ErrSemToken
	}
	return cripto.Decifrar(c.chave, cifrado)
}

func (c *cliente_t) Excluir(ctx context.Context, id int64) error {
	return traduzir(c.repo.Excluir(ctx, id))
}

func deRow(r cliente_repo.ClienteRow_t) Cliente_t {
	return Cliente_t{ID: r.ID, Nome: r.Nome, TemToken: r.TemToken, CriadoEm: r.CriadoEm}
}

func traduzir(err error) error {
	switch {
	case errors.Is(err, cliente_repo.ErrNaoEncontrado):
		return ErrNaoEncontrado
	case errors.Is(err, cliente_repo.ErrRepetido):
		return ErrNomeRepetido
	}
	return err
}
