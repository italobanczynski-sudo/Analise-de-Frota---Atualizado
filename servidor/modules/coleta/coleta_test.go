package coleta_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"analisefrota/adapters/gobraxapi"
	"analisefrota/modules/cliente"
	"analisefrota/modules/coleta"
	"analisefrota/modules/coleta/coleta_repo"
	"analisefrota/modules/diario"
	"analisefrota/modules/odometro"
	"analisefrota/modules/premiacao"
)

// ---------- mocks ----------

type RepoMock_t struct {
	mock.Mock
	ordem []string // AvancarUltimoDia e MarcarFim, na ordem em que vieram
}

func (m *RepoMock_t) Buscar(ctx context.Context, id int64) (coleta_repo.SituacaoRow_t, error) {
	a := m.Called(ctx, id)
	return a.Get(0).(coleta_repo.SituacaoRow_t), a.Error(1)
}
func (m *RepoMock_t) MarcarInicio(ctx context.Context, id int64, em time.Time) error {
	return m.Called(ctx, id, em).Error(0)
}
func (m *RepoMock_t) MarcarInterrompidas(ctx context.Context, em time.Time) (int64, error) {
	a := m.Called(ctx, em)
	return a.Get(0).(int64), a.Error(1)
}
func (m *RepoMock_t) MarcarFim(ctx context.Context, id int64, situacao, mensagem string, avisos []string, ultimoDia *string, em time.Time) error {
	return m.Called(ctx, id, situacao, mensagem, avisos, ultimoDia, em).Error(0)
}

// AvancarUltimoDia só registra (na ordem) os dias marcados como completos no meio da busca
func (m *RepoMock_t) AvancarUltimoDia(ctx context.Context, id int64, dia string) error {
	m.ordem = append(m.ordem, "avancou "+dia)
	return nil
}

type APIMock_t struct{ mock.Mock }

func (m *APIMock_t) Estatisticas(ctx context.Context, token string, ini, fim time.Time) ([]gobraxapi.EstatisticaRec_t, error) {
	a := m.Called(ctx, token, ini, fim)
	r, _ := a.Get(0).([]gobraxapi.EstatisticaRec_t)
	return r, a.Error(1)
}
func (m *APIMock_t) Performance(ctx context.Context, token string, ini, fim time.Time) ([]gobraxapi.PerformanceRec_t, error) {
	a := m.Called(ctx, token, ini, fim)
	r, _ := a.Get(0).([]gobraxapi.PerformanceRec_t)
	return r, a.Error(1)
}
func (m *APIMock_t) EstatisticasVeiculo(ctx context.Context, token, placa string, ini, fim time.Time) ([]gobraxapi.EstatisticaRec_t, error) {
	a := m.Called(ctx, token, placa, ini, fim)
	r, _ := a.Get(0).([]gobraxapi.EstatisticaRec_t)
	return r, a.Error(1)
}
func (m *APIMock_t) PerformanceVeiculo(ctx context.Context, token, placa string, ini, fim time.Time) ([]gobraxapi.PerformanceRec_t, error) {
	a := m.Called(ctx, token, placa, ini, fim)
	r, _ := a.Get(0).([]gobraxapi.PerformanceRec_t)
	return r, a.Error(1)
}
func (m *APIMock_t) Odometro(ctx context.Context, token string, ini, fim time.Time) ([]gobraxapi.OdometroRec_t, error) {
	a := m.Called(ctx, token, ini, fim)
	r, _ := a.Get(0).([]gobraxapi.OdometroRec_t)
	return r, a.Error(1)
}
func (m *APIMock_t) Premiacao(ctx context.Context, token, mesIni, mesFim string) ([]gobraxapi.PremiacaoRec_t, error) {
	a := m.Called(ctx, token, mesIni, mesFim)
	r, _ := a.Get(0).([]gobraxapi.PremiacaoRec_t)
	return r, a.Error(1)
}

type ClientesMock_t struct{ mock.Mock }

