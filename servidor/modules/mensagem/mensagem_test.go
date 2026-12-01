package mensagem_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"analisefrota/modules/diario"
	"analisefrota/modules/mensagem"
	"analisefrota/modules/mensagem/mensagem_repo"
	"analisefrota/modules/premiacao"
)

// ---------- mocks ----------

type DiarioMock_t struct {
	mock.Mock
	diario.Service_I
}

func (m *DiarioMock_t) Listar(ctx context.Context, clienteID int64, ini, fim string) ([]diario.Registro_t, error) {
	a := m.Called(ctx, clienteID, ini, fim)
	return a.Get(0).([]diario.Registro_t), a.Error(1)
}

func (m *DiarioMock_t) ListarMotoristas(ctx context.Context, clienteID int64, ini, fim string) ([]diario.Registro_t, error) {
	a := m.Called(ctx, clienteID, ini, fim)
	return a.Get(0).([]diario.Registro_t), a.Error(1)
}

type PremiacaoMock_t struct {
	mock.Mock
	premiacao.Service_I
}

func (m *PremiacaoMock_t) Listar(ctx context.Context, clienteID int64, mes string) ([]premiacao.Premiacao_t, error) {
	a := m.Called(ctx, clienteID, mes)
	return a.Get(0).([]premiacao.Premiacao_t), a.Error(1)
}

type TelefonesMock_t struct{ mock.Mock }

func (m *TelefonesMock_t) Salvar(ctx context.Context, row mensagem_repo.TelefoneRow_t) error {
	return m.Called(ctx, row).Error(0)
}
func (m *TelefonesMock_t) Apagar(ctx context.Context, clienteID int64, chave string) error {
	return m.Called(ctx, clienteID, chave).Error(0)
}
func (m *TelefonesMock_t) Linhas(ctx context.Context, clienteID int64) ([]mensagem_repo.TelefoneRow_t, error) {
	a := m.Called(ctx, clienteID)
	return a.Get(0).([]mensagem_repo.TelefoneRow_t), a.Error(1)
}
func (m *TelefonesMock_t) Listar(ctx context.Context, clienteID int64) (map[string]string, error) {
	a := m.Called(ctx, clienteID)
	return a.Get(0).(map[string]string), a.Error(1)
}

type RepoMock_t struct{ mock.Mock }

func (m *RepoMock_t) Marcar(ctx context.Context, row mensagem_repo.EnviadaRow_t) error {
	return m.Called(ctx, row).Error(0)
}
func (m *RepoMock_t) Desmarcar(ctx context.Context, clienteID int64, motorista, dia string) (bool, error) {
	a := m.Called(ctx, clienteID, motorista, dia)
	return a.Bool(0), a.Error(1)
}
func (m *RepoMock_t) ListarDia(ctx context.Context, clienteID int64, dia string) ([]mensagem_repo.EnviadaRow_t, error) {
	a := m.Called(ctx, clienteID, dia)
	return a.Get(0).([]mensagem_repo.EnviadaRow_t), a.Error(1)
}
func (m *RepoMock_t) ListarCliente(ctx context.Context, clienteID int64) ([]mensagem_repo.EnviadaRow_t, error) {
	a := m.Called(ctx, clienteID)
	return a.Get(0).([]mensagem_repo.EnviadaRow_t), a.Error(1)
}
func (m *RepoMock_t) ListarMotorista(ctx context.Context, clienteID int64, motorista string) ([]mensagem_repo.EnviadaRow_t, error) {
	a := m.Called(ctx, clienteID, motorista)
	return a.Get(0).([]mensagem_repo.EnviadaRow_t), a.Error(1)
}

// ---------- dados ----------

func f(v float64) *float64 { return &v }

// reg é um veículo num dia: 10 h em movimento, 12 h de ignição, 8 h com o pé no acelerador, 500 km, 200 L (2,5 km/l),
// embalo 20%, acima do verde 3%, excesso de velocidade 1%, piloto 30%, pedal crítico 5%,
// e o início da faixa verde e o motor ligado parado dados
func reg(mot, dia string, inicioFV, ocioso float64) diario.Registro_t {
	return diario.Registro_t{Motorista: mot, Dia: dia, Rodou: true, Km: f(500), Litros: f(200), Horas: f(10), HorasMotor: f(12), HorasPedal: f(8),
		InicioFaixaVerde: f(inicioFV), MotorOcioso: f(ocioso), Embalo: f(20), ExcessoRotacao: f(3), TempoExcessoVelocidade: f(1),
		PilotoAutomatico: f(30), PressaoAcelerador: f(5)}
}

type MensagemSuite struct {
	suite.Suite
	repo      *RepoMock_t
	tel       *TelefonesMock_t
	diario    *DiarioMock_t
	premiacao *PremiacaoMock_t
	svc       mensagem.Service_I
	ctx       context.Context
}

func (s *MensagemSuite) SetupTest() {
	s.repo, s.tel, s.diario, s.premiacao = new(RepoMock_t), new(TelefonesMock_t), new(DiarioMock_t), new(PremiacaoMock_t)
	s.ctx = context.Background()
	agora := time.Date(2026, 10, 27, 10, 0, 0, 0, time.UTC) // 27/10 às 7h de Brasília
	s.svc = mensagem.NewMensagemCom(mensagem.Deps_t{Repo: s.repo, Telefones: s.tel, Diario: s.diario, Premiacao: s.premiacao, Agora: func() time.Time { return agora }})
}

// ---------- análise individual ----------

// tom de orientação: indicador pior vira "a melhorar", nunca "piorou", "queda" ou ⚠️ (não pode soar como advertência)
func (s *MensagemSuite) TestPioraOndeMaiorEMelhorDizPiorou() {
	antes := reg("ANA", "2026-10-25", 75, 10)
	antes.Litros = f(160) // 3,13 km/l
	hoje := reg("ANA", "2026-10-26", 70, 10)
	hoje.Litros = f(200) // 2,50 km/l
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{antes, hoje}, nil)
	s.Require().Len(r, 1)
	s.Equal("2,50 km/l 🔸 a melhorar (0,63 km/l de diferença)", r[0].Variaveis["5"])
	s.Equal("70,0% 🔸 a melhorar (5,0 pts de diferença)", r[0].Variaveis["6"])
	for _, v := range r[0].Variaveis {
		for _, proibida := range []string{"queda", "piorou", "caiu", "regrediu", "⚠️"} {
			s.NotContains(v, proibida)
		}
	}
}

