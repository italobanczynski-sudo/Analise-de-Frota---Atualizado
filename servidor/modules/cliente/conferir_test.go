package cliente_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"analisefrota/adapters/gobraxapi"
	"analisefrota/modules/cliente"
)

type EstatisticasMock_t struct{ mock.Mock }

func (m *EstatisticasMock_t) Estatisticas(ctx context.Context, token string, ini, fim time.Time) ([]gobraxapi.EstatisticaRec_t, error) {
	a := m.Called(ctx, token, ini, fim)
	r, _ := a.Get(0).([]gobraxapi.EstatisticaRec_t)
	return r, a.Error(1)
}
func (m *EstatisticasMock_t) EstatisticasVeiculo(ctx context.Context, token, placa string, ini, fim time.Time) ([]gobraxapi.EstatisticaRec_t, error) {
	a := m.Called(ctx, token, placa, ini, fim)
	r, _ := a.Get(0).([]gobraxapi.EstatisticaRec_t)
	return r, a.Error(1)
}

func km(v float64) gobraxapi.Numero_t { return gobraxapi.Numero_t{Valor: &v} }

type ConferirSuite struct {
	suite.Suite
	api *EstatisticasMock_t
	svc cliente.Service_I
	ctx context.Context
}

func (s *ConferirSuite) SetupTest() {
	s.api = new(EstatisticasMock_t)
	// 04/12/2026 10:00 em Brasília: ontem é 03/12
	agora := func() time.Time { return time.Date(2026, 12, 4, 13, 0, 0, 0, time.UTC) }
	s.svc = cliente.NewClienteComAPI(new(RepositoryMock_t), make([]byte, 32), s.api, agora)
	s.ctx = context.Background()
}

func (s *ConferirSuite) TestTokenValidoContaVeiculosDeOntem() {
	ini := time.Date(2026, 12, 3, 3, 0, 0, 0, time.UTC)
	fim := time.Date(2026, 12, 4, 2, 59, 59, 0, time.UTC)
	s.api.On("Estatisticas", s.ctx, "abc.def", ini, fim).Return([]gobraxapi.EstatisticaRec_t{
		{VehicleIdentification: "ABC1D23", TotalMileage: km(310)},
		{VehicleIdentification: "abc-1d23", TotalMileage: km(10)}, // a mesma placa escrita de outro jeito conta uma vez
		{VehicleIdentification: "XYZ9W88", TotalMileage: km(0)},
		{VehicleIdentification: "", TotalMileage: km(50)},
	}, nil)

	c, err := s.svc.Conferir(s.ctx, " Bearer abc.def ")

	s.Require().NoError(err)
	s.True(c.Conferido)
	s.True(c.Valido)
	s.Equal("2026-12-03", c.Dia)
	s.Equal(2, c.Veiculos)
	s.Equal(1, c.Rodaram)
	s.Empty(c.Aviso)
}

func (s *ConferirSuite) TestTokenRecusadoPelaAPI() {
	s.api.On("Estatisticas", s.ctx, "abc", mock.Anything, mock.Anything).Return(nil, gobraxapi.ErrTokenInvalido)
	_, err := s.svc.Conferir(s.ctx, "abc")
	s.ErrorIs(err, cliente.ErrTokenRecusado)
}

func (s *ConferirSuite) TestSemDadoDeOntemAindaValeOToken() {
	s.api.On("Estatisticas", s.ctx, "abc", mock.Anything, mock.Anything).Return(nil, gobraxapi.ErrSemDados)
	c, err := s.svc.Conferir(s.ctx, "abc")
	s.Require().NoError(err)
	s.True(c.Valido)
	s.Contains(c.Aviso, "03/12/2026")
}

func (s *ConferirSuite) TestSemAcessoAsEstatisticasAvisa() {
	s.api.On("Estatisticas", s.ctx, "abc", mock.Anything, mock.Anything).Return(nil, gobraxapi.ErrSemAcesso)
	c, err := s.svc.Conferir(s.ctx, "abc")
	s.Require().NoError(err)
	s.True(c.Valido)
	s.Contains(c.Aviso, "acesso")
}

func (s *ConferirSuite) TestAPIForaDoArFicaInconclusivo() {
	s.api.On("Estatisticas", s.ctx, "abc", mock.Anything, mock.Anything).Return(nil, errors.New("sem resposta da API"))
	c, err := s.svc.Conferir(s.ctx, "abc")
	s.Require().NoError(err)
	s.False(c.Conferido)
	s.False(c.Valido)
	s.Contains(c.Aviso, "não deu para conferir")
}

func (s *ConferirSuite) TestLimiteDaAPIFicaInconclusivo() {
	s.api.On("Estatisticas", s.ctx, "abc", mock.Anything, mock.Anything).Return(nil, gobraxapi.ErroLimite_t{Caminho: "v1/vehicle-statistics", Ate: time.Now()})
	c, err := s.svc.Conferir(s.ctx, "abc")
	s.Require().NoError(err)
	s.False(c.Conferido)
}

func (s *ConferirSuite) TestTokenEstranhoNemChegaNaAPI() {
	_, err := s.svc.Conferir(s.ctx, "abc<script>")
	s.ErrorIs(err, cliente.ErrTokenEstranho)
	s.api.AssertNotCalled(s.T(), "Estatisticas", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestConferirSuite(t *testing.T) { suite.Run(t, new(ConferirSuite)) }
