// Package coleta busca na API Gobrax os dados de um cliente e entrega cada parte ao módulo dono:
// dia a dia (diario), odômetro (odometro) e premiação (premiacao). Guarda a situação da última busca.
package coleta

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/sirupsen/logrus"

	"analisefrota/adapters/gobraxapi"
	"analisefrota/common/utils"
	"analisefrota/environment"
	"analisefrota/modules/cliente"
	"analisefrota/modules/coleta/coleta_repo"
	"analisefrota/modules/diario"
	"analisefrota/modules/odometro"
	"analisefrota/modules/premiacao"
)

type Service_I interface {
	// Executar busca um cliente: da última busca até hoje (na primeira vez, os últimos N dias)
	Executar(ctx context.Context, clienteID int64) (Resultado_t, error)
	// ExecutarTodos busca, um de cada vez, todos os clientes que têm token
	// AtualizarHoje refaz só o dia de hoje de cada cliente (os números do painel andam ao longo do dia)
	AtualizarHoje(ctx context.Context) map[string]error
	ExecutarTodos(ctx context.Context) map[string]error
	Situacao(ctx context.Context, clienteID int64) (Situacao_t, error)
	// MarcarInterrompidas: ao subir, nenhuma busca está rodando de verdade; as que ficaram "rodando" foram interrompidas
	MarcarInterrompidas(ctx context.Context) (int64, error)
	// Disparar começa a busca do cliente em segundo plano e volta na hora (botão Buscar agora, cadastro, troca de token)
	Disparar(ctx context.Context, clienteID int64) error
}

// Deps_t são as dependências da coleta; os testes trocam cada uma por um mock
type Deps_t struct {
	Repo      coleta_repo.Repository_I
	API       gobraxapi.Client_I
	Clientes  cliente.Service_I
	Diario    diario.Service_I
	Odometro  odometro.Service_I
	Premiacao premiacao.Service_I
	Agora     func() time.Time
	Dias      int
	// Historico: até quantos dias para trás a busca completa o passado que falta no banco (0 = não completa);
	// PorBusca: quantos desses dias antigos entram em cada busca (a performance da API tem limite de uso apertado)
	Historico int
	PorBusca  int
	// Agendar roda f depois de d (nova tentativa quando a API libera); nil = não agenda (testes)
	Agendar func(d time.Duration, f func())
}

type coleta_t struct{ d Deps_t }

func NewColeta() Service_I {
	return &coleta_t{d: Deps_t{
		Repo: coleta_repo.NewRepository(), API: gobraxapi.NewClient(), Clientes: cliente.NewCliente(),
		Diario: diario.NewDiario(), Odometro: odometro.NewOdometro(), Premiacao: premiacao.NewPremiacao(),
		Agora: time.Now, Dias: environment.Cfg.Coleta.Dias,
		Historico: environment.Cfg.Coleta.HistoricoDias, PorBusca: environment.Cfg.Coleta.HistoricoPorBusca,
		Agendar: func(d time.Duration, f func()) { time.AfterFunc(d, f) },
	}}
}

// NewColetaCom recebe as dependências (usado nos testes)
func NewColetaCom(d Deps_t) Service_I { return &coleta_t{d: d} }

