package base_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"analisefrota/modules/base"
	"analisefrota/modules/base/base_repo"
)

func f(v float64) *float64 { return &v }
func txt(v string) *string  { return &v }

type PremissasSuite struct {
	suite.Suite
	repo *RepositoryMock_t
	svc  base.Service_I
	ctx  context.Context
}

func (s *PremissasSuite) SetupTest() {
	s.repo = new(RepositoryMock_t)
	s.svc = base.NewBaseCom(s.repo)
	s.ctx = context.Background()
}

func (s *PremissasSuite) TestChaveClienteIgualAoPainel() {
	s.Equal("transportes sao joao", base.ChaveCliente("Transportes São João Ltda."))
	s.Equal("transportes sao joao", base.ChaveCliente("  transportes  SAO JOAO "))
	s.Equal("caju", base.ChaveCliente("Caju S.A."))
	s.Equal("caju", base.ChaveCliente("CAJU - ME"))
	s.Equal("pr-transportes-sao-joao-ltda-", base.IDPremissas("Transportes São João Ltda."))
}

func (s *PremissasSuite) TestAchaDocumentoAntigoComValorEmTexto() {
	s.repo.On("Listar", s.ctx, "premissas").Return([]base_repo.DocumentoRow_t{
		{ID: "pr-outro", Dados: []byte(`{"cliente":"Outro"}`)},
		{ID: "pr-caju", Dados: []byte(`{"cliente":"CAJU LTDA","valorEquip":"1.159,90","qtd":42,"uf":"SP"}`)},
	}, nil)

	p, achou, err := s.svc.Premissas(s.ctx, "Caju")

	s.Require().NoError(err)
	s.True(achou)
	s.Equal("pr-caju", p.ID)
	s.InDelta(1159.90, *p.ValorEquip, 0.001)
	s.InDelta(42, *p.Qtd, 0.001)
	s.Equal("sp", p.UF)
}

func (s *PremissasSuite) TestSemDocumento() {
	s.repo.On("Listar", s.ctx, "premissas").Return([]base_repo.DocumentoRow_t{}, nil)
	_, achou, err := s.svc.Premissas(s.ctx, "Caju")
	s.Require().NoError(err)
	s.False(achou)
}

func (s *PremissasSuite) TestCriaDocumentoNoFormatoDoPainel() {
	var gravado map[string]any
	s.repo.On("Listar", s.ctx, "premissas").Return([]base_repo.DocumentoRow_t{}, nil)
	s.repo.On("Gravar", s.ctx, "premissas", "pr-frota-nova", mock.Anything, int64(5)).
		Run(func(a mock.Arguments) { s.Require().NoError(json.Unmarshal(a.Get(3).([]byte), &gravado)) }).Return(nil)

	p, err := s.svc.SalvarPremissas(s.ctx, "Frota Nova", base.MudancaPremissas_t{ValorEquip: f(159.9), Qtd: f(30), UF: txt("PR")}, "Ana", 5)

	s.Require().NoError(err)
	s.Equal("pr-frota-nova", p.ID)
	s.Equal("Frota Nova", gravado["cliente"])
	s.InDelta(159.9, gravado["valorEquip"], 0.001)
	s.InDelta(30, gravado["qtd"], 0.001)
	s.Equal("pr", gravado["uf"])
	hist := gravado["historico"].([]any)
	s.Require().Len(hist, 1)
	h := hist[0].(map[string]any)
	s.Equal("Ana", h["por"])
	s.Contains(h["mudou"], "R$ 159,90")
	s.Contains(h["mudou"], "média Brasil → Paraná")
}

func (s *PremissasSuite) TestAtualizaSemPerderCamposDoPainel() {
	var gravado map[string]any
	s.repo.On("Listar", s.ctx, "premissas").Return([]base_repo.DocumentoRow_t{
		{ID: "pr-caju", Dados: []byte(`{"cliente":"Caju","valorEquip":150,"preco":6.5,"grupo":"A","historico":[{"mudou":"antes"}]}`)},
	}, nil)
	s.repo.On("Gravar", s.ctx, "premissas", "pr-caju", mock.Anything, int64(1)).
		Run(func(a mock.Arguments) { s.Require().NoError(json.Unmarshal(a.Get(3).([]byte), &gravado)) }).Return(nil)

	_, err := s.svc.SalvarPremissas(s.ctx, "caju", base.MudancaPremissas_t{Qtd: f(12)}, "Ana", 1)

	s.Require().NoError(err)
	s.InDelta(150, gravado["valorEquip"], 0.001, "o valor que já estava fica")
	s.InDelta(6.5, gravado["preco"], 0.001)
	s.Equal("A", gravado["grupo"], "campo que só o painel conhece fica")
	s.Len(gravado["historico"], 2)
}

func (s *PremissasSuite) TestNadaMudouNaoGrava() {
	s.repo.On("Listar", s.ctx, "premissas").Return([]base_repo.DocumentoRow_t{
		{ID: "pr-caju", Dados: []byte(`{"cliente":"Caju","qtd":12,"uf":"sp"}`)},
	}, nil)
	_, err := s.svc.SalvarPremissas(s.ctx, "Caju", base.MudancaPremissas_t{Qtd: f(12), UF: txt("SP")}, "Ana", 1)
	s.Require().NoError(err)
	s.repo.AssertNotCalled(s.T(), "Gravar", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func (s *PremissasSuite) TestRecusaValoresForaDoLimite() {
	s.ErrorIs(base.ValidarPremissas(base.MudancaPremissas_t{ValorEquip: f(0)}), base.ErrValorContrato)
	s.ErrorIs(base.ValidarPremissas(base.MudancaPremissas_t{Qtd: f(2.5)}), base.ErrQtdContrato)
	s.ErrorIs(base.ValidarPremissas(base.MudancaPremissas_t{Qtd: f(0)}), base.ErrQtdContrato)
	s.ErrorIs(base.ValidarPremissas(base.MudancaPremissas_t{UF: txt("xx")}), base.ErrUFDiesel)
	s.NoError(base.ValidarPremissas(base.MudancaPremissas_t{UF: txt(" BR ")}))
	_, err := s.svc.SalvarPremissas(s.ctx, "Caju", base.MudancaPremissas_t{UF: txt("zz")}, "Ana", 1)
	s.ErrorIs(err, base.ErrUFDiesel)
	s.repo.AssertNotCalled(s.T(), "Listar", mock.Anything, mock.Anything)
}

func TestPremissasSuite(t *testing.T) { suite.Run(t, new(PremissasSuite)) }