func (s *MensagemSuite) TestAnaliseComparaCadaIndicadorComODiaAnterior() {
	ontem := reg("JOAO DA SILVA", "2026-10-26", 75, 20) // início da faixa verde subiu, motor ligado parado dobrou
	ontem.Litros = f(180)                               // 2,78 km/l
	ontem.PilotoAutomatico = f(30.5)                    // estável
	regs := []diario.Registro_t{reg("JOAO DA SILVA", "2026-10-24", 50, 2), reg("JOAO DA SILVA", "2026-10-25", 72, 10), ontem}

	r := mensagem.MontarResumos("2026-10-26", regs, nil)

	s.Require().Len(r, 1)
	v := r[0].Variaveis
	s.Equal("2026-10-25", r[0].DiaAnterior, "compara com o dia anterior, não com a média")
	s.Equal("Joao", v["1"])
	s.Equal("26/10", v["2"])
	s.Equal(" (comparado com 25/10)", v["3"])
	s.Equal("500 km", v["4"])
	s.Equal("2,78 km/l ✅ melhorou 0,28 km/l", v["5"])
	s.Equal("75,0% ✅ melhorou 3,0 pts", v["6"], "início de faixa verde: 72 → 75")
	s.Equal("20,0% ➖ estável", v["7"])
	s.Equal("20,0% 🔸 a melhorar (10,0 pts de diferença)", v["8"], "motor ligado parado: subir é piorar")
	s.Equal("3,0% ➖ estável", v["9"])
	s.Equal("1,0% ➖ estável", v["10"])
	s.Equal("30,5% ➖ estável", v["11"])
	s.Equal("5,0% ➖ estável", v["12"])
	s.Equal("ainda não calculada", v["13"])
	s.Equal("Você evoluiu! Em relação ao dia 25/10, você melhorou em 2 dos 8 indicadores e tem 1 a melhorar.", v["14"])
	s.Contains(v["15"], "Motor Ligado Parado ficou em 20,0% (no dia 25/10: 10,0%)")
	s.Contains(v["15"], "desligue o motor")
	txt := mensagem.Texto(v)
	for _, rot := range []string{"Início de Faixa Verde:", "Aproveitamento de Embalo:", "Motor Ligado Parado:", "Acelerando acima do Verde:", "Excesso de Velocidade:", "Piloto Automático:", "Pedal Crítico:"} {
		s.Contains(txt, rot)
	}
	s.True(strings.HasPrefix(txt, "Bom dia, Joao! Aqui está a sua análise de 26/10 (comparado com 25/10):"))
}

func (s *MensagemSuite) TestComparaComOUltimoDiaEmQueRodou() {
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{reg("Ana", "2026-10-20", 70, 5), reg("Ana", "2026-10-26", 70, 5)}, nil)
	s.Equal("2026-10-20", r[0].DiaAnterior, "não rodou entre 21 e 25/10")
	s.Equal(" (comparado com 20/10)", r[0].Variaveis["3"])
}

func (s *MensagemSuite) TestEvoluiuOuRegrediu() {
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{reg("Ana", "2026-10-25", 60, 10), reg("Ana", "2026-10-26", 70, 5)}, nil)
	s.True(strings.HasPrefix(r[0].Evolucao, "Você evoluiu!"), r[0].Evolucao)
	s.Contains(r[0].Evolucao, "melhorou em 2 dos")
	s.NotContains(r[0].Evolucao, "a melhorar")

	r = mensagem.MontarResumos("2026-10-26", []diario.Registro_t{reg("Ana", "2026-10-25", 70, 5), reg("Ana", "2026-10-26", 60, 10)}, nil)
	s.True(strings.HasPrefix(r[0].Evolucao, "Dá para evoluir mais."), r[0].Evolucao)
	s.Contains(r[0].Dica, "Início de Faixa Verde ficou em 60,0% (no dia 25/10: 70,0%)")
}

func (s *MensagemSuite) TestNotaDoMesContraOMesAnterior() {
	regs := []diario.Registro_t{reg("ANA  LIMA", "2026-10-26", 70, 5)}
	notas := map[string]mensagem.Nota_t{mensagem.ChaveMotorista("Ana Lima"): {Mes: "2026-10", Atual: f(87.5), Anterior: f(84), Parcial: true}}
	r := mensagem.MontarResumos("2026-10-26", regs, notas)
	s.Equal("87,5 em outubro (parcial) ✅ subiu 3,5 pontos em relação a setembro", r[0].Variaveis["13"])
	s.Equal(87.5, *r[0].Nota)

	notas[mensagem.ChaveMotorista("Ana Lima")] = mensagem.Nota_t{Mes: "2026-01", Atual: f(80), Anterior: f(90)}
	r = mensagem.MontarResumos("2026-10-26", regs, notas)
	s.Equal("80,0 em janeiro 🔸 10,0 pontos abaixo de dezembro, dá para recuperar", r[0].Variaveis["13"])

	notas[mensagem.ChaveMotorista("Ana Lima")] = mensagem.Nota_t{Mes: "2026-10", Atual: f(80)}
	r = mensagem.MontarResumos("2026-10-26", regs, notas)
	s.Equal("80,0 em outubro", r[0].Variaveis["13"])
}

func (s *MensagemSuite) TestJuntaOsVeiculosDoMesmoDiaCadaUmPelaPropriaBase() {
	a := reg("Ana", "2026-10-26", 80, 5)
	b := reg("Ana", "2026-10-26", 50, 17)
	b.Horas, b.HorasMotor, b.HorasPedal, b.Km, b.Litros, b.PressaoAcelerador = f(30), f(36), f(24), f(1000), f(500), f(13)
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{a, b}, nil)

	s.Require().Len(r, 1)
	s.Equal("57,5%", r[0].Variaveis["6"], "início de faixa verde pelo tempo em movimento: (80×10 + 50×30) ÷ 40")
	s.Equal("14,0%", r[0].Variaveis["8"], "motor ligado parado pela ignição: (5×12 + 17×36) ÷ 48")
	s.Equal("11,0%", r[0].Variaveis["12"], "pedal crítico pelo pé no acelerador: (5×8 + 13×24) ÷ 32")
	s.Equal("1.500 km", r[0].Variaveis["4"])
	s.Equal(2.14, *r[0].Kml, "1.500 km / 700 L")
}