func (c *coleta_t) Executar(ctx context.Context, clienteID int64) (Resultado_t, error) {
	if err := validarDias(c.d.Dias); err != nil {
		return Resultado_t{}, err
	}
	if !trancar(clienteID) {
		return Resultado_t{}, ErrEmAndamento
	}
	defer liberar(clienteID)

	agora := c.d.Agora()
	sit, err := c.d.Repo.Buscar(ctx, clienteID)
	if err != nil {
		return Resultado_t{}, err
	}
	hoje := utils.DiaBR(agora)
	ini := utils.SomarDias(hoje, -(c.d.Dias - 1))
	if sit.UltimoDia.Valid && sit.UltimoDia.String > ini {
		ini = utils.SomarDias(sit.UltimoDia.String, -1) // refaz o último dia buscado, que pode ter vindo parcial
	}
	if err := c.d.Repo.MarcarInicio(ctx, clienteID, agora); err != nil {
		return Resultado_t{}, err
	}

	// o fim é gravado mesmo com o prazo da busca vencido (ctx cancelado): senão a situação ficaria "rodando"
	// até o servidor reiniciar, e a atualização de hoje pularia o cliente
	ctxFim, cancelFim := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancelFim()

	// ontem completo (estatísticas, performance e motoristas) já conta como pronto, sem esperar o resto da busca
	// (dias antigos, hoje, histórico, odômetro e premiação), que com o limite da API leva horas: as mensagens do dia
	// e o robô do WhatsApp dependem só de ontem. Só avança se os dias até anteontem já estavam completos.
	ontem := utils.SomarDias(hoje, -1)
	jaTinha := sit.UltimoDia.Valid && sit.UltimoDia.String >= utils.SomarDias(ontem, -1)
	aoCompletar := func(dia string) {
		if dia != ontem || !jaTinha || sit.UltimoDia.String >= ontem {
			return
		}
		if err := c.d.Repo.AvancarUltimoDia(ctx, clienteID, ontem); err != nil {
			logrus.Warnf("coleta: cliente %d: não gravei que %s ficou completo: %v", clienteID, ontem, err)
			return
		}
		logrus.Infof("coleta: cliente %d: %s completo (o resto da busca continua)", clienteID, ontem)
	}

	var res Resultado_t
	var ultimoDia string
	historico, err := c.diasDoHistorico(ctx, clienteID, ini, hoje, agora)
	if err == nil {
		res, ultimoDia, err = c.buscar(ctx, clienteID, ini, hoje, agora, true, historico, aoCompletar)
	}
	fim := c.d.Agora()
	if err != nil {
		if errFim := c.d.Repo.MarcarFim(ctxFim, clienteID, SituacaoErro, err.Error(), res.Avisos, nil, fim); errFim != nil {
			logrus.Warnf("coleta: cliente %d: não gravei o fim da busca: %v", clienteID, errFim)
		}
		return res, err
	}
	if res.AguardarAte != nil {
		c.agendarNovaTentativa(clienteID, *res.AguardarAte)
		msg := "A API Gobrax pediu uma pausa até " + utils.HoraBR(*res.AguardarAte) + " (Brasília); a busca tenta de novo sozinha nessa hora. " + resumo(res)
		return res, c.d.Repo.MarcarFim(ctxFim, clienteID, SituacaoAguardando, msg, res.Avisos, &ultimoDia, fim)
	}
	return res, c.d.Repo.MarcarFim(ctxFim, clienteID, SituacaoOk, resumo(res), res.Avisos, &ultimoDia, fim)
}

// EmAndamento diz se há uma busca deste cliente rodando agora neste servidor
func EmAndamento(clienteID int64) bool {
	_, ok := emAndamento.Load(clienteID)
	return ok
}

// agendarNovaTentativa refaz a busca do cliente logo depois do prazo que a API deu (uma por vez: a trava do cliente segura repetidas)
func (c *coleta_t) agendarNovaTentativa(clienteID int64, ate time.Time) {
	if c.d.Agendar == nil {
		return
	}
	espera := ate.Sub(c.d.Agora()) + 15*time.Second
	if espera < 15*time.Second {
		espera = 15 * time.Second
	}
	c.d.Agendar(espera, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Minute)
		defer cancel()
		if _, err := c.Executar(ctx, clienteID); err != nil && !errors.Is(err, ErrEmAndamento) {
			logrus.Warnf("coleta: nova tentativa do cliente %d: %v", clienteID, err)
		}
	})
	logrus.Infof("coleta: cliente %d: a API pediu pausa; nova tentativa em %s", clienteID, espera.Round(time.Second))
}

// diasDoHistorico escolhe alguns dias antigos (antes de ini, até Historico dias atrás) que ainda não têm a performance gravada.
// A primeira busca de um cliente só traz Dias dias; assim o passado vai sendo completado aos poucos, a cada busca.
// Começa pelos mais recentes e gira a escolha a cada hora, para um dia sem rodagem (que nunca fica "completo") não travar a fila.
func (c *coleta_t) diasDoHistorico(ctx context.Context, clienteID int64, ini, hoje string, agora time.Time) ([]string, error) {
	if c.d.Historico <= c.d.Dias || c.d.PorBusca <= 0 {
		return nil, nil
	}
	hIni, hFim := utils.SomarDias(hoje, -(c.d.Historico-1)), utils.SomarDias(ini, -1)
	if hFim < hIni {
		return nil, nil
	}
	completos, err := c.d.Diario.DiasComIndicadores(ctx, clienteID, hIni, hFim)
	if err != nil {
		return nil, err
	}
	faltam := []string{}
	todos := utils.DiasEntre(hIni, hFim)
	for j := len(todos) - 1; j >= 0; j-- {
		if !completos[todos[j]] {
			faltam = append(faltam, todos[j])
		}
	}
	if len(faltam) <= c.d.PorBusca {
		return faltam, nil
	}
	ini0 := (int(agora.Unix()/3600) * c.d.PorBusca) % len(faltam)
	escolha := make([]string, 0, c.d.PorBusca)
	for k := 0; k < c.d.PorBusca; k++ {
		escolha = append(escolha, faltam[(ini0+k)%len(faltam)])
	}
	return escolha, nil
}

