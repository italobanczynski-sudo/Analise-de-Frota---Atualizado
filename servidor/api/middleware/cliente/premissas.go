package cliente

import (
	"context"

	"analisefrota/api/middleware"
	modbase "analisefrota/modules/base"
	modcliente "analisefrota/modules/cliente"
)

// SalvarPremissas grava o contrato e/ou o estado do diesel do cliente (o mesmo documento que o painel usa)
func (m Cliente_t) SalvarPremissas(ctx context.Context) *middleware.Response_t {
	c, err := modcliente.NewCliente().Buscar(ctx, m.ID)
	if err != nil {
		return middleware.RetErro(err)
	}
	p, err := modbase.NewBase().SalvarPremissas(ctx, c.Nome, m.Premissas, m.QuemNome, m.QuemPede)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(p)
}