func (s *MensagemSuite) TestDiaGravadoSemAsBasesUsaAsHorasEmMovimento() {
	a, b := reg("Ana", "2026-10-26", 80, 5), reg("Ana", "2026-10-26", 50, 17)
	a.HorasMotor, b.HorasMotor, b.Horas = nil, nil, f(30)
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{a, b}, nil)
	s.Equal("14,0%", r[0].Variaveis["8"], "(5×10 + 17×30) ÷ 40")
}

func (s *MensagemSuite) TestSemDiaAnteriorESemPiora() {
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{reg("Ana", "2026-10-26", 80, 5)}, nil)
	s.Contains(r[0].Evolucao, "Ainda não temos um dia anterior")
	s.Equal("80,0%", r[0].Variaveis["6"], "sem dia anterior, só o valor")
	s.Empty(r[0].Variaveis["3"])
	s.True(strings.HasPrefix(mensagem.Texto(r[0].Variaveis), "Bom dia, Ana! Aqui está a sua análise de 26/10:"))

	r = mensagem.MontarResumos("2026-10-26", []diario.Registro_t{reg("Ana", "2026-10-25", 80, 5), reg("Ana", "2026-10-26", 80.5, 5.5)}, nil)
	s.Contains(r[0].Evolucao, "Você manteve o nível")
	s.Contains(r[0].Dica, "todos os indicadores se mantiveram ou melhoraram em relação ao dia 25/10")
}

func (s *MensagemSuite) TestIndicadorSemDado() {
	ontem := reg("Ana", "2026-10-26", 80, 5)
	ontem.PilotoAutomatico, ontem.Litros = nil, nil
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{reg("Ana", "2026-10-25", 80, 5), ontem}, nil)
	s.Equal("sem dado no dia", r[0].Variaveis["11"])
	s.Equal("sem dado no dia", r[0].Variaveis["5"])
	s.Contains(r[0].Evolucao, "dos 6 indicadores")
}

func (s *MensagemSuite) TestIgnoraQuemNaoRodouOuSemMotorista() {
	parado := reg("Beto", "2026-10-26", 80, 5)
	parado.Rodou = false
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{parado, reg("", "2026-10-26", 80, 5), reg("Caio", "2026-10-25", 80, 5)}, nil)
	s.Empty(r)
}

func (s *MensagemSuite) TestVariaveisSemQuebraDeLinha() {
	notas := map[string]mensagem.Nota_t{"ANA": {Mes: "2026-10", Atual: f(90), Anterior: f(88)}}
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{reg("Ana", "2026-10-20", 60, 5), reg("Ana", "2026-10-26", 40, 30)}, notas)
	s.Len(r[0].Variaveis, 15)
	for k, v := range r[0].Variaveis {
		s.NotEmpty(v, k)
		s.NotContains(v, "\n", k)
	}
	txt := mensagem.Texto(r[0].Variaveis)
	s.True(strings.HasPrefix(txt, "Bom dia, Ana!"))
	s.Contains(txt, "⭐ Nota do mês: 90,0 em outubro")
	s.NotContains(txt, "{{")
}

// ---------- envio ----------

// ---------- mensagens do dia ----------

func (s *MensagemSuite) TestListarTrazOTextoProntoEANotaDaPremiacao() {
	s.semVinculos()
	s.diario.On("Listar", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{reg("ANA LIMA", "2026-10-26", 80, 5)}, nil)
	s.premiacao.On("Listar", s.ctx, int64(1), "2026-10").Return([]premiacao.Premiacao_t{{Motorista: "Ana Lima", Nota: f(87.5)}}, nil)
	s.premiacao.On("Listar", s.ctx, int64(1), "2026-09").Return([]premiacao.Premiacao_t{{Motorista: "ANA LIMA", Nota: f(84)}}, nil)
	s.repo.On("ListarDia", s.ctx, int64(1), "2026-10-26").Return([]mensagem_repo.EnviadaRow_t{}, nil)
	s.tel.On("Listar", s.ctx, int64(1)).Return(map[string]string{}, nil)

	m, err := s.svc.Listar(s.ctx, 1, "2026-10-26")

	s.Require().NoError(err)
	s.Require().Len(m, 1)
	s.True(strings.HasPrefix(m[0].Texto, "Bom dia, Ana!"))
	s.Contains(m[0].Texto, "87,5 em outubro (parcial) ✅ subiu 3,5 pontos em relação a setembro")
	s.True(strings.HasSuffix(m[0].Texto, "Boa viagem!"))
	s.Nil(m[0].Enviada)
}

func (s *MensagemSuite) semNotas() {
	s.premiacao.On("Listar", s.ctx, mock.Anything, mock.Anything).Return([]premiacao.Premiacao_t{}, nil)
}

func (s *MensagemSuite) TestMarcarGuardaORetratoDaAnalise() {
	s.semNotas()
	ontem := reg("ANA", "2026-10-26", 75, 20) // motor ligado parado foi de 8 para 20: é o ponto apontado
	s.semVinculos()
	s.diario.On("Listar", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{reg("ANA", "2026-10-25", 70, 8), ontem}, nil)
	var gravado mensagem_repo.EnviadaRow_t
	s.repo.On("Marcar", s.ctx, mock.Anything).Run(func(a mock.Arguments) { gravado = a.Get(1).(mensagem_repo.EnviadaRow_t) }).Return(nil)

	m, err := s.svc.Marcar(s.ctx, 1, "2026-10-26", "ana", 9)

	s.Require().NoError(err)
	s.NotNil(m.Enviada)
	s.Equal("ANA", gravado.Motorista, "grava o nome como vem da API")
	s.Equal("motor_ocioso", gravado.Foco)
	s.Equal(20.0, *gravado.FocoValor)
	s.Equal(8.0, *gravado.FocoMedia)
	s.Equal(int64(9), *gravado.MarcadoPor)
	s.Equal("motor_ocioso", gravado.Pioraram, "guarda os indicadores marcados com ⚠️ no texto")

	s.diario.On("ListarMotoristas", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{}, nil)
	s.repo.On("ListarDia", s.ctx, int64(1), "2026-10-26").Return([]mensagem_repo.EnviadaRow_t{}, nil)
	_, err = s.svc.Marcar(s.ctx, 1, "2026-10-26", "Beto", 9)
	s.ErrorIs(err, mensagem.ErrMotoristaSemDia)
}

