package cliente

import (
	"context"
	"errors"

	"analisefrota/adapters/gobraxapi"
	"analisefrota/common/utils"
)

// Conferir pergunta à API Gobrax se o token vale, com uma chamada só: as estatísticas de ontem de todos os veículos
// do token (a performance, que tem limite apertado, não é usada). Não grava nada e o token nunca vai para o log.
//
// Só a recusa explícita da API (token inválido) vira erro (ErrTokenRecusado). Quando a API não responde ou pede
// pausa, a conferência fica inconclusiva (Conferido = false, com o motivo em Aviso): quem chama decide seguir.
func (c *cliente_t) Conferir(ctx context.Context, token string) (Conferencia_t, error) {
	token = utils.LimparToken(token)
	if err := validarToken(token); err != nil {
		return Conferencia_t{}, err
	}
	if c.api == nil {
		return Conferencia_t{Aviso: "a conferência do token na API não está disponível neste servidor"}, nil
	}
	ontem := utils.SomarDias(utils.DiaBR(c.agora()), -1)
	ini, fim, err := utils.JanelaDiaBR(ontem)
	if err != nil {
		return Conferencia_t{}, err
	}
	recs, err := c.api.Estatisticas(ctx, token, ini, fim)
	return avaliarConferencia(ontem, recs, err)
}

// avaliarConferencia traduz a resposta da API na conferência do token
func avaliarConferencia(dia string, recs []gobraxapi.EstatisticaRec_t, err error) (Conferencia_t, error) {
	conf := Conferencia_t{Dia: dia}
	switch {
	case err == nil:
		conf.Conferido, conf.Valido = true, true
		conf.Veiculos, conf.Rodaram = contarVeiculos(recs)
		if conf.Veiculos == 0 {
			conf.Aviso = "a API aceitou o token, mas não trouxe nenhum veículo em " + utils.DiaBRCurto(dia)
		}
	case errors.Is(err, gobraxapi.ErrSemDados):
		conf.Conferido, conf.Valido = true, true
		conf.Aviso = "a API aceitou o token, mas não tem dado de " + utils.DiaBRCurto(dia) + " (a frota pode não ter rodado)"
	case errors.Is(err, gobraxapi.ErrSemAcesso):
		// o token entrou; só não enxerga as estatísticas
		conf.Conferido, conf.Valido = true, true
		conf.Aviso = "a API aceitou o token, mas ele não tem acesso às estatísticas dos veículos; a busca pode vir incompleta"
	case errors.Is(err, gobraxapi.ErrTokenInvalido):
		return Conferencia_t{}, ErrTokenRecusado
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		conf.Aviso = "a API Gobrax demorou a responder; não deu para conferir o token agora"
	default:
		conf.Aviso = "não deu para conferir o token agora: " + err.Error()
	}
	return conf, nil
}

// contarVeiculos devolve quantos veículos vieram e quantos rodaram (km acima de zero)
func contarVeiculos(recs []gobraxapi.EstatisticaRec_t) (total, rodaram int) {
	vistos := map[string]bool{}
	for _, r := range recs {
		placa := utils.ChavePlaca(r.VehicleIdentification)
		if placa == "" || vistos[placa] {
			continue
		}
		vistos[placa] = true
		total++
		if r.TotalMileage.Valor != nil && *r.TotalMileage.Valor > 0 {
			rodaram++
		}
	}
	return total, rodaram
}
