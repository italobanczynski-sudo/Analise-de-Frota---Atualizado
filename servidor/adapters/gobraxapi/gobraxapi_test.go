package gobraxapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"analisefrota/adapters/gobraxapi"
)

type GobraxAPISuite struct {
	suite.Suite
	srv     *httptest.Server
	handler http.HandlerFunc
	api     gobraxapi.Client_I
}

func (s *GobraxAPISuite) SetupTest() {
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { s.handler(w, r) }))
	s.api = gobraxapi.NewClientCom(s.srv.URL+"/api/", s.srv.Client(), 0)
}

func (s *GobraxAPISuite) TearDownTest() { s.srv.Close() }

func (s *GobraxAPISuite) TestEstatisticasLeRecordsENumerosComoTexto() {
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		s.Equal("/api/v1/vehicle-statistics", r.URL.Path)
		s.Equal("Bearer tk", r.Header.Get("Authorization"))
		s.Equal("2026-10-23 03:00:00", r.URL.Query().Get("startDate"))
		_, _ = w.Write([]byte(`{"records":[{"vehicleIdentification":"ABC1D23","totalMileage":"12,5","totalConsumption":null,"odometer":1000}]}`))
	}
	ini := time.Date(2026, 10, 23, 3, 0, 0, 0, time.UTC)
	recs, err := s.api.Estatisticas(context.Background(), "tk", ini, ini.Add(time.Hour))
	s.Require().NoError(err)
	s.Require().Len(recs, 1)
	s.Equal(12.5, *recs[0].TotalMileage.Valor)
	s.Nil(recs[0].TotalConsumption.Valor)
	s.Equal(1000.0, *recs[0].Odometer.Valor)
}

func (s *GobraxAPISuite) TestPerformanceVeiculoPedeSoAPlacaNoTrechoDoVinculo() {
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		s.Equal("/api/v1/vehicle-performance", r.URL.Path)
		q := r.URL.Query()
		s.Equal("ABC1D23", q.Get("vehicleIdentification"))
		s.Equal("2026-10-23 05:00:00", q.Get("startDate"))
		s.Equal("2026-10-23 15:00:00", q.Get("endDate"))
		_, _ = w.Write([]byte(`{"records":[{"vehicleIdentification":"ABC1D23","indicators":{"movement":{"duration":300}}}]}`))
	}
	ini := time.Date(2026, 10, 23, 5, 0, 0, 0, time.UTC)
	recs, err := s.api.PerformanceVeiculo(context.Background(), "tk", "ABC1D23", ini, ini.Add(10*time.Hour))
	s.Require().NoError(err)
	s.Require().Len(recs, 1)
	s.Equal(300.0, *recs[0].Indicators["movement"].Duration.Valor)
}

func (s *GobraxAPISuite) TestPremiacaoLeData() {
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":[{"ID":1,"Name":"Motorista Exemplo","DocumentNumber":"<cpf>","Overview":[{"Date":"09-2026","Score":88,"TotalKM":1200,"Reward":150}]}]}`))
	}
	recs, err := s.api.Premiacao(context.Background(), "tk", "09-2026", "10-2026")
	s.Require().NoError(err)
	s.Require().Len(recs, 1)
	s.Equal("Motorista Exemplo", recs[0].Name)
	s.Equal(88.0, *recs[0].Overview[0].Score.Valor)
}

func (s *GobraxAPISuite) TestTokenInvalido() {
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"success":false,"data":{"code":61,"description":"Token inválido"}}`))
	}
	_, err := s.api.Odometro(context.Background(), "tk", time.Now(), time.Now())
	s.ErrorIs(err, gobraxapi.ErrTokenInvalido)
}

func (s *GobraxAPISuite) TestSemAcessoESemDados() {
	s.handler = func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }
	_, err := s.api.Performance(context.Background(), "tk", time.Now(), time.Now())
	s.ErrorIs(err, gobraxapi.ErrSemAcesso)
	s.handler = func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) }
	_, err = s.api.Performance(context.Background(), "tk", time.Now(), time.Now())
	s.ErrorIs(err, gobraxapi.ErrSemDados)
}

func (s *GobraxAPISuite) TestOutroErroTrazADescricao() {
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"success":false,"data":{"code":3,"description":"Datas fornecidas inválidas"}}`))
	}
	_, err := s.api.Premiacao(context.Background(), "tk", "10-2026", "10-2026")
	s.EqualError(err, "a API respondeu 400 (Datas fornecidas inválidas)")
}

func (s *GobraxAPISuite) TestEsperaQuandoRecebe429() {
	chamadas := 0
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		chamadas++
		if chamadas == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`[]`))
	}
	recs, err := s.api.Estatisticas(context.Background(), "tk", time.Now(), time.Now())
	s.NoError(err)
	s.Empty(recs)
	s.Equal(2, chamadas)
}

func (s *GobraxAPISuite) TestEsperaLongaDesisteEBloqueiaOCaminho() {
	chamadas := 0
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		chamadas++
		w.Header().Set("Retry-After", "1005")
		w.WriteHeader(http.StatusTooManyRequests)
	}
	_, err := s.api.Performance(context.Background(), "tk", time.Now(), time.Now())
	s.ErrorIs(err, gobraxapi.ErrLimite)
	_, err = s.api.Performance(context.Background(), "tk", time.Now(), time.Now())
	s.ErrorIs(err, gobraxapi.ErrLimite)
	s.Equal(1, chamadas, "não chama de novo antes do prazo que a API pediu")
}

func (s *GobraxAPISuite) TestPausaDeUmTokenNaoTravaOsOutrosClientes() {
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer tk-a" {
			w.Header().Set("Retry-After", "1005")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`[]`))
	}
	_, err := s.api.Performance(context.Background(), "tk-a", time.Now(), time.Now())
	s.ErrorIs(err, gobraxapi.ErrLimite)
	_, err = s.api.Performance(context.Background(), "tk-b", time.Now(), time.Now())
	s.NoError(err, "o limite é de cada token: outro cliente continua buscando")
}