func (m *ClientesMock_t) Listar(ctx context.Context) ([]cliente.Cliente_t, error) {
	a := m.Called(ctx)
	return a.Get(0).([]cliente.Cliente_t), a.Error(1)
}
func (m *ClientesMock_t) Buscar(ctx context.Context, id int64) (cliente.Cliente_t, error) {
	a := m.Called(ctx, id)
	return a.Get(0).(cliente.Cliente_t), a.Error(1)
}
func (m *ClientesMock_t) BuscarPorNome(ctx context.Context, nome string) (cliente.Cliente_t, error) {
	a := m.Called(ctx, nome)
	return a.Get(0).(cliente.Cliente_t), a.Error(1)
}
func (m *ClientesMock_t) Criar(ctx context.Context, nome string) (cliente.Cliente_t, error) {
	a := m.Called(ctx, nome)
	return a.Get(0).(cliente.Cliente_t), a.Error(1)
}
func (m *ClientesMock_t) SalvarToken(ctx context.Context, id int64, token string) error {
	return m.Called(ctx, id, token).Error(0)
}
func (m *ClientesMock_t) Excluir(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}
func (m *ClientesMock_t) Conferir(ctx context.Context, token string) (cliente.Conferencia_t, error) {
	a := m.Called(ctx, token)
	return a.Get(0).(cliente.Conferencia_t), a.Error(1)
}
func (m *ClientesMock_t) Token(ctx context.Context, id int64) (string, error) {
	a := m.Called(ctx, id)
	return a.String(0), a.Error(1)
}

type DiarioMock_t struct{ mock.Mock }

func (m *DiarioMock_t) MontarDia(clienteID int64, dia string, estat []gobraxapi.EstatisticaRec_t, perf []gobraxapi.PerformanceRec_t) []diario.Registro_t {
	return m.Called(clienteID, dia, estat, perf).Get(0).([]diario.Registro_t)
}
func (m *DiarioMock_t) SalvarDia(ctx context.Context, clienteID int64, dia string, regs []diario.Registro_t) error {
	return m.Called(ctx, clienteID, dia, regs).Error(0)
}
func (m *DiarioMock_t) DiasComIndicadores(ctx context.Context, clienteID int64, ini, fim string) (map[string]bool, error) {
	a := m.Called(ctx, clienteID, ini, fim)
	return a.Get(0).(map[string]bool), a.Error(1)
}
func (m *DiarioMock_t) Listar(ctx context.Context, clienteID int64, ini, fim string) ([]diario.Registro_t, error) {
	a := m.Called(ctx, clienteID, ini, fim)
	return a.Get(0).([]diario.Registro_t), a.Error(1)
}

func (m *DiarioMock_t) PlanoMotoristas(dia string, regs []diario.Registro_t, perf []gobraxapi.PerformanceRec_t) diario.PlanoMotoristas_t {
	return m.Called(dia, regs, perf).Get(0).(diario.PlanoMotoristas_t)
}
func (m *DiarioMock_t) MontarMotorista(clienteID int64, dia string, p diario.Pendente_t, partes []diario.Parte_t) (diario.Registro_t, bool) {
	a := m.Called(clienteID, dia, p, partes)
	return a.Get(0).(diario.Registro_t), a.Bool(1)
}
func (m *DiarioMock_t) SalvarMotoristasDia(ctx context.Context, clienteID int64, dia string, regs []diario.Registro_t) error {
	return m.Called(ctx, clienteID, dia, regs).Error(0)
}
func (m *DiarioMock_t) Resumo(ctx context.Context, clienteID int64, ini, fim string) (diario.Resumo_t, error) {
	a := m.Called(ctx, clienteID, ini, fim)
	return a.Get(0).(diario.Resumo_t), a.Error(1)
}
func (m *DiarioMock_t) ListarMotoristas(ctx context.Context, clienteID int64, ini, fim string) ([]diario.Registro_t, error) {
	a := m.Called(ctx, clienteID, ini, fim)
	return a.Get(0).([]diario.Registro_t), a.Error(1)
}