// Reproduz o robô (30/11, Xtsul): o GET listou o motorista, a coleta buscou o dia de novo e o motorista principal do
// veículo trocou; o PUT seguinte respondia "este motorista não rodou neste dia". Agora a lista e a marcação vêm das
// linhas por vínculo (registros_motoristas): quem revezou o veículo também recebe, e o motorista principal da linha
// por veículo não importa mais.
func (s *MensagemSuite) TestQuemRevezouRecebeEMarcarNaoDependeDoMotoristaPrincipal() {
	s.semNotas()
	s.repo.On("ListarDia", s.ctx, int64(1), "2026-10-26").Return([]mensagem_repo.EnviadaRow_t{}, nil)
	s.tel.On("Listar", s.ctx, int64(1)).Return(map[string]string{}, nil)
	antes := reg("NATAN DA SILVA DUTRA", "2026-10-26", 75, 5)
	antes.Placa = "AAA1111"
	depois := antes
	depois.Motorista = "OUTRO MOTORISTA" // a busca seguinte deu o veículo para o outro condutor
	s.diario.On("Listar", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{antes}, nil).Once()
	s.diario.On("Listar", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{depois}, nil)
	natan, outro := reg("NATAN DA SILVA DUTRA", "2026-10-26", 72, 6), reg("OUTRO MOTORISTA", "2026-10-26", 70, 6)
	natan.Km, outro.Km = f(300), f(200)
	s.diario.On("ListarMotoristas", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{natan, outro}, nil)
	var gravado mensagem_repo.EnviadaRow_t
	s.repo.On("Marcar", s.ctx, mock.Anything).Run(func(a mock.Arguments) { gravado = a.Get(1).(mensagem_repo.EnviadaRow_t) }).Return(nil)

	lista, err := s.svc.Listar(s.ctx, 1, "2026-10-26")
	s.Require().NoError(err)
	s.Require().Len(lista, 2, "os dois que dirigiram o veículo recebem")
	s.Equal("NATAN DA SILVA DUTRA", lista[0].Motorista)
	s.Equal(300.0, *lista[0].Km, "só o trecho dele, não o dia inteiro do veículo")
	s.Equal("OUTRO MOTORISTA", lista[1].Motorista)
	s.Equal(200.0, *lista[1].Km)

	for _, l := range lista {
		m, err := s.svc.Marcar(s.ctx, 1, "2026-10-26", l.Motorista, 9)
		s.Require().NoError(err, "o que a lista mostrou tem de poder ser marcado")
		s.NotNil(m.Enviada)
		s.Equal(l.Motorista, gravado.Motorista)
		s.Equal(l.Texto, m.Texto, "a marca guarda a mesma análise da lista")
	}
}

// marcar de novo (o robô ou o painel repetindo o PUT) não falha mesmo se o dia mudou e o motorista sumiu da análise
func (s *MensagemSuite) TestMarcarDeNovoODiaJaMarcadoNaoFalha() {
	s.semNotas()
	s.diario.On("Listar", s.ctx, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{}, nil)
	s.diario.On("ListarMotoristas", s.ctx, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{}, nil)
	quando := time.Date(2026, 10, 27, 9, 0, 0, 0, time.UTC)
	s.repo.On("ListarDia", s.ctx, int64(1), "2026-10-26").Return([]mensagem_repo.EnviadaRow_t{{Motorista: "PAULO  ROBERTO", Dia: "2026-10-26", MarcadoEm: quando}}, nil)

	m, err := s.svc.Marcar(s.ctx, 1, "2026-10-26", "paulo roberto", 9)

	s.Require().NoError(err)
	s.Equal(quando, *m.Enviada)
	s.repo.AssertNotCalled(s.T(), "Marcar", mock.Anything, mock.Anything)
}

// o mesmo motorista escrito de jeitos diferentes em dois veículos do dia é uma mensagem só (antes eram duas, e o
// robô barrava as duas por "mesmo telefone")
func (s *MensagemSuite) TestMesmoMotoristaComGrafiasDiferentesEUmaMensagemSo() {
	a := reg("SILMAR SOARES NUNES", "2026-10-26", 70, 5)
	b := reg("Silmar  Soares Nunes ", "2026-10-26", 80, 5)
	ant := reg("silmar soares nunes", "2026-10-25", 60, 5)
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{a, b, ant}, map[string]mensagem.Nota_t{"SILMAR SOARES NUNES": {Mes: "2026-10", Atual: f(90)}})
	s.Require().Len(r, 1)
	s.Equal("SILMAR SOARES NUNES", r[0].Motorista)
	s.Equal(1000.0, *r[0].Km, "os dois veículos juntos")
	s.Equal("2026-10-25", r[0].DiaAnterior, "compara com o dia anterior escrito de outro jeito")
	s.Equal(90.0, *r[0].Nota)
}

// a dica não pode dizer que todos se mantiveram quando o texto marca algum indicador com 🔸
func (s *MensagemSuite) TestDicaNaoDizQueTodosMantiveramComIndicadorAMelhorar() {
	antes := reg("ANA", "2026-10-25", 75, 10)
	antes.Litros = f(160)                      // 3,13 km/l
	hoje := reg("ANA", "2026-10-26", 73.5, 10) // 1,5 pt abaixo: "a melhorar", mas menos que a piora mínima da dica
	r := mensagem.MontarResumos("2026-10-26", []diario.Registro_t{antes, hoje}, nil)
	s.Require().Len(r, 1)
	s.Contains(r[0].Variaveis["6"], "🔸 a melhorar")
	s.Empty(r[0].Foco)
	s.NotContains(r[0].Dica, "todos os indicadores se mantiveram")
	s.Contains(r[0].Dica, "🔸")

	igual := reg("ANA", "2026-10-26", 75, 10)
	igual.Litros = f(160)
	r = mensagem.MontarResumos("2026-10-26", []diario.Registro_t{antes, igual}, nil)
	s.Contains(r[0].Dica, "todos os indicadores se mantiveram")
}

