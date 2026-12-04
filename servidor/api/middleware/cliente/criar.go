package cliente

import (
	"context"

	"github.com/sirupsen/logrus"

	"analisefrota/api/middleware"
	modbase "analisefrota/modules/base"
	modcliente "analisefrota/modules/cliente"
	modcoleta "analisefrota/modules/coleta"
)

// Criar cadastra o cliente. Com token: confere o token na API Gobrax antes de criar (recusado = nada é criado),
// salva o token cifrado e já começa a busca dos dados. Com contrato ou estado do diesel: grava nas premissas do painel.
func (m Cliente_t) Criar(ctx context.Context) *middleware.Response_t {
	// tudo o que pode ser recusado é conferido antes de criar: recusa depois de criar deixava o cliente pela metade
	// (e o "tentar de novo" dava nome repetido)
	if err := modbase.ValidarPremissas(m.Premissas); err != nil {
		return middleware.RetErro(err)
	}
	svc := modcliente.NewCliente()
	out := Criado_t{Avisos: []string{}}
	if m.Token != "" {
		conf, err := svc.Conferir(ctx, m.Token)
		if err != nil {
			return middleware.RetErro(err)
		}
		out.Conferencia = &conf
	}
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
	out.Cliente_t = c
	if temPremissas(m.Premissas) {
		if _, err := modbase.NewBase().SalvarPremissas(ctx, c.Nome, m.Premissas, m.QuemNome, m.QuemPede); err != nil {
			logrus.Warnf("clientes: %s: contrato e diesel não gravados: %v", c.Nome, err)
			out.Avisos = append(out.Avisos, "o cliente foi cadastrado, mas o contrato e o diesel não foram gravados; preencha de novo no checklist")
		}
	}
	if c.TemToken {
		if err := modcoleta.NewColeta().Disparar(ctx, c.ID); err != nil {
			logrus.Warnf("clientes: %s: a primeira busca não começou: %v", c.Nome, err)
			out.Avisos = append(out.Avisos, "a primeira busca não começou agora; ela roda sozinha na próxima rodada automática")
		} else {
			out.BuscaIniciada = true
		}
	}
	logrus.Infof("clientes: %s cadastrou %s (token: %t, busca iniciada: %t)", m.QuemNome, c.Nome, c.TemToken, out.BuscaIniciada)
	return middleware.RetCriado(out)
}

func temPremissas(p modbase.MudancaPremissas_t) bool {
	return p.ValorEquip != nil || p.Qtd != nil || p.UF != nil
}