// semMotoristas: dia sem vínculo parcial (o padrão dos testes que não olham os motoristas)
func semMotoristas(d *DiarioMock_t) {
	d.On("PlanoMotoristas", mock.Anything, mock.Anything, mock.Anything).Return(diario.PlanoMotoristas_t{}).Maybe()
	d.On("SalvarMotoristasDia", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(nil).Maybe()
	d.On("Listar", mock.Anything, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{}, nil).Maybe()
	d.On("ListarMotoristas", mock.Anything, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{}, nil).Maybe()
}

type OdometroMock_t struct{ mock.Mock }

func (m *OdometroMock_t) Substituir(ctx context.Context, clienteID int64, recs []gobraxapi.OdometroRec_t) (int, error) {
	a := m.Called(ctx, clienteID, recs)
	return a.Int(0), a.Error(1)
}
func (m *OdometroMock_t) Listar(ctx context.Context, clienteID int64) ([]odometro.Odometro_t, error) {
	return nil, nil
}

type PremiacaoMock_t struct{ mock.Mock }

func (m *PremiacaoMock_t) Salvar(ctx context.Context, clienteID int64, recs []gobraxapi.PremiacaoRec_t) ([]string, error) {
	a := m.Called(ctx, clienteID, recs)
	return a.Get(0).([]string), a.Error(1)
}
func (m *PremiacaoMock_t) Listar(ctx context.Context, clienteID int64, mes string) ([]premiacao.Premiacao_t, error) {
	return nil, nil
}

// ---------- suite ----------

type ColetaSuite struct {
	suite.Suite
	repo   *RepoMock_t
	api    *APIMock_t
	cli    *ClientesMock_t
	diario *DiarioMock_t
	odo    *OdometroMock_t
	prem   *PremiacaoMock_t
	svc    coleta.Service_I
	agora  time.Time
	ctx    context.Context
}

func (s *ColetaSuite) SetupTest() {
	s.repo, s.api, s.cli = new(RepoMock_t), new(APIMock_t), new(ClientesMock_t)
	s.diario, s.odo, s.prem = new(DiarioMock_t), new(OdometroMock_t), new(PremiacaoMock_t)
	s.agora = time.Date(2026, 10, 24, 15, 0, 0, 0, time.UTC) // 12h de 24/10 em Brasília
	s.ctx = context.Background()
	s.svc = coleta.NewColetaCom(coleta.Deps_t{
		Repo: s.repo, API: s.api, Clientes: s.cli, Diario: s.diario, Odometro: s.odo, Premiacao: s.prem,
		Agora: func() time.Time { return s.agora }, Dias: 3,
	})
	s.cli.On("Token", mock.Anything, int64(1)).Return("tk", nil).Maybe()
	s.repo.On("MarcarInicio", mock.Anything, int64(1), mock.Anything).Return(nil).Maybe()
	s.diario.On("MontarDia", int64(1), mock.Anything, mock.Anything, mock.Anything).Return([]diario.Registro_t{{Placa: "ABC1D23"}}).Maybe()
	s.diario.On("SalvarDia", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(nil).Maybe()
	s.diario.On("DiasComIndicadores", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(map[string]bool{}, nil).Maybe()
	semMotoristas(s.diario)
	s.api.On("Odometro", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.OdometroRec_t{}, nil).Maybe()
	s.odo.On("Substituir", mock.Anything, int64(1), mock.Anything).Return(15, nil).Maybe()
	s.api.On("Premiacao", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PremiacaoRec_t{}, nil).Maybe()
	s.prem.On("Salvar", mock.Anything, int64(1), mock.Anything).Return([]string{"2026-10"}, nil).Maybe()
}

func (s *ColetaSuite) diaUTC(dia string) time.Time {
	t, _ := time.Parse("2006-01-02", dia)
	return t.Add(3 * time.Hour)
}

func (s *ColetaSuite) TestPrimeiraBuscaPegaOsUltimosDiasEGuardaHoje() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	var ultimo *string
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(a mock.Arguments) { ultimo = a.Get(5).(*string) }).Return(nil)

	res, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal(3, res.DiasComDados)
	s.Equal(15, res.Odometros)
	s.api.AssertCalled(s.T(), "Estatisticas", mock.Anything, "tk", s.diaUTC("2026-10-22"), mock.Anything)
	s.api.AssertNotCalled(s.T(), "Estatisticas", mock.Anything, "tk", s.diaUTC("2026-10-21"), mock.Anything)
	s.Require().NotNil(ultimo)
	s.Equal("2026-10-24", *ultimo)
	s.api.AssertCalled(s.T(), "Premiacao", mock.Anything, "tk", "09-2026", "10-2026")
}

func (s *ColetaSuite) TestBuscaSeguinteRefazOUltimoDia() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{UltimoDia: sql.NullString{String: "2026-10-24", Valid: true}}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	res, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal(2, res.DiasComDados, "refaz 23/10 e busca 24/10")
	s.api.AssertNotCalled(s.T(), "Estatisticas", mock.Anything, "tk", s.diaUTC("2026-10-22"), mock.Anything)
}

