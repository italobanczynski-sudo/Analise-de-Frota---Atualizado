package mensagem

import (
	"context"

	"analisefrota/api/middleware"
	modcliente "analisefrota/modules/cliente"
	modmensagem "analisefrota/modules/mensagem"
)

// Retrospectiva devolve os números do mês (Mes: AAAA-MM; vazio = o mês passado) para a retrospectiva animada
func (m Mensagem_t) Retrospectiva(ctx context.Context) *middleware.Response_t {
	c, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID)
	if err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Retrospectiva(ctx, m.ClienteID, c.Nome, m.Mes)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}
