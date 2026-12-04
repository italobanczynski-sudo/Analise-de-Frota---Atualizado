package cliente

import (
	"context"
	"strings"
	"sync"
	"time"

	"analisefrota/api/middleware"
	"analisefrota/common/utils"
	"analisefrota/environment"
	modbase "analisefrota/modules/base"
	modcliente "analisefrota/modules/cliente"
	modcoleta "analisefrota/modules/coleta"
	"analisefrota/modules/diario"
	"analisefrota/modules/implantacao"
	modmensagem "analisefrota/modules/mensagem"
)

// limite de consulta do módulo diario: o histórico configurado acima disso é contado só nos últimos 400 dias
const maxDiasConsulta = 400

// quantos clientes têm o checklist montado ao mesmo tempo na lista (cada um faz algumas consultas ao banco)
const paralelosImplantacao = 4

// fontes_t são os módulos donos de cada dado do checklist (criados uma vez por pedido)
type fontes_t struct {
	coleta    modcoleta.Service_I
	diario    diario.Service_I
	mensagem  modmensagem.Service_I
	base      modbase.Service_I
	regras    implantacao.Service_I
	config    implantacao.Config_t
	agora     time.Time
	janelaIni string
	hoje      string
}

func novasFontes() fontes_t {
	cfg := environment.Cfg.Coleta
	agora := time.Now()
	hoje := utils.DiaBR(agora)
	dias := min(max(cfg.HistoricoDias, cfg.Dias, 1), maxDiasConsulta)
	return fontes_t{
		coleta: modcoleta.NewColeta(), diario: diario.NewDiario(), mensagem: modmensagem.NewMensagem(), base: modbase.NewBase(),
		regras: implantacao.NewImplantacao(),
		config: implantacao.Config_t{Automatica: cfg.Automatica, IntervaloMin: cfg.IntervaloMin, DiasPrimeira: cfg.Dias,
			DiasHistorico: cfg.HistoricoDias, PorBusca: cfg.HistoricoPorBusca},
		agora: agora, hoje: hoje, janelaIni: utils.SomarDias(hoje, -(dias - 1)),
	}
}

// Implantacao devolve o checklist de implantação de um cliente
func (m Cliente_t) Implantacao(ctx context.Context) *middleware.Response_t {
	c, err := modcliente.NewCliente().Buscar(ctx, m.ID)
	if err != nil {
		return middleware.RetErro(err)
	}
	r, err := novasFontes().checklist(ctx, c)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}

// ImplantacaoTodos devolve o checklist de todos os clientes, na ordem da lista
func (m Cliente_t) ImplantacaoTodos(ctx context.Context) *middleware.Response_t {
	clis, err := modcliente.NewCliente().Listar(ctx)
	if err != nil {
		return middleware.RetErro(err)
	}
	f := novasFontes()
	out := make([]ImplantacaoCliente_t, len(clis))
	erros := make([]error, len(clis))
	sem := make(chan struct{}, paralelosImplantacao)
	var wg sync.WaitGroup
	for i, c := range clis {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, c modcliente.Cliente_t) {
			defer wg.Done()
			defer func() { <-sem }()
			out[i], erros[i] = f.checklist(ctx, c)
		}(i, c)
	}
	wg.Wait()
	for _, err := range erros {
		if err != nil {
			return middleware.RetErro(err)
		}
	}
	return middleware.RetOkData(out)
}

// checklist junta os fatos do cliente (cada um vindo do módulo dono) e aplica as regras da implantação
func (f fontes_t) checklist(ctx context.Context, c modcliente.Cliente_t) (ImplantacaoCliente_t, error) {
	fa := implantacao.Fatos_t{Agora: f.agora, CriadoEm: c.CriadoEm, TemToken: c.TemToken, Config: f.config}

	sit, err := f.coleta.Situacao(ctx, c.ID)
	if err != nil {
		return ImplantacaoCliente_t{}, err
	}
	fa.TokenRecusado = sit.TokenRecusado()
	fa.Busca = implantacao.Busca_t{Situacao: sit.Situacao, Mensagem: sit.Mensagem, UltimoDia: sit.UltimoDia}

	completos, err := f.diario.DiasComIndicadores(ctx, c.ID, f.janelaIni, f.hoje)
	if err != nil {
		return ImplantacaoCliente_t{}, err
	}
	fa.DiasCompletos = len(completos)
	res, err := f.diario.Resumo(ctx, c.ID, f.janelaIni, f.hoje)
	if err != nil {
		return ImplantacaoCliente_t{}, err
	}
	fa.DiasRodou, fa.PrimeiroDia, fa.Veiculos, fa.Motoristas = res.DiasRodou, res.PrimeiroDia, res.Veiculos, res.Motoristas

	conds, err := f.mensagem.Condutores(ctx, c.ID)
	if err != nil {
		return ImplantacaoCliente_t{}, err
	}
	for _, cd := range conds {
		// quem só tem telefone e não rodou nos últimos 90 dias não conta: o checklist olha quem recebe mensagem
		if cd.UltimoDia == "" {
			continue
		}
		fa.Condutores++
		if cd.Telefone != "" {
			fa.ComTelefone++
		}
	}
	gestores, err := f.mensagem.Gestores(ctx, c.ID)
	if err != nil {
		return ImplantacaoCliente_t{}, err
	}
	fa.Gestores = len(gestores)

	p, _, err := f.base.Premissas(ctx, c.Nome)
	if err != nil {
		return ImplantacaoCliente_t{}, err
	}
	fa.ValorEquip, fa.Qtd, fa.UF, fa.PrecoDigitado = p.ValorEquip, p.Qtd, p.UF, p.Preco != nil
	if fa.UFNome = modbase.UFsDiesel[p.UF]; fa.UFNome == "" {
		fa.UFNome = strings.ToUpper(p.UF)
	}

	return ImplantacaoCliente_t{ClienteID: c.ID, Nome: c.Nome, Implantacao_t: f.regras.Avaliar(fa)}, nil
}