func (s *ColetaSuite) TestTokenInvalidoParaTudoERegistraErro() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return(nil, gobraxapi.ErrTokenInvalido)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoErro, gobraxapi.ErrTokenInvalido.Error(), mock.Anything, (*string)(nil), mock.Anything).Return(nil)

	_, err := s.svc.Executar(s.ctx, 1)

	s.ErrorIs(err, gobraxapi.ErrTokenInvalido)
	s.repo.AssertExpectations(s.T())
	s.diario.AssertNotCalled(s.T(), "SalvarDia", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func (s *ColetaSuite) TestFalhaPontualNaoApagaODiaEVoltaNaProximaBusca() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	falha := gobraxapi.ErroAPI_t{Status: 500}
	s.api.On("Estatisticas", mock.Anything, "tk", s.diaUTC("2026-10-23"), mock.Anything).Return(nil, falha)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	var ultimo *string
	var avisos []string
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(a mock.Arguments) { avisos = a.Get(4).([]string); ultimo = a.Get(5).(*string) }).Return(nil)

	res, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal(2, res.DiasComDados)
	s.diario.AssertNotCalled(s.T(), "SalvarDia", mock.Anything, int64(1), "2026-10-23", mock.Anything)
	s.Equal("2026-10-22", *ultimo, "o dia perdido volta na próxima busca")
	s.Len(avisos, 1)
}

func (s *ColetaSuite) TestTresFalhasDaPerformanceDesligamAPerformance() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return(nil, gobraxapi.ErrSemAcesso)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	res, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.False(res.Performance)
	s.Equal(3, res.DiasComDados, "as estatísticas entram mesmo sem performance")
	s.Contains(res.Avisos[0], "performance parou depois de 3 falhas")
}

func (s *ColetaSuite) TestOdometroEPremiacaoQueFalhamViramAviso() {
	s.api = new(APIMock_t)
	s.svc = coleta.NewColetaCom(coleta.Deps_t{Repo: s.repo, API: s.api, Clientes: s.cli, Diario: s.diario, Odometro: s.odo, Premiacao: s.prem,
		Agora: func() time.Time { return s.agora }, Dias: 1})
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	s.api.On("Odometro", mock.Anything, "tk", mock.Anything, mock.Anything).Return(nil, errors.New("a API respondeu 500"))
	s.api.On("Premiacao", mock.Anything, "tk", mock.Anything, mock.Anything).Return(nil, gobraxapi.ErroAPI_t{Status: 400, Descricao: "Datas fornecidas inválidas"})
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	res, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal([]string{"odômetro não veio: a API respondeu 500", "premiação não veio: a API respondeu 400 (Datas fornecidas inválidas)"}, res.Avisos)
}

func (s *ColetaSuite) TestSituacaoDeQuemNuncaFoiBuscado() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{ClienteID: 1}, nil)
	sit, err := s.svc.Situacao(s.ctx, 1)
	s.Require().NoError(err)
	s.Equal(coleta.SituacaoNunca, sit.Situacao)
	s.Empty(sit.UltimoDia)
	s.NotNil(sit.Avisos)
}

// ---------- atualização rápida do dia de hoje ----------

func (s *ColetaSuite) clientesHoje() {
	s.cli.On("Listar", mock.Anything).Return([]cliente.Cliente_t{{ID: 1, Nome: "Cliente", TemToken: true}, {ID: 2, Nome: "Sem token"}}, nil)
}