func (s *MensagemSuite) TestDesmarcarSemMarcaDevolveErro() {
	s.repo.On("Desmarcar", s.ctx, int64(1), "ANA", "2026-10-26").Return(false, nil)
	s.ErrorIs(s.svc.Desmarcar(s.ctx, 1, "2026-10-26", "ANA"), mensagem.ErrNaoMarcada)
}

func (s *MensagemSuite) TestEnviadasContaOMesmoDiaUmaVez() {
	s.repo.On("ListarCliente", s.ctx, int64(1)).Return([]mensagem_repo.EnviadaRow_t{
		{Motorista: "ANA  LIMA", Dia: "2026-10-26", Foco: "embalo"},
		{Motorista: "ANA LIMA", Dia: "2026-10-26", Foco: "embalo"},
	}, nil)
	l, err := s.svc.Enviadas(s.ctx, 1)
	s.Require().NoError(err)
	s.Require().Len(l, 1)
	s.Equal(1, l[0].DiasEnviada)
	s.Equal(1, l[0].Indicadores[0].Vezes)
}

func (s *MensagemSuite) TestListarMostraQuemJaFoiEnviado() {
	s.semNotas()
	s.semVinculos()
	s.diario.On("Listar", s.ctx, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{reg("ANA", "2026-10-26", 75, 5), reg("BETO", "2026-10-26", 75, 5)}, nil)
	s.repo.On("ListarDia", s.ctx, int64(1), "2026-10-26").Return([]mensagem_repo.EnviadaRow_t{{Motorista: "ANA", MarcadoEm: time.Now()}}, nil)
	s.tel.On("Listar", s.ctx, int64(1)).Return(map[string]string{"ANA": "5511900000000"}, nil)

	m, err := s.svc.Listar(s.ctx, 1, "2026-10-26")

	s.Require().NoError(err)
	s.NotNil(m[0].Enviada)
	s.Nil(m[1].Enviada)
	s.Equal("5511900000000", m[0].Telefone, "traz o telefone cadastrado para abrir a conversa")
	s.Empty(m[1].Telefone)
}

func (s *MensagemSuite) TestCondutoresJuntaQuemRodouEQuemTemTelefone() {
	beto := reg("Beto  Souza", "2026-10-20", 70, 5)
	beto.Rodou = false // ficou parado: não conta
	s.diario.On("Listar", s.ctx, int64(1), "2026-07-29", "2026-10-27").Return([]diario.Registro_t{
		reg("Ana Lima", "2026-10-25", 70, 5), reg("ANA  LIMA", "2026-10-26", 70, 5), reg("ANA LIMA", "2026-10-26", 70, 5), beto,
		reg("CARLOS", "2026-10-01", 70, 5)}, nil)
	// vínculos: Ana (já veio como principal) e Edu, que só revezou um veículo e nunca foi o principal
	s.diario.On("ListarMotoristas", s.ctx, int64(1), "2026-07-29", "2026-10-27").Return([]diario.Registro_t{
		reg("Ana Lima", "2026-10-26", 70, 5), reg("Edu Reis", "2026-10-24", 70, 5)}, nil)
	s.tel.On("Linhas", s.ctx, int64(1)).Return([]mensagem_repo.TelefoneRow_t{
		{Chave: "CARLOS", Motorista: "Carlos", Telefone: "5511900000002"}, {Chave: "DIRCEU", Motorista: "Dirceu", Telefone: "5511900000003"}}, nil)

	c, err := s.svc.Condutores(s.ctx, 1)

	s.Require().NoError(err)
	s.Require().Len(c, 4)
	s.Equal(2, c[0].Dias, "um por nome; dias sem repetir (o vínculo do mesmo dia não conta de novo)")
	s.Equal("2026-10-26", c[0].UltimoDia)
	s.Equal(mensagem.Condutor_t{Motorista: "CARLOS", Telefone: "5511900000002", UltimoDia: "2026-10-01", Dias: 1}, c[1])
	s.Equal(mensagem.Condutor_t{Motorista: "Dirceu", Telefone: "5511900000003"}, c[2], "tem telefone mas não rodou nos 90 dias")
	s.Equal(mensagem.Condutor_t{Motorista: "Edu Reis", UltimoDia: "2026-10-24", Dias: 1}, c[3], "quem só revezou um veículo também é condutor")
}

func TestNormalizarTelefone(t *testing.T) {
	for _, c := range []struct{ entra, sai string }{
		{"(11) 90000-0000", "5511900000000"}, {"11 3000-0000", "551130000000"}, {"+55 11 90000-0000", "5511900000000"},
		{"011 90000-0000", "5511900000000"}, {"", ""}, {"   ", ""},
	} {
		n, err := mensagem.NormalizarTelefone(c.entra)
		if err != nil || n != c.sai {
			t.Errorf("%q: veio %q, %v; esperado %q", c.entra, n, err, c.sai)
		}
	}
	for _, ruim := range []string{"123", "abc", "+44 20 7946 0958", "11 90000-0000-0000"} {
		if _, err := mensagem.NormalizarTelefone(ruim); err != mensagem.ErrTelefone {
			t.Errorf("%q deveria ser recusado", ruim)
		}
	}
}

func (s *MensagemSuite) TestSalvarTelefoneGravaPeloNomeEApagaQuandoVazio() {
	var gravado mensagem_repo.TelefoneRow_t
	s.tel.On("Salvar", s.ctx, mock.Anything).Run(func(a mock.Arguments) { gravado = a.Get(1).(mensagem_repo.TelefoneRow_t) }).Return(nil)
	s.tel.On("Apagar", s.ctx, int64(1), "ANA LIMA").Return(nil)
	s.tel.On("Linhas", s.ctx, int64(1)).Return([]mensagem_repo.TelefoneRow_t{{Chave: "ANA LIMA", Motorista: "Ana Lima", Telefone: "5511900000000"}}, nil)

	n, err := s.svc.SalvarTelefone(s.ctx, 1, " Ana  Lima ", "(11) 90000-0000", 9)
	s.Require().NoError(err)
	s.Equal("5511900000000", n)
	s.Equal("ANA LIMA", gravado.Chave)
	s.Equal("Ana Lima", gravado.Motorista)
	s.Equal(int64(9), *gravado.AtualizadoPor)

	n, err = s.svc.SalvarTelefone(s.ctx, 1, "ana lima", "", 9)
	s.Require().NoError(err)
	s.Empty(n)
	s.tel.AssertCalled(s.T(), "Apagar", s.ctx, int64(1), "ANA LIMA")

	_, err = s.svc.SalvarTelefone(s.ctx, 1, "ana lima", "123", 9)
	s.ErrorIs(err, mensagem.ErrTelefone)
}

