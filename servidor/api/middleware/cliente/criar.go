package cliente

import (
	"context"

	"analisefrota/api/middleware"
	modcliente "analisefrota/modules/cliente"
)

// Criar cadastra o cliente e, se veio token, já o salva cifrado
func (m Cliente_t) Criar(ctx context.Context) *middleware.Response_t {
	// token recusado depois de criar deixava o cliente cadastrado sem token (e o "tentar de novo" dava nome repetido)
	if m.Token != "" {
		if err := modcliente.ValidarToken(m.Token); err != nil {
			return middleware.RetErro(err)
		}
	}
	svc := modcliente.NewCliente()
	c, err := svc.Criar(ctx, m.Nome)
	if err != nil {
		return middleware.RetErro(err)
	}
	if m.Token != "" {
		if err := svc.SalvarToken(ctx, c.ID, m.Token); err != nil {
			return middleware.RetErro(err)
		}
		c.TemToken = true
	}
	return middleware.RetCriado(c)
}
