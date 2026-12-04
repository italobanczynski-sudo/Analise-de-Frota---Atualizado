package cliente

import (
	"context"

	"analisefrota/api/middleware"
	modcliente "analisefrota/modules/cliente"
)

// ConferirToken pergunta à API Gobrax se o token vale, sem gravar nada (tela de cadastro, botão Conferir token)
func (m Cliente_t) ConferirToken(ctx context.Context) *middleware.Response_t {
	conf, err := modcliente.NewCliente().Conferir(ctx, m.Token)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(conf)
}