// o mesmo número em dois motoristas faz um receber a análise do outro: não grava
func (s *MensagemSuite) TestSalvarTelefoneRecusaNumeroDeOutroMotorista() {
	s.tel.On("Linhas", s.ctx, int64(1)).Return([]mensagem_repo.TelefoneRow_t{{Chave: "MARCOS", Motorista: "Marcos", Telefone: "5511900000000"}}, nil)
	_, err := s.svc.SalvarTelefone(s.ctx, 1, "Silmar", "11 90000-0000", 9)
	s.ErrorIs(err, mensagem.ErrTelefoneRepetido)
	s.Contains(err.Error(), "Marcos")
	s.tel.AssertNotCalled(s.T(), "Salvar", mock.Anything, mock.Anything)
}

func (s *MensagemSuite) TestAcompanhamentoMedeOPontoApontadoNosDiasSeguintes() {
	s.repo.On("ListarMotorista", s.ctx, int64(1), "Ana").Return([]mensagem_repo.EnviadaRow_t{
		{Motorista: "ANA", Dia: "2026-10-10", Foco: "motor_ocioso", FocoValor: f(20), FocoMedia: f(8)},
		{Motorista: "ANA", Dia: "2026-10-20", Foco: "inicio_faixa_verde", FocoValor: f(60), FocoMedia: f(75)},
		{Motorista: "ANA", Dia: "2026-10-26", Foco: "motor_ocioso", FocoValor: f(15), FocoMedia: f(9)},
		{Motorista: "ANA", Dia: "2026-10-05", Foco: ""},
	}, nil)
	s.semVinculos()
	s.diario.On("Listar", s.ctx, int64(1), "2026-10-05", "2026-10-26").Return([]diario.Registro_t{
		reg("ANA", "2026-10-11", 70, 9), reg("ANA", "2026-10-12", 70, 11), // depois de 10/10: motor parado caiu para 10 → melhorou
		reg("ANA", "2026-10-21", 59.5, 5), reg("BETO", "2026-10-21", 90, 5), // depois de 20/10: faixa verde ficou igual → não melhorou
	}, nil)

	a, err := s.svc.Acompanhamento(s.ctx, 1, "Ana")

	s.Require().NoError(err)
	s.Equal(4, a.DiasEnviada)
	s.Equal("2026-10-26", a.Envios[0].Dia, "o mais recente primeiro")
	por := map[string]mensagem.Envio_t{}
	for _, e := range a.Envios {
		por[e.Dia] = e
	}
	s.Equal(mensagem.ResultadoMelhorou, por["2026-10-10"].Resultado)
	s.Equal(10.0, *por["2026-10-10"].Depois)
	s.Equal(2, por["2026-10-10"].DiasDepois)
	s.Equal(mensagem.ResultadoNaoMelhorou, por["2026-10-20"].Resultado)
	s.Equal(mensagem.ResultadoAguardando, por["2026-10-26"].Resultado, "ainda não rodou depois")
	s.Equal(mensagem.ResultadoSemPonto, por["2026-10-05"].Resultado)
	s.Equal("Motor Ligado Parado", a.Focos[0].Rotulo)
	s.Equal(2, a.Focos[0].Vezes)
	s.Equal(1, a.Focos[0].Melhorou)
	s.Equal(1, a.Focos[0].Aguardando)
}

func (s *MensagemSuite) TestEnviadasPorMotoristaComNotaEIndicadores() {
	s.repo.On("ListarCliente", s.ctx, int64(1)).Return([]mensagem_repo.EnviadaRow_t{
		{Motorista: "ANA LIMA", Dia: "2026-10-20", Foco: "motor_ocioso", Pioraram: "kml,motor_ocioso,pressao_acelerador", Nota: f(84)},
		{Motorista: "Ana  Lima", Dia: "2026-10-26", Foco: "motor_ocioso", Pioraram: "motor_ocioso", Nota: f(86.5)},
		{Motorista: "ANA LIMA", Dia: "2026-10-22", Foco: "", Pioraram: ""},
		{Motorista: "BETO", Dia: "2026-10-26", Foco: "embalo"}, // marcada antes de guardar os que pioraram: só o foco
	}, nil)

	l, err := s.svc.Enviadas(s.ctx, 1)

	s.Require().NoError(err)
	s.Require().Len(l, 2)
	ana := l[0]
	s.Equal("Ana  Lima", ana.Motorista, "o nome da mensagem mais recente")
	s.Equal(3, ana.DiasEnviada)
	s.Equal([]string{"2026-10-26", "2026-10-22", "2026-10-20"}, []string{ana.Envios[0].Dia, ana.Envios[1].Dia, ana.Envios[2].Dia})
	s.Equal(86.5, *ana.Envios[0].Nota)
	s.Equal([]string{"Motor Ligado Parado", "Média de consumo", "Pedal Crítico"}, ana.Envios[2].Indicadores, "o foco primeiro, sem repetir")
	s.Empty(ana.Envios[1].Indicadores)
	s.Equal(mensagem.IndicadorVez_t{Chave: "motor_ocioso", Rotulo: "Motor Ligado Parado", Vezes: 2}, ana.Indicadores[0])
	s.Len(ana.Indicadores, 3)
	s.Equal("BETO", l[1].Motorista)
	s.Equal([]string{"Aproveitamento de Embalo"}, l[1].Envios[0].Indicadores)
}

func (s *MensagemSuite) TestNaoMontaDiaQueNaoTerminou() {
	_, err := s.svc.Listar(s.ctx, 1, "2026-10-27")
	s.ErrorIs(err, mensagem.ErrDiaFuturo)
}

