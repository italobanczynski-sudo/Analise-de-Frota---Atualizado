package implantacao_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"analisefrota/modules/implantacao"
)

func f(v float64) *float64 { return &v }

type ImplantacaoSuite struct {
	suite.Suite
	svc   implantacao.Service_I
	agora time.Time
	cfg   implantacao.Config_t
}

func (s *ImplantacaoSuite) SetupTest() {
	s.svc = implantacao.NewImplantacao()
	s.agora = time.Date(2026, 12, 4, 13, 0, 0, 0, time.UTC) // 10:00 em Brasília
	// o padrão do servidor: 30 dias na primeira busca, 365 no histórico, 4 dias antigos por hora
	s.cfg = implantacao.Config_t{Automatica: true, IntervaloMin: 60, DiasPrimeira: 30, DiasHistorico: 365, PorBusca: 4}
}

// clienteCompleto é um cliente com tudo feito há muito tempo
func (s *ImplantacaoSuite) clienteCompleto() implantacao.Fatos_t {
	return implantacao.Fatos_t{
		Agora: s.agora, CriadoEm: s.agora.AddDate(0, -3, 0), TemToken: true, Config: s.cfg,
		Busca:         implantacao.Busca_t{Situacao: "ok", UltimoDia: "2026-12-04"},
		DiasCompletos: 250, DiasRodou: 260, PrimeiroDia: "2026-01-10", Veiculos: 40, Motoristas: 55,
		Condutores: 50, ComTelefone: 50, Gestores: 2,
		ValorEquip: f(159.9), Qtd: f(40), UF: "sp", UFNome: "São Paulo",
	}
}

func (s *ImplantacaoSuite) item(r implantacao.Implantacao_t, chave string) implantacao.Item_t {
	for _, it := range r.Itens {
		if it.Chave == chave {
			return it
		}
	}
	s.FailNow("item não encontrado: " + chave)
	return implantacao.Item_t{}
}

func (s *ImplantacaoSuite) TestClienteCompletoEstaPronto() {
	r := s.svc.Avaliar(s.clienteCompleto())
	s.True(r.Pronta)
	s.Equal(8, r.Total)
	s.Equal(8, r.Feitos)
	s.Contains(s.item(r, implantacao.ItemHistorico).Detalhe, "Dados desde 10/01/2026")
	s.Contains(s.item(r, implantacao.ItemContrato).Detalhe, "R$ 159,90 por unidade · 40 unidades")
	s.Contains(s.item(r, implantacao.ItemGestores).Detalhe, "2 gestores recebem")
}

func (s *ImplantacaoSuite) TestClienteRecemCadastradoSemToken() {
	r := s.svc.Avaliar(implantacao.Fatos_t{Agora: s.agora, CriadoEm: s.agora, Config: s.cfg, Busca: implantacao.Busca_t{Situacao: "nunca"}})
	s.False(r.Pronta)
	s.Equal(0, r.Feitos)
	s.Equal(implantacao.EstadoPendente, s.item(r, implantacao.ItemToken).Estado)
	s.Equal(implantacao.EstadoBloqueado, s.item(r, implantacao.ItemPrimeiraBusca).Estado)
	s.Equal(implantacao.EstadoBloqueado, s.item(r, implantacao.ItemHistorico).Estado)
	s.Equal(implantacao.EstadoBloqueado, s.item(r, implantacao.ItemMotoristas).Estado)
	s.Equal(implantacao.EstadoBloqueado, s.item(r, implantacao.ItemTelefones).Estado)
	s.Equal(implantacao.EstadoPendente, s.item(r, implantacao.ItemContrato).Estado)
	s.Equal(implantacao.EstadoPendente, s.item(r, implantacao.ItemDiesel).Estado)
	s.Equal(implantacao.EstadoPendente, s.item(r, implantacao.ItemGestores).Estado)
}

func (s *ImplantacaoSuite) TestPrimeiraBuscaRodando() {
	r := s.svc.Avaliar(implantacao.Fatos_t{Agora: s.agora, CriadoEm: s.agora, TemToken: true, Config: s.cfg, Busca: implantacao.Busca_t{Situacao: "rodando"}})
	s.Equal(implantacao.EstadoOk, s.item(r, implantacao.ItemToken).Estado)
	s.Equal(implantacao.EstadoAndamento, s.item(r, implantacao.ItemPrimeiraBusca).Estado)
	s.Contains(s.item(r, implantacao.ItemPrimeiraBusca).Titulo, "30 dias")
}

func (s *ImplantacaoSuite) TestPrimeiraBuscaNaFilaComBuscaAutomaticaDesligada() {
	cfg := s.cfg
	cfg.Automatica = false
	r := s.svc.Avaliar(implantacao.Fatos_t{Agora: s.agora, CriadoEm: s.agora, TemToken: true, Config: cfg, Busca: implantacao.Busca_t{Situacao: "nunca"}})
	s.Equal(implantacao.EstadoPendente, s.item(r, implantacao.ItemPrimeiraBusca).Estado)
	s.Contains(s.item(r, implantacao.ItemPrimeiraBusca).Detalhe, "Buscar agora")
}