func (s *ColetaSuite) TestAtualizarHojeBuscaSoHojeSemMexerNaSituacao() {
	s.clientesHoje()
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{Situacao: coleta.SituacaoOk, UltimoDia: sql.NullString{String: "2026-10-24", Valid: true}}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)

	out := s.svc.AtualizarHoje(s.ctx)

	s.NoError(out["Cliente"])
	s.NotContains(out, "Sem token")
	s.api.AssertNumberOfCalls(s.T(), "Estatisticas", 1)
	s.api.AssertCalled(s.T(), "Estatisticas", mock.Anything, "tk", s.diaUTC("2026-10-24"), mock.Anything)
	s.diario.AssertCalled(s.T(), "SalvarDia", mock.Anything, int64(1), "2026-10-24", mock.Anything)
	s.api.AssertNotCalled(s.T(), "Odometro", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	s.api.AssertNotCalled(s.T(), "Premiacao", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	s.repo.AssertNotCalled(s.T(), "MarcarInicio", mock.Anything, mock.Anything, mock.Anything)
	s.repo.AssertNotCalled(s.T(), "MarcarFim", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func (s *ColetaSuite) TestAtualizarHojePulaPausaErroENuncaBuscado() {
	for _, sit := range []coleta_repo.SituacaoRow_t{
		{Situacao: coleta.SituacaoAguardando, UltimoDia: sql.NullString{String: "2026-10-23", Valid: true}},
		{Situacao: coleta.SituacaoErro, UltimoDia: sql.NullString{String: "2026-10-23", Valid: true}},
		{},
	} {
		s.SetupTest()
		s.clientesHoje()
		s.repo.On("Buscar", mock.Anything, int64(1)).Return(sit, nil)

		s.svc.AtualizarHoje(s.ctx)

		s.api.AssertNotCalled(s.T(), "Estatisticas", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	}
}

func (s *ColetaSuite) TestDispararRecusaClienteSemToken() {
	s.cli.On("Buscar", mock.Anything, int64(7)).Return(cliente.Cliente_t{ID: 7, Nome: "Sem token"}, nil)
	s.ErrorIs(s.svc.Disparar(s.ctx, 7), cliente.ErrSemToken)
}

func (s *ColetaSuite) TestDispararRecusaBuscaRodandoHaPouco() {
	ini := s.agora.Add(-10 * time.Minute)
	s.cli.On("Buscar", mock.Anything, int64(8)).Return(cliente.Cliente_t{ID: 8, Nome: "Rodando", TemToken: true}, nil)
	s.repo.On("Buscar", mock.Anything, int64(8)).Return(coleta_repo.SituacaoRow_t{ClienteID: 8, Situacao: coleta.SituacaoRodando, IniciadaEm: &ini}, nil)
	s.ErrorIs(s.svc.Disparar(s.ctx, 8), coleta.ErrEmAndamento)
}

func (s *ColetaSuite) TestDispararClienteInexistente() {
	s.cli.On("Buscar", mock.Anything, int64(9)).Return(cliente.Cliente_t{}, cliente.ErrNaoEncontrado)
	s.ErrorIs(s.svc.Disparar(s.ctx, 9), cliente.ErrNaoEncontrado)
}

func TestColetaSuite(t *testing.T) { suite.Run(t, new(ColetaSuite)) }

func (s *ColetaSuite) TestLimiteDaAPIGuardaOQueVeioEDeixaORestoParaAProxima() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	limite := gobraxapi.ErroLimite_t{Caminho: "v1/vehicle-performance", Ate: s.agora.Add(17 * time.Minute)}
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", s.diaUTC("2026-10-23"), mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", s.diaUTC("2026-10-22"), mock.Anything).Return(nil, limite)
	var ultimo *string
	var avisos []string
	var msg string
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoAguardando, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(a mock.Arguments) {
			msg = a.Get(3).(string)
			avisos = a.Get(4).([]string)
			ultimo = a.Get(5).(*string)
		}).Return(nil)

	res, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Contains(msg, "pediu uma pausa até 12:17", "17 min depois das 12h de Brasília")
	s.Equal(1, res.DiasComDados, "ontem (23/10) vem primeiro e completo")
	s.diario.AssertCalled(s.T(), "SalvarDia", mock.Anything, int64(1), "2026-10-23", mock.Anything)
	s.diario.AssertNotCalled(s.T(), "SalvarDia", mock.Anything, int64(1), "2026-10-22", mock.Anything)
	s.api.AssertNotCalled(s.T(), "Estatisticas", mock.Anything, "tk", s.diaUTC("2026-10-24"), mock.Anything)
	s.Equal("2026-10-21", *ultimo, "22/10 e hoje, que não vieram, voltam na próxima busca")
	s.Require().NotNil(res.AguardarAte)
	s.Equal(limite.Ate, *res.AguardarAte)
	s.Require().NotEmpty(avisos)
	s.Contains(avisos[0], "limite de uso")
}

func (s *ColetaSuite) TestFalhaDaPerformanceNaoGravaODiaSemIndicadores() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", s.diaUTC("2026-10-23"), mock.Anything).Return(nil, gobraxapi.ErroAPI_t{Status: 500})
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	var ultimo *string
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(a mock.Arguments) { ultimo = a.Get(5).(*string) }).Return(nil)

	res, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal(2, res.DiasComDados)
	s.diario.AssertNotCalled(s.T(), "SalvarDia", mock.Anything, int64(1), "2026-10-23", mock.Anything)
	s.Equal("2026-10-22", *ultimo)
}