// buscar devolve o resultado e até que dia a busca ficou completa
// extras = também odômetro e premiação (a atualização rápida de hoje não busca)
// historico = dias antigos para completar o passado: vão por último e, se faltarem, não mexem no "último dia completo"
// aoCompletar (pode ser nil) é chamado com cada dia que ficou completo: gravado, com os motoristas quando a performance veio
func (c *coleta_t) buscar(ctx context.Context, clienteID int64, ini, hoje string, agora time.Time, extras bool, historico []string, aoCompletar func(dia string)) (Resultado_t, string, error) {
	res := Resultado_t{Performance: true, Avisos: []string{}}
	token, err := c.d.Clientes.Token(ctx, clienteID)
	if err != nil {
		return res, "", err
	}

	fe, fp := &falhas_t{nome: "estatísticas (km e litros)"}, &falhas_t{nome: "performance"}
	// A performance tem limite de uso apertado (a API chega a pedir 30 min de espera depois de 2 chamadas). Para gastar pouco:
	// ontem primeiro (é o dia das mensagens), depois os mais antigos do mais novo para o mais velho, e hoje (parcial) por último;
	// dia de antes de ontem que já tem a performance gravada não é buscado de novo (o dado não muda mais).
	ontem := utils.SomarDias(hoje, -1)
	completos := map[string]bool{}
	if ini <= utils.SomarDias(hoje, -2) {
		if completos, err = c.d.Diario.DiasComIndicadores(ctx, clienteID, ini, utils.SomarDias(hoje, -2)); err != nil {
			return res, "", err
		}
	}
	dias := []string{}
	if ontem >= ini {
		dias = append(dias, ontem)
	}
	antigos := utils.DiasEntre(ini, utils.SomarDias(hoje, -2))
	for j := len(antigos) - 1; j >= 0; j-- {
		if !completos[antigos[j]] {
			dias = append(dias, antigos[j])
		}
	}
	dias = append(dias, hoje)
	dias = append(dias, historico...)
	for i, dia := range dias {
		jIni, jFim, _ := utils.JanelaDiaBR(dia)
		var estat []gobraxapi.EstatisticaRec_t
		estatFalhou, estatPediu := false, !fe.desligado
		if estatPediu {
			estat, err = c.d.API.Estatisticas(ctx, token, jIni, jFim)
			switch {
			case err == nil || errors.Is(err, gobraxapi.ErrSemDados):
				fe.acertou()
			case errors.Is(err, gobraxapi.ErrTokenInvalido):
				return res, "", err
			default:
				fe.errou(dia, err)
				estatFalhou = true
			}
		}
		// sem as estatísticas o dia não é gravado (veja abaixo): não gasta a performance, que tem limite apertado
		estatFaltou := estatFalhou || (!estatPediu && !fe.semAcesso)
		var perf []gobraxapi.PerformanceRec_t
		perfFalhou, perfPediu := false, !fp.desligado && !estatFaltou
		if perfPediu {
			perf, err = c.d.API.Performance(ctx, token, jIni, jFim)
			switch {
			case err == nil || errors.Is(err, gobraxapi.ErrSemDados):
				fp.acertou()
			case errors.Is(err, gobraxapi.ErrTokenInvalido):
				return res, "", err
			default:
				fp.errou(dia, err)
				perf, perfFalhou = nil, true
			}
		}
		// limite de uso: para aqui; o que já veio fica salvo e este dia em diante volta na próxima busca
		if fe.limite || fp.limite {
			fp.perdidos = append(fp.perdidos, dias[i:]...) // este dia e os mais antigos que ficaram sem buscar
			marcarPausa(&res, fe, fp)
			break
		}
		if fe.desligado && fp.desligado && !fp.semAcesso {
			res.Avisos = append(res.Avisos, append(fe.avisos(), fp.avisos()...)...)
			return res, "", errors.New("estatísticas e performance pararam de responder; tente de novo mais tarde")
		}
		// dado que faltou por falha ou limite: não troca o dia salvo por um dia pela metade (a próxima busca tenta de novo)
		if estatFalhou || !estatPediu && fe.faltou(dia, false) {
			continue
		}
		if (perfFalhou || !perfPediu) && fp.faltou(dia, perfPediu) {
			continue
		}
		regs := c.d.Diario.MontarDia(clienteID, dia, estat, perf)
		if len(regs) == 0 {
			continue
		}
		// dia fechado que já tinha km não é trocado por um dia todo zerado: a API às vezes responde vazio de passagem
		// (ex.: no reinício do servidor). Mantém o salvo e o dia volta na próxima busca.
		if dia != hoje && !algumRodou(regs) {
			salvos, err := c.d.Diario.Listar(ctx, clienteID, dia, dia)
			if err != nil {
				return res, "", err
			}
			if algumRodou(salvos) {
				fe.perdidos = append(fe.perdidos, dia)
				res.Avisos = append(res.Avisos, "a API devolveu "+dia+" sem km; o dia já salvo foi mantido e volta na próxima busca")
				continue
			}
		}
		if err := c.d.Diario.SalvarDia(ctx, clienteID, dia, regs); err != nil {
			return res, "", err
		}
		res.DiasComDados++
		if len(regs) > res.Veiculos {
			res.Veiculos = len(regs)
		}
		// motoristas: só quando a performance do dia veio (é ela que traz os vínculos de cada veículo)
		if perfPediu && !perfFalhou {
			plano := c.d.Diario.PlanoMotoristas(dia, regs, perf)
			salvou, err := c.motoristasDoDia(ctx, token, clienteID, dia, plano, fe, fp)
			if err != nil {
				return res, "", err
			}
			if !salvou && (fe.limite || fp.limite) {
				// este dia já está em perdidos (falhas_t.errou); os seguintes ficam para a próxima busca
				fp.perdidos = append(fp.perdidos, dias[i+1:]...)
				marcarPausa(&res, fe, fp)
				break
			}
			if !salvou {
				continue // motoristas pela metade: o dia não está completo
			}
		}
		if aoCompletar != nil {
			aoCompletar(dia)
		}
	}
	res.Performance = !fp.desligado
	res.Avisos = append(res.Avisos, append(fe.avisos(), fp.avisos()...)...)
	if !extras {
		return res, hoje, nil
	}

	// odômetro: o último de cada veículo nos últimos 30 dias
	if odo, err := c.d.API.Odometro(ctx, token, agora.Add(-30*24*time.Hour), agora); err == nil {
		if res.Odometros, err = c.d.Odometro.Substituir(ctx, clienteID, odo); err != nil {
			return res, "", err
		}
	} else if errors.Is(err, gobraxapi.ErrTokenInvalido) {
		return res, "", err
	} else {
		res.Avisos = append(res.Avisos, "odômetro não veio: "+err.Error())
	}

	// premiação: do mês anterior ao início até o mês atual (a API recusa início e fim no mesmo mês;
	// e o mês anterior serve para comparar a nota)
	premIni := utils.SomarDias(ini, -31)
	if c.d.Historico > c.d.Dias {
		premIni = utils.SomarDias(hoje, -(c.d.Historico - 1))
	}
	prem, err := c.d.API.Premiacao(ctx, token, utils.MesAPI(premIni), utils.MesAPI(hoje))
	if err != nil && errors.Is(err, gobraxapi.ErrTokenInvalido) {
		return res, "", err
	}
	if err != nil && premIni != utils.SomarDias(ini, -31) {
		prem, err = c.d.API.Premiacao(ctx, token, utils.MesAPI(utils.SomarDias(ini, -31)), utils.MesAPI(hoje))
	}
	if err == nil {
		if res.MesesPremio, err = c.d.Premiacao.Salvar(ctx, clienteID, prem); err != nil {
			return res, "", err
		}
	} else {
		res.Avisos = append(res.Avisos, "premiação não veio: "+err.Error())
	}

	// dias perdidos voltam na próxima busca: o "último dia completo" fica antes do primeiro perdido
	ultimo := hoje
	antigo := map[string]bool{}
	for _, d := range historico {
		antigo[d] = true
	}
	perdidos := []string{}
	for _, d := range append(append([]string{}, fe.perdidos...), fp.perdidos...) {
		if !antigo[d] {
			perdidos = append(perdidos, d)
		}
	}
	if len(perdidos) > 0 {
		sort.Strings(perdidos)
		ultimo = utils.SomarDias(perdidos[0], -1)
	}
	return res, ultimo, nil
}

