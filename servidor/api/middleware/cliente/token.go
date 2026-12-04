package cliente

import (
	"context"
	"errors"

	"github.com/sirupsen/logrus"

	"analisefrota/api/middleware"
	modcliente "analisefrota/modules/cliente"
	modcoleta "analisefrota/modules/coleta"
)

// SalvarToken troca o token da API do cliente (cifrado no banco; nunca devolvido). Confere na API antes de salvar:
// token recusado não substitui o que está salvo. Salvo, já começa uma busca (a anterior pode ter parado por causa do token).
func (m Cliente_t) SalvarToken(ctx context.Context) *middleware.Response_t {
	svc := modcliente.NewCliente()
	c, err := svc.Buscar(ctx, m.ID)
	if err != nil {
		return middleware.RetErro(err)
	}
	conf, err := svc.Conferir(ctx, m.Token)
	if err != nil {
		return middleware.RetErro(err)
	}
	if err := svc.SalvarToken(ctx, m.ID, m.Token); err != nil {
		return middleware.RetErro(err)
	}
	out := TokenSalvo_t{Salvo: true, Conferencia: conf}
	switch err := modcoleta.NewColeta().Disparar(ctx, m.ID); {
	case err == nil:
		out.BuscaIniciada = true
	case !errors.Is(err, modcoleta.ErrEmAndamento):
		logrus.Warnf("clientes: %s: busca depois da troca de token não começou: %v", c.Nome, err)
	}
	logrus.Infof("clientes: %s trocou o token de %s", m.QuemNome, c.Nome)
	return middleware.RetOkData(out)
}