func (s *ColetaSuite) TestNaoBuscaDeNovoDiaAntigoJaCompletoEComecaPorOntem() {
	s.diario = new(DiarioMock_t)
	semMotoristas(s.diario)
	s.svc = coleta.NewColetaCom(coleta.Deps_t{Repo: s.repo, API: s.api, Clientes: s.cli, Diario: s.diario, Odometro: s.odo, Premiacao: s.prem,
		Agora: func() time.Time { return s.agora }, Dias: 5})
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.diario.On("DiasComIndicadores", mock.Anything, int64(1), "2026-10-20", "2026-10-22").Return(map[string]bool{"2026-10-21": true, "2026-10-22": true}, nil)
	s.diario.On("MontarDia", int64(1), mock.Anything, mock.Anything, mock.Anything).Return([]diario.Registro_t{{Placa: "ABC1D23"}})
	var ordem []string
	s.diario.On("SalvarDia", mock.Anything, int64(1), mock.Anything, mock.Anything).Run(func(a mock.Arguments) { ordem = append(ordem, a.Get(2).(string)) }).Return(nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	_, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal([]string{"2026-10-23", "2026-10-20", "2026-10-24"}, ordem, "ontem, depois o antigo que faltava, hoje por último")
	s.api.AssertNumberOfCalls(s.T(), "Performance", 3)
}

// diarioComPlano troca o diário por um mock novo cujo dia tem o plano de motoristas dado (busca de 1 dia: hoje, 24/10)
func (s *ColetaSuite) diarioComPlano(plano diario.PlanoMotoristas_t) {
	s.diario = new(DiarioMock_t)
	s.svc = coleta.NewColetaCom(coleta.Deps_t{Repo: s.repo, API: s.api, Clientes: s.cli, Diario: s.diario, Odometro: s.odo, Premiacao: s.prem,
		Agora: func() time.Time { return s.agora }, Dias: 1})
	s.diario.On("MontarDia", int64(1), mock.Anything, mock.Anything, mock.Anything).Return([]diario.Registro_t{{Placa: "ABC1D23", Rodou: true}})
	s.diario.On("SalvarDia", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(nil)
	s.diario.On("PlanoMotoristas", "2026-10-24", mock.Anything, mock.Anything).Return(plano)
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
}

func (s *ColetaSuite) TestVinculoParcialConsultaSoOTrechoDoMotoristaEGravaComOsInteiros() {
	trecho := diario.Janela_t{Ini: s.diaUTC("2026-10-24").Add(2 * time.Hour), Fim: s.diaUTC("2026-10-24").Add(6 * time.Hour)}
	inteiro := diario.Registro_t{Placa: "XYZ9K87", Motorista: "Ana", Rodou: true}
	pend := diario.Pendente_t{Placa: "ABC1D23", Motorista: "Beto", Janelas: []diario.Janela_t{trecho}}
	s.diarioComPlano(diario.PlanoMotoristas_t{Inteiros: []diario.Registro_t{inteiro}, Pendentes: []diario.Pendente_t{pend}})
	e := []gobraxapi.EstatisticaRec_t{{VehicleIdentification: "ABC1D23"}}
	p := []gobraxapi.PerformanceRec_t{{VehicleIdentification: "ABC1D23"}}
	s.api.On("EstatisticasVeiculo", mock.Anything, "tk", "ABC1D23", trecho.Ini, trecho.Fim).Return(e, nil).Once()
	s.api.On("PerformanceVeiculo", mock.Anything, "tk", "ABC1D23", trecho.Ini, trecho.Fim).Return(p, nil).Once()
	beto := diario.Registro_t{Placa: "ABC1D23", Motorista: "Beto", Rodou: true}
	s.diario.On("MontarMotorista", int64(1), "2026-10-24", pend, []diario.Parte_t{{Estat: e, Perf: p}}).Return(beto, true)
	var gravados []diario.Registro_t
	s.diario.On("SalvarMotoristasDia", mock.Anything, int64(1), "2026-10-24", mock.Anything).Run(func(a mock.Arguments) { gravados = a.Get(3).([]diario.Registro_t) }).Return(nil)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	_, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal([]diario.Registro_t{inteiro, beto}, gravados, "quem ficou o dia todo e o vínculo parcial juntado")
	s.api.AssertExpectations(s.T())
}

func (s *ColetaSuite) TestLimiteNoTrechoDoMotoristaNaoTrocaAsLinhasEDeixaODiaParaAProxima() {
	trecho := diario.Janela_t{Ini: s.diaUTC("2026-10-24").Add(2 * time.Hour), Fim: s.diaUTC("2026-10-24").Add(6 * time.Hour)}
	s.diarioComPlano(diario.PlanoMotoristas_t{Pendentes: []diario.Pendente_t{{Placa: "ABC1D23", Motorista: "Beto", Janelas: []diario.Janela_t{trecho}}}})
	limite := gobraxapi.ErroLimite_t{Caminho: "v1/vehicle-performance", Ate: s.agora.Add(20 * time.Minute)}
	s.api.On("EstatisticasVeiculo", mock.Anything, "tk", "ABC1D23", trecho.Ini, trecho.Fim).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("PerformanceVeiculo", mock.Anything, "tk", "ABC1D23", trecho.Ini, trecho.Fim).Return(nil, limite)
	var ultimo *string
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoAguardando, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(a mock.Arguments) { ultimo = a.Get(5).(*string) }).Return(nil)

	res, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.diario.AssertNotCalled(s.T(), "SalvarMotoristasDia", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	s.Require().NotNil(res.AguardarAte)
	s.Equal(limite.Ate, *res.AguardarAte)
	s.Require().NotNil(ultimo)
	s.Equal("2026-10-23", *ultimo, "24/10 volta inteiro na próxima busca")
}

func (s *ColetaSuite) TestFalhaDasEstatisticasNaoGastaAPerformanceDoDia() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", s.diaUTC("2026-10-23"), mock.Anything).Return(nil, gobraxapi.ErroAPI_t{Status: 500})
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	_, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.api.AssertNotCalled(s.T(), "Performance", mock.Anything, "tk", s.diaUTC("2026-10-23"), mock.Anything)
	s.api.AssertNumberOfCalls(s.T(), "Performance", 2) // só os dias que serão gravados
}

func (s *ColetaSuite) TestErroAntesDaBuscaEPrazoVencidoAindaGravamOFim() {
	s.diario = new(DiarioMock_t)
	s.svc = coleta.NewColetaCom(coleta.Deps_t{Repo: s.repo, API: s.api, Clientes: s.cli, Diario: s.diario, Odometro: s.odo, Premiacao: s.prem,
		Agora: func() time.Time { return s.agora }, Dias: 3, Historico: 30, PorBusca: 2})
	falha := errors.New("banco fora do ar")
	durante := false
	s.diario.On("DiasComIndicadores", mock.Anything, int64(1), mock.Anything, mock.Anything).Run(func(mock.Arguments) { durante = coleta.EmAndamento(1) }).Return(map[string]bool{}, falha)
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	var errCtxFim error
	gravou := false
	cancel() // o prazo da busca venceu
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoErro, falha.Error(), mock.Anything, (*string)(nil), mock.Anything).
		Run(func(a mock.Arguments) { gravou, errCtxFim = true, a.Get(0).(context.Context).Err() }).Return(nil)

	_, err := s.svc.Executar(ctx, 1)

	s.ErrorIs(err, falha)
	s.repo.AssertExpectations(s.T())
	s.Require().True(gravou, "a situação não pode ficar rodando")
	s.NoError(errCtxFim, "o fim é gravado mesmo com o pedido cancelado")
	s.True(durante, "a busca em andamento aparece para o pedido manual (409)")
	s.False(coleta.EmAndamento(1), "a trava do cliente é liberada")
}