func TestMensagemSuite(t *testing.T) { suite.Run(t, new(MensagemSuite)) }

// ---------- motoristas desligados ----------

type DesligadosMock_t struct{ mock.Mock }

func (m *DesligadosMock_t) Desligar(ctx context.Context, row mensagem_repo.DesligadoRow_t) error {
	return m.Called(ctx, row).Error(0)
}
func (m *DesligadosMock_t) Reativar(ctx context.Context, clienteID int64, chave string) error {
	return m.Called(ctx, clienteID, chave).Error(0)
}
func (m *DesligadosMock_t) Listar(ctx context.Context, clienteID int64) ([]mensagem_repo.DesligadoRow_t, error) {
	a := m.Called(ctx, clienteID)
	return a.Get(0).([]mensagem_repo.DesligadoRow_t), a.Error(1)
}

func (s *MensagemSuite) comDesligados(l []mensagem_repo.DesligadoRow_t) *DesligadosMock_t {
	d := new(DesligadosMock_t)
	d.On("Listar", s.ctx, int64(1)).Return(l, nil)
	agora := time.Date(2026, 10, 27, 10, 0, 0, 0, time.UTC)
	s.svc = mensagem.NewMensagemCom(mensagem.Deps_t{Repo: s.repo, Telefones: s.tel, Desligados: d, Diario: s.diario, Premiacao: s.premiacao, Agora: func() time.Time { return agora }})
	return d
}

// desligado não entra na fila do dia: o robô do WhatsApp lê essa fila e não manda para ele
func (s *MensagemSuite) TestListarDeixaDeForaQuemFoiDesligado() {
	s.semNotas()
	s.comDesligados([]mensagem_repo.DesligadoRow_t{{Chave: "BETO SOUZA", Motorista: "Beto Souza"}})
	s.semVinculos()
	s.diario.On("Listar", s.ctx, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{reg("ANA", "2026-10-26", 75, 5), reg("beto  souza", "2026-10-26", 75, 5)}, nil)
	s.repo.On("ListarDia", s.ctx, int64(1), "2026-10-26").Return([]mensagem_repo.EnviadaRow_t{}, nil)
	s.tel.On("Listar", s.ctx, int64(1)).Return(map[string]string{"BETO SOUZA": "5511900000000"}, nil)

	m, err := s.svc.Listar(s.ctx, 1, "2026-10-26")

	s.Require().NoError(err)
	s.Require().Len(m, 1)
	s.Equal("ANA", m[0].Motorista)
}

// desligado sai da lista de condutores (mesmo com telefone); a lista dele, para reativar, é Desligados
func (s *MensagemSuite) TestCondutoresDeixaDeForaODesligado() {
	quando := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	s.comDesligados([]mensagem_repo.DesligadoRow_t{{Chave: "ANA LIMA", Motorista: "Ana Lima", DesligadoEm: quando}, {Chave: "ZECA", Motorista: "Zeca"}})
	s.diario.On("Listar", s.ctx, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{reg("ANA LIMA", "2026-10-25", 70, 5), reg("BETO", "2026-10-25", 70, 5)}, nil)
	s.diario.On("ListarMotoristas", s.ctx, int64(1), mock.Anything, mock.Anything).Return([]diario.Registro_t{reg("ana  lima", "2026-10-26", 70, 5)}, nil)
	s.tel.On("Linhas", s.ctx, int64(1)).Return([]mensagem_repo.TelefoneRow_t{{Chave: "ZECA", Motorista: "Zeca", Telefone: "5511900000009"}}, nil)

	c, err := s.svc.Condutores(s.ctx, 1)

	s.Require().NoError(err)
	s.Equal([]mensagem.Condutor_t{{Motorista: "BETO", UltimoDia: "2026-10-25", Dias: 1}}, c)

	d, err := s.svc.Desligados(s.ctx, 1)
	s.Require().NoError(err)
	s.Equal([]mensagem.Desligado_t{{Motorista: "Ana Lima", DesligadoEm: quando}, {Motorista: "Zeca"}}, d)
}

func (s *MensagemSuite) semVinculos() {
	s.diario.On("ListarMotoristas", s.ctx, mock.Anything, mock.Anything, mock.Anything).Return([]diario.Registro_t{}, nil)
}

// vinc é o trecho de um motorista num veículo (linha de registros_motoristas)
func vinc(mot, placa, dia string, km, litros, horas, inicioFV float64) diario.Registro_t {
	r := reg(mot, dia, inicioFV, 5)
	r.Placa, r.Km, r.Litros, r.Horas, r.HorasMotor, r.HorasPedal = placa, f(km), f(litros), f(horas), f(horas), f(horas)
	return r
}

// motorista que dirigiu dois veículos no dia: uma mensagem só, com km, litros e horas somados e os percentuais
// ponderados pela base; o dia anterior dele também junta os veículos daquele dia
func (s *MensagemSuite) TestMotoristaEmDoisVeiculosRecebeUmaMensagemComTudoJunto() {
	s.semNotas()
	s.repo.On("ListarDia", s.ctx, int64(1), "2026-10-26").Return([]mensagem_repo.EnviadaRow_t{}, nil)
	s.tel.On("Listar", s.ctx, int64(1)).Return(map[string]string{"ANA": "5511900000001"}, nil)
	// a linha por veículo dá o dia inteiro do AAA para o Beto (principal) e do BBB para a Ana: não pode ser usada
	s.diario.On("Listar", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{
		vinc("BETO", "AAA1111", "2026-10-26", 600, 250, 12, 60), vinc("ANA", "BBB2222", "2026-10-26", 400, 160, 8, 80)}, nil)
	s.diario.On("ListarMotoristas", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{
		vinc("ANA", "AAA1111", "2026-10-25", 100, 50, 2, 50), vinc("Ana ", "BBB2222", "2026-10-25", 100, 50, 6, 70), // dia anterior: 62,5% e 2 km/l
		vinc("BETO", "AAA1111", "2026-10-26", 450, 200, 9, 60), vinc("ANA", "AAA1111", "2026-10-26", 150, 50, 3, 90), // Ana revezou o AAA
		vinc("ANA", "BBB2222", "2026-10-26", 400, 160, 8, 80),
	}, nil)

	l, err := s.svc.Listar(s.ctx, 1, "2026-10-26")

	s.Require().NoError(err)
	s.Require().Len(l, 2)
	ana := l[0]
	s.Equal("ANA", ana.Motorista)
	s.Equal(550.0, *ana.Km, "150 km no AAA + 400 km no BBB")
	s.Equal(2.62, *ana.Kml, "550 km ÷ 210 L")
	s.Equal("82,7%", ana.Variaveis["6"][:5], "início da faixa verde pelas horas: (90×3 + 80×8) ÷ 11")
	s.Equal("2026-10-25", ana.DiaAnterior)
	s.Equal("2,62 km/l ✅ melhorou 0,62 km/l", ana.Variaveis["5"], "contra 200 km ÷ 100 L do dia anterior, também juntos")
	s.Contains(ana.Variaveis["6"], "melhorou 17,7 pts", "contra (50×2 + 70×6) ÷ 8 = 65,0")
	s.Equal("5511900000001", ana.Telefone)
	s.Equal("BETO", l[1].Motorista)
	s.Equal(450.0, *l[1].Km, "só o trecho dele no AAA")
}