func (s *GobraxAPISuite) TestRetryAfterEmDataHTTPBloqueiaAteAData() {
	ate := time.Now().Add(20 * time.Minute).UTC()
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", ate.Format(http.TimeFormat))
		w.WriteHeader(http.StatusTooManyRequests)
	}
	_, err := s.api.Performance(context.Background(), "tk", time.Now(), time.Now())
	var lim gobraxapi.ErroLimite_t
	s.Require().ErrorAs(err, &lim)
	s.WithinDuration(ate, lim.Ate, 2*time.Second)
}

func (s *GobraxAPISuite) TestPausaEntreChamadasValeTambemDepoisDe404() {
	var chegadas []time.Time
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		chegadas = append(chegadas, time.Now())
		w.WriteHeader(http.StatusNotFound)
	}
	api := gobraxapi.NewClientCom(s.srv.URL+"/api/", s.srv.Client(), 100*time.Millisecond)
	for range 3 {
		_, err := api.Estatisticas(context.Background(), "tk", time.Now(), time.Now())
		s.ErrorIs(err, gobraxapi.ErrSemDados)
	}
	s.Require().Len(chegadas, 3)
	for i := 1; i < len(chegadas); i++ {
		s.GreaterOrEqual(chegadas[i].Sub(chegadas[i-1]), 90*time.Millisecond, "dias sem dado em sequência não podem passar do limite de chamadas")
	}
}

func (s *GobraxAPISuite) TestPausaEntreChamadasRespeitaOCancelamento() {
	s.handler = func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`[]`)) }
	api := gobraxapi.NewClientCom(s.srv.URL+"/api/", s.srv.Client(), time.Hour)
	_, err := api.Estatisticas(context.Background(), "tk", time.Now(), time.Now())
	s.Require().NoError(err)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err = api.Estatisticas(ctx, "tk", time.Now(), time.Now())
	s.ErrorIs(err, context.DeadlineExceeded)
}

// a espera que a API pede a um cliente (429 da performance, ~75 s) não pode segurar a busca dos outros clientes
func (s *GobraxAPISuite) TestEsperaDoLimiteDeUmTokenNaoTravaOsOutros() {
	var mu sync.Mutex
	pediuA := 0
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer a" {
			mu.Lock()
			pediuA++
			n := pediuA
			mu.Unlock()
			if n == 1 {
				w.Header().Set("Retry-After", "2")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
		}
		_, _ = w.Write([]byte(`[]`))
	}
	fimA := make(chan error, 1)
	go func() {
		_, err := s.api.Performance(context.Background(), "a", time.Now(), time.Now())
		fimA <- err
	}()
	time.Sleep(200 * time.Millisecond) // "a" já está esperando o 429
	inicio := time.Now()
	_, err := s.api.Performance(context.Background(), "b", time.Now(), time.Now())
	s.Require().NoError(err)
	s.Less(time.Since(inicio), time.Second, "o outro cliente não espera o limite do primeiro")
	s.NoError(<-fimA)
	s.Equal(2, pediuA, "o primeiro repete depois da espera")
}

func (s *GobraxAPISuite) posicoes() gobraxapi.Posicoes_I {
	return gobraxapi.NewPosicoesCom(s.srv.URL+"/api/", s.srv.Client(), 0)
}

func (s *GobraxAPISuite) TestUltimaPosicaoPedeAPlacaNaJanelaELeLatLon() {
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		s.Equal("/api/v1/vehicle-last-position", r.URL.Path)
		q := r.URL.Query()
		s.Equal("ABC1D23", q.Get("vehicleIdentification"))
		s.Equal("2026-10-20 03:00:00", q.Get("startDate"))
		s.Equal("2026-10-20 03:04:59", q.Get("endDate"))
		_, _ = w.Write([]byte(`{"records":[{"vehicleIdentification":"ABC1D23","startDate":"2026-10-20 03:00:00","endDate":"2026-10-20 03:04:59","lastPosition":{"date":"2026-10-20 00:04:30","lat":-25.441105,"lon":-49.276855}}]}`))
	}
	ini := time.Date(2026, 10, 20, 3, 0, 0, 0, time.UTC)
	p, err := s.posicoes().UltimaPosicao(context.Background(), "tk", "ABC1D23", ini, ini.Add(5*time.Minute-time.Second))
	s.Require().NoError(err)
	s.Require().NotNil(p)
	// a API devolve a hora da posição no horário de Brasília; o adaptador entrega em UTC, como a janela pedida
	s.Equal("2026-10-20 03:04:30", p.Data)
	s.Equal(-25.441105, p.Lat)
	s.Equal(-49.276855, p.Lon)
}

func (s *GobraxAPISuite) TestUltimaPosicaoSemRegistroDevolveNil() {
	s.handler = func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"records":[]}`)) }
	p, err := s.posicoes().UltimaPosicao(context.Background(), "tk", "ABC1D23", time.Now(), time.Now())
	s.Require().NoError(err)
	s.Nil(p)
}

func (s *GobraxAPISuite) TestUltimaPosicaoPlacaDesconhecida() {
	s.handler = func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorCode":"400-1","errorDescription":"Vehicle not found"}`))
	}
	_, err := s.posicoes().UltimaPosicao(context.Background(), "tk", "ZZZ9999", time.Now(), time.Now())
	s.ErrorIs(err, gobraxapi.ErrVeiculoNaoEncontrado)
}

func TestGobraxAPISuite(t *testing.T) { suite.Run(t, new(GobraxAPISuite)) }