// caso Xtsul 30/11: no reinício do servidor a API devolveu ontem sem km e a busca trocou o dia bom por um dia zerado
func (s *ColetaSuite) TestDiaZeradoNaoSobrescreveDiaQueTinhaKm() {
	s.diario = new(DiarioMock_t)
	s.svc = coleta.NewColetaCom(coleta.Deps_t{
		Repo: s.repo, API: s.api, Clientes: s.cli, Diario: s.diario, Odometro: s.odo, Premiacao: s.prem,
		Agora: func() time.Time { return s.agora }, Dias: 3,
	})
	s.diario.On("MontarDia", int64(1), mock.Anything, mock.Anything, mock.Anything).Return([]diario.Registro_t{{Placa: "ABC1D23"}})
	s.diario.On("DiasComIndicadores", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(map[string]bool{}, nil)
	s.diario.On("Listar", mock.Anything, int64(1), "2026-10-23", "2026-10-23").Return([]diario.Registro_t{{Placa: "ABC1D23", Rodou: true}}, nil)
	s.diario.On("SalvarDia", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(nil)
	semMotoristas(s.diario)
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	var ultimo *string
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(a mock.Arguments) { ultimo = a.Get(5).(*string) }).Return(nil)

	_, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.diario.AssertNotCalled(s.T(), "SalvarDia", mock.Anything, int64(1), "2026-10-23", mock.Anything)
	s.diario.AssertCalled(s.T(), "SalvarDia", mock.Anything, int64(1), "2026-10-22", mock.Anything) // não tinha km antes: grava
	s.diario.AssertCalled(s.T(), "SalvarDia", mock.Anything, int64(1), "2026-10-24", mock.Anything) // hoje (parcial) sempre grava
	s.Require().NotNil(ultimo)
	s.Equal("2026-10-22", *ultimo, "o dia mantido volta na próxima busca e o robô espera por ele")
}

func (s *ColetaSuite) TestRespostaSemMotoristasNaoApagaOsMotoristasSalvos() {
	s.diario = new(DiarioMock_t)
	s.svc = coleta.NewColetaCom(coleta.Deps_t{
		Repo: s.repo, API: s.api, Clientes: s.cli, Diario: s.diario, Odometro: s.odo, Premiacao: s.prem,
		Agora: func() time.Time { return s.agora }, Dias: 3,
	})
	s.diario.On("MontarDia", int64(1), mock.Anything, mock.Anything, mock.Anything).Return([]diario.Registro_t{{Placa: "ABC1D23", Rodou: true}})
	s.diario.On("DiasComIndicadores", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(map[string]bool{}, nil)
	s.diario.On("SalvarDia", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(nil)
	s.diario.On("PlanoMotoristas", mock.Anything, mock.Anything, mock.Anything).Return(diario.PlanoMotoristas_t{})
	s.diario.On("ListarMotoristas", mock.Anything, int64(1), "2026-10-23", "2026-10-23").Return([]diario.Registro_t{{Placa: "ABC1D23", Motorista: "FULANO", Rodou: true}}, nil)
	s.diario.On("ListarMotoristas", mock.Anything, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{}, nil)
	s.diario.On("SalvarMotoristasDia", mock.Anything, int64(1), mock.Anything, mock.Anything).Return(nil)
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	_, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.diario.AssertNotCalled(s.T(), "SalvarMotoristasDia", mock.Anything, int64(1), "2026-10-23", mock.Anything)
	s.diario.AssertCalled(s.T(), "SalvarMotoristasDia", mock.Anything, int64(1), "2026-10-22", mock.Anything)
}

func (s *ColetaSuite) TestOntemCompletoJaContaComoProntoAntesDeTerminar() {
	// até anteontem (22/10) já estava completo: ontem (23/10) vale assim que é gravado, antes do fim da busca
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{UltimoDia: sql.NullString{String: "2026-10-22", Valid: true}}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(mock.Arguments) { s.repo.ordem = append(s.repo.ordem, "fim") }).Return(nil)

	_, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal([]string{"avancou 2026-10-23", "fim"}, s.repo.ordem)
}

func (s *ColetaSuite) TestOntemNaoAvancaComBuracoAntes() {
	// faltam dias antes de ontem: o "último dia completo" só anda no fim da busca
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{UltimoDia: sql.NullString{String: "2026-10-20", Valid: true}}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.PerformanceRec_t{}, nil)
	s.repo.On("MarcarFim", mock.Anything, int64(1), coleta.SituacaoOk, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	_, err := s.svc.Executar(s.ctx, 1)

	s.Require().NoError(err)
	s.Empty(s.repo.ordem)
}

func (s *ColetaSuite) TestOntemComFalhaNaoAvanca() {
	s.repo.On("Buscar", mock.Anything, int64(1)).Return(coleta_repo.SituacaoRow_t{UltimoDia: sql.NullString{String: "2026-10-22", Valid: true}}, nil)
	s.api.On("Estatisticas", mock.Anything, "tk", mock.Anything, mock.Anything).Return([]gobraxapi.EstatisticaRec_t{}, nil)
	s.api.On("Performance", mock.Anything, "tk", mock.Anything, mock.Anything).Return(nil, errors.New("a API respondeu 500"))
	s.repo.On("MarcarFim", mock.Anything, int64(1), mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	_, _ = s.svc.Executar(s.ctx, 1)

	s.NotContains(s.repo.ordem, "avancou 2026-10-23")
}