func (s *ImplantacaoSuite) TestTokenRecusadoPedeTokenNovo() {
	fa := s.clienteCompleto()
	fa.TokenRecusado = true
	fa.Busca = implantacao.Busca_t{Situacao: "erro", Mensagem: "a API não aceitou o token (token inválido)", UltimoDia: "2026-12-01"}
	r := s.svc.Avaliar(fa)
	s.Equal(implantacao.EstadoErro, s.item(r, implantacao.ItemToken).Estado)
	// o que já foi buscado continua valendo
	s.Equal(implantacao.EstadoOk, s.item(r, implantacao.ItemPrimeiraBusca).Estado)
	s.False(r.Pronta)
}

func (s *ImplantacaoSuite) TestPrimeiraBuscaComErro() {
	r := s.svc.Avaliar(implantacao.Fatos_t{Agora: s.agora, CriadoEm: s.agora, TemToken: true, Config: s.cfg,
		Busca: implantacao.Busca_t{Situacao: "erro", Mensagem: "estatísticas e performance pararam de responder"}})
	it := s.item(r, implantacao.ItemPrimeiraBusca)
	s.Equal(implantacao.EstadoErro, it.Estado)
	s.Contains(it.Detalhe, "pararam de responder")
}

func (s *ImplantacaoSuite) TestHistoricoChegandoMostraProgressoEPrevisao() {
	fa := s.clienteCompleto()
	fa.CriadoEm = s.agora.Add(-21 * time.Hour) // (365-30)/4 = 84 buscas de 1 h: falta muito
	fa.DiasCompletos = 60
	r := s.svc.Avaliar(fa)
	it := s.item(r, implantacao.ItemHistorico)
	s.Equal(implantacao.EstadoAndamento, it.Estado)
	s.Require().NotNil(it.Progresso)
	s.Equal(25, *it.Progresso, "21 de 84 horas = 25%, mais que 60 de 365 dias")
	s.Require().NotNil(it.Previsao)
	s.Equal(fa.CriadoEm.Add(84*time.Hour), *it.Previsao)
	s.Contains(it.Detalhe, "260 dias com a frota rodando")
	s.Contains(it.Detalhe, "07/12 às 01:00")
}

func (s *ImplantacaoSuite) TestHistoricoTerminaPeloPrazoMesmoComDiasSemFrota() {
	fa := s.clienteCompleto()
	fa.CriadoEm = s.agora.Add(-85 * time.Hour)
	fa.DiasCompletos = 120 // cliente com a Gobrax há só 4 meses: o resto do ano nunca terá dado
	r := s.svc.Avaliar(fa)
	s.Equal(implantacao.EstadoOk, s.item(r, implantacao.ItemHistorico).Estado)
}

func (s *ImplantacaoSuite) TestHistoricoDesligadoNoServidor() {
	fa := s.clienteCompleto()
	fa.Config.DiasHistorico = 30
	fa.CriadoEm = s.agora
	r := s.svc.Avaliar(fa)
	s.Equal(implantacao.EstadoOk, s.item(r, implantacao.ItemHistorico).Estado)
}

func (s *ImplantacaoSuite) TestSemMotoristasVinculadosAvisa() {
	fa := s.clienteCompleto()
	fa.Motoristas, fa.Condutores, fa.ComTelefone = 0, 0, 0
	r := s.svc.Avaliar(fa)
	s.Equal(implantacao.EstadoPendente, s.item(r, implantacao.ItemMotoristas).Estado)
	s.Contains(s.item(r, implantacao.ItemMotoristas).Detalhe, "plataforma Gobrax")
	s.Equal(implantacao.EstadoBloqueado, s.item(r, implantacao.ItemTelefones).Estado)
}

func (s *ImplantacaoSuite) TestTelefonesPelaMetade() {
	fa := s.clienteCompleto()
	fa.ComTelefone = 20
	r := s.svc.Avaliar(fa)
	it := s.item(r, implantacao.ItemTelefones)
	s.Equal(implantacao.EstadoAndamento, it.Estado)
	s.Equal(40, *it.Progresso)
	s.Contains(it.Detalhe, "20 de 50")
	fa.ComTelefone = 0
	s.Equal(implantacao.EstadoPendente, s.item(s.svc.Avaliar(fa), implantacao.ItemTelefones).Estado)
}

func (s *ImplantacaoSuite) TestContratoPelaMetade() {
	fa := s.clienteCompleto()
	fa.Qtd = nil
	s.Contains(s.item(s.svc.Avaliar(fa), implantacao.ItemContrato).Detalhe, "unidades")
	fa.Qtd, fa.ValorEquip = f(10), nil
	s.Contains(s.item(s.svc.Avaliar(fa), implantacao.ItemContrato).Detalhe, "valor por unidade")
}

func (s *ImplantacaoSuite) TestDieselDigitadoValeSemUF() {
	fa := s.clienteCompleto()
	fa.UF, fa.PrecoDigitado = "", true
	s.Equal(implantacao.EstadoOk, s.item(s.svc.Avaliar(fa), implantacao.ItemDiesel).Estado)
}

func (s *ImplantacaoSuite) TestUmGestorNoSingular() {
	fa := s.clienteCompleto()
	fa.Gestores = 1
	s.Contains(s.item(s.svc.Avaliar(fa), implantacao.ItemGestores).Detalhe, "1 gestor recebe o resumo")
}

func TestImplantacaoSuite(t *testing.T) { suite.Run(t, new(ImplantacaoSuite)) }