func (c *coleta_t) ExecutarTodos(ctx context.Context) map[string]error {
	out := map[string]error{}
	clis, err := c.d.Clientes.Listar(ctx)
	if err != nil {
		out["(lista de clientes)"] = err
		return out
	}
	for _, cl := range clis {
		if !cl.TemToken {
			continue
		}
		res, err := c.Executar(ctx, cl.ID)
		out[cl.Nome] = err
		if err != nil {
			logrus.Warnf("coleta: %s: %v", cl.Nome, err)
			continue
		}
		logrus.Infof("coleta: %s: %s", cl.Nome, resumo(res))
		for _, a := range res.Avisos {
			logrus.Warnf("coleta: %s: %s", cl.Nome, a)
		}
	}
	return out
}

// AtualizarHoje: a busca completa roda de hora em hora; entre uma e outra, esta refaz só o dia de hoje (estatísticas,
// performance e motoristas) para o consumo, a faixa verde e o motor ligado parado andarem ao longo do dia.
// Não mexe na situação da busca nem no "último dia completo". Pula o cliente que nunca teve a busca completa,
// o que está com busca em andamento, o que deu erro (token vencido etc.: a busca completa tenta de novo) e o que está
// em pausa pedida pela API (para não gastar o limite dela).
func (c *coleta_t) AtualizarHoje(ctx context.Context) map[string]error {
	out := map[string]error{}
	clis, err := c.d.Clientes.Listar(ctx)
	if err != nil {
		out["(lista de clientes)"] = err
		return out
	}
	for _, cl := range clis {
		if !cl.TemToken {
			continue
		}
		sit, err := c.d.Repo.Buscar(ctx, cl.ID)
		if err != nil {
			out[cl.Nome] = err
			continue
		}
		if !sit.UltimoDia.Valid || sit.Situacao == SituacaoAguardando || sit.Situacao == SituacaoRodando || sit.Situacao == SituacaoErro {
			continue
		}
		if !trancar(cl.ID) {
			continue
		}
		agora := c.d.Agora()
		hoje := utils.DiaBR(agora)
		res, _, err := c.buscar(ctx, cl.ID, hoje, hoje, agora, false, nil, nil)
		liberar(cl.ID)
		out[cl.Nome] = err
		switch {
		case err != nil:
			logrus.Warnf("coleta (hoje): %s: %v", cl.Nome, err)
		case res.AguardarAte != nil:
			logrus.Infof("coleta (hoje): %s: a API pediu pausa até %s; fica para a próxima", cl.Nome, utils.HoraBR(*res.AguardarAte))
		}
	}
	return out
}

func (c *coleta_t) MarcarInterrompidas(ctx context.Context) (int64, error) {
	return c.d.Repo.MarcarInterrompidas(ctx, c.d.Agora())
}

func (c *coleta_t) Situacao(ctx context.Context, clienteID int64) (Situacao_t, error) {
	r, err := c.d.Repo.Buscar(ctx, clienteID)
	if err != nil {
		return Situacao_t{}, err
	}
	s := Situacao_t{ClienteID: clienteID, IniciadaEm: r.IniciadaEm, TerminadaEm: r.TerminadaEm, Situacao: r.Situacao, Mensagem: r.Mensagem, Avisos: r.Avisos}
	if r.UltimoDia.Valid {
		s.UltimoDia = r.UltimoDia.String
	}
	if s.Situacao == "" {
		s.Situacao = SituacaoNunca
	}
	if s.Avisos == nil {
		s.Avisos = []string{}
	}
	return s, nil
}

// algumRodou diz se algum veículo do dia teve km
func algumRodou(regs []diario.Registro_t) bool {
	for _, r := range regs {
		if r.Rodou {
			return true
		}
	}
	return false
}