// dia sem nenhuma linha por vínculo (a performance não veio): usa a linha por veículo daquele dia para não sumir a mensagem
func (s *MensagemSuite) TestDiaSemVinculosUsaALinhaDoVeiculo() {
	s.semNotas()
	s.repo.On("ListarDia", s.ctx, int64(1), "2026-10-26").Return([]mensagem_repo.EnviadaRow_t{}, nil)
	s.tel.On("Listar", s.ctx, int64(1)).Return(map[string]string{}, nil)
	s.diario.On("Listar", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{
		reg("ANA", "2026-10-25", 70, 5), reg("ANA", "2026-10-26", 80, 5)}, nil)
	s.diario.On("ListarMotoristas", s.ctx, int64(1), "2026-10-19", "2026-10-26").Return([]diario.Registro_t{
		vinc("ANA", "AAA1111", "2026-10-26", 100, 40, 2, 90)}, nil) // 26/10 tem vínculos; 25/10 não

	l, err := s.svc.Listar(s.ctx, 1, "2026-10-26")

	s.Require().NoError(err)
	s.Require().Len(l, 1)
	s.Equal(100.0, *l[0].Km, "26/10 vem do vínculo, não da linha do veículo")
	s.Equal("2026-10-25", l[0].DiaAnterior, "25/10 vem da linha do veículo")
}

// desligado: Marcar é recusado com erro claro, e ele sai das mensagens enviadas e do acompanhamento
func (s *MensagemSuite) TestDesligadoNaoPodeSerMarcadoNemApareceNasEnviadas() {
	s.comDesligados([]mensagem_repo.DesligadoRow_t{{Chave: "BETO SOUZA", Motorista: "Beto Souza"}})

	_, err := s.svc.Marcar(s.ctx, 1, "2026-10-26", "beto  souza", 9)
	s.ErrorIs(err, mensagem.ErrMotoristaDesligado)
	s.Contains(err.Error(), "desligado")
	s.repo.AssertNotCalled(s.T(), "Marcar", mock.Anything, mock.Anything)

	_, err = s.svc.Acompanhamento(s.ctx, 1, "Beto Souza")
	s.ErrorIs(err, mensagem.ErrMotoristaDesligado)

	s.repo.On("ListarCliente", s.ctx, int64(1)).Return([]mensagem_repo.EnviadaRow_t{
		{Motorista: "ANA", Dia: "2026-10-26", Foco: "embalo"}, {Motorista: "BETO SOUZA", Dia: "2026-10-26", Foco: "embalo"}}, nil)
	e, err := s.svc.Enviadas(s.ctx, 1)
	s.Require().NoError(err)
	s.Require().Len(e, 1)
	s.Equal("ANA", e[0].Motorista)
}

// o filtro do painel: o motorista desligado some dos motoristas e da premiação; o veículo fica com tudo o que rodou
func TestFiltroDesligadosMantemOTotalDoVeiculo(t *testing.T) {
	fl := mensagem.NovoFiltro([]mensagem.Desligado_t{{Motorista: "Beto  Souza"}})
	veic := fl.Veiculos([]diario.Registro_t{reg("BETO SOUZA", "2026-10-26", 70, 5), reg("ANA", "2026-10-26", 70, 5)})
	if len(veic) != 2 || veic[0].Motorista != "" || *veic[0].Km != 500 || veic[1].Motorista != "ANA" {
		t.Errorf("linhas por veículo: %+v", veic)
	}
	mot := fl.Motoristas([]diario.Registro_t{reg("beto souza", "2026-10-26", 70, 5), reg("ANA", "2026-10-26", 70, 5)})
	if len(mot) != 1 || mot[0].Motorista != "ANA" {
		t.Errorf("linhas por vínculo: %+v", mot)
	}
	prem := fl.Premiacoes([]premiacao.Premiacao_t{{Motorista: "BETO SOUZA"}, {Motorista: "Ana"}})
	if len(prem) != 1 || prem[0].Motorista != "Ana" {
		t.Errorf("premiação: %+v", prem)
	}
	if len(mensagem.NovoFiltro(nil).Motoristas(mot)) != 1 {
		t.Error("sem desligados, nada sai")
	}
}

func (s *MensagemSuite) TestDesligarEReativarPeloNome() {
	d := s.comDesligados(nil)
	var gravado mensagem_repo.DesligadoRow_t
	d.On("Desligar", s.ctx, mock.Anything).Run(func(a mock.Arguments) { gravado = a.Get(1).(mensagem_repo.DesligadoRow_t) }).Return(nil)
	d.On("Reativar", s.ctx, int64(1), "ROGÉRIO GUERREIRO").Return(nil)

	s.Require().NoError(s.svc.Desligar(s.ctx, 1, " Rogério  Guerreiro ", 9))
	s.Equal("ROGÉRIO GUERREIRO", gravado.Chave)
	s.Equal("Rogério Guerreiro", gravado.Motorista)
	s.Equal(int64(9), *gravado.DesligadoPor)
	s.Require().NoError(s.svc.Reativar(s.ctx, 1, "rogério guerreiro"))
	s.ErrorIs(s.svc.Desligar(s.ctx, 1, "  ", 9), mensagem.ErrSemMotorista)
}
