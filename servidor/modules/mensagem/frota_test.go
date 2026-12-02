package mensagem_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"analisefrota/modules/diario"
	"analisefrota/modules/mensagem"
	"analisefrota/modules/mensagem/mensagem_repo"
	"analisefrota/modules/premiacao"
)

type GestoresMock_t struct{ mock.Mock }

func (m *GestoresMock_t) Salvar(ctx context.Context, row mensagem_repo.GestorRow_t) error {
	return m.Called(ctx, row).Error(0)
}
func (m *GestoresMock_t) Apagar(ctx context.Context, clienteID int64, telefone string) error {
	return m.Called(ctx, clienteID, telefone).Error(0)
}
func (m *GestoresMock_t) Listar(ctx context.Context, clienteID int64) ([]mensagem_repo.GestorRow_t, error) {
	a := m.Called(ctx, clienteID)
	return a.Get(0).([]mensagem_repo.GestorRow_t), a.Error(1)
}
func (m *GestoresMock_t) MarcarEnviada(ctx context.Context, row mensagem_repo.GestorEnviadaRow_t) error {
	return m.Called(ctx, row).Error(0)
}
func (m *GestoresMock_t) EnviadasDia(ctx context.Context, clienteID int64, dia string) ([]mensagem_repo.GestorEnviadaRow_t, error) {
	a := m.Called(ctx, clienteID, dia)
	return a.Get(0).([]mensagem_repo.GestorEnviadaRow_t), a.Error(1)
}

func veic(placa, mot, dia string, inicioFV, ocioso float64) diario.Registro_t {
	r := reg(mot, dia, inicioFV, ocioso)
	r.Placa = placa
	return r
}

func nota(mot string, v float64) premiacao.Premiacao_t {
	return premiacao.Premiacao_t{Motorista: mot, Nota: f(v)}
}

func TestMontarFrotaJuntaAFrotaEComparaComODiaAnterior(t *testing.T) {
	regs := []diario.Registro_t{
		veic("AAA1", "ANA", "2026-10-24", 60, 10), // dia anterior: só 24 conta (25 ninguém rodou)
		veic("AAA1", "ANA", "2026-10-26", 70, 15),
		veic("BBB2", "BRUNO", "2026-10-26", 70, 15),
		{Placa: "CCC3", Dia: "2026-10-26", Rodou: false},
	}
	resumos := []mensagem.Resumo_t{{Motorista: "ANA SOUZA LIMA", Nota: f(80)}, {Motorista: "BRUNO", Nota: f(40), FocoRotulo: "Motor Ligado Parado"}}
	fr := mensagem.MontarFrota("Caju", "2026-10-26", regs, resumos, []premiacao.Premiacao_t{nota("ANA", 80), nota("BRUNO", 40), nota("X", 150)}, []premiacao.Premiacao_t{nota("ANA", 50)}, true)

	require.Equal(t, "2026-10-24", fr.DiaAnterior)
	require.Equal(t, 2, fr.Veiculos)
	require.Equal(t, 1000.0, *fr.Km)
	require.Equal(t, 500.0, *fr.KmPorVeiculo)
	require.Equal(t, 2, fr.Condutores)
	require.Equal(t, 60.0, *fr.Nota) // 150 fica fora (nota fora de 0 a 100)
	require.Equal(t, "motor_ocioso", fr.Foco)
	require.Equal(t, "BRUNO", fr.Atencao[0].Motorista) // menor nota primeiro

	txt := fr.TextoGestor("ROBERTO ALVES", nil)
	for _, trecho := range []string{
		"Bom dia, Roberto! Aqui está o resumo da frota Caju de 26/10 (comparado com 24/10):",
		"⭐ Nota de premiação: 60,0 em outubro (parcial) ✅ subiu 10,0 pontos em relação a setembro",
		"🛣️ Produtividade: 1.000 km rodados · 2 veículos · 500 km por veículo",
		"👥 Condutores avaliados no dia: 2",
		"⛽ Média geral da frota: 2,50 km/l ➖ estável",
		"🟢 Início de Faixa Verde: 70,0% ✅ melhorou 10,0 pts",
		"⏸️ Motor Ligado Parado: 15,0% 🔸 a melhorar (5,0 pts de diferença)",
		"📈 A frota melhorou em 1 dos 8 indicadores e tem 1 a melhorar.",
		"🎯 Ponto de atenção: Motor Ligado Parado ficou em 15,0% (no dia 24/10: 10,0%).",
		"1. Bruno: nota 40,0 · Motor Ligado Parado",
		"2. Ana Lima: nota 80,0",
	} {
		require.Contains(t, txt, trecho)
	}
	require.NotContains(t, txt, "{{")
	require.True(t, strings.HasPrefix(fr.TextoGestor("", nil), "Bom dia! Aqui está"))
}

func TestAtencaoSoCincoMenorNotaPrimeiroSemNotaDepois(t *testing.T) {
	var resumos []mensagem.Resumo_t
	for i, n := range []float64{90, 30, 70, 50, 60, 40} {
		resumos = append(resumos, mensagem.Resumo_t{Motorista: string(rune('A' + i)), Nota: f(n)})
	}
	resumos = append(resumos, mensagem.Resumo_t{Motorista: "SEM NOTA", Piorou: 5})
	fr := mensagem.MontarFrota("C", "2026-10-26", []diario.Registro_t{veic("AAA1", "A", "2026-10-26", 70, 10)}, resumos, nil, nil, false)
	nomes := []string{}
	for _, a := range fr.Atencao {
		nomes = append(nomes, a.Motorista)
	}
	require.Equal(t, []string{"B", "F", "D", "E", "C"}, nomes)
	require.Contains(t, fr.TextoGestor("", nil), "Nota de premiação: ainda não calculada")
	require.Contains(t, fr.TextoGestor("", nil), "Ainda não há um dia anterior da frota para comparar.")
}

func TestFrotaSemVeiculoNoDia(t *testing.T) {
	fr := mensagem.MontarFrota("Caju", "2026-10-26", nil, nil, nil, nil, false)
	require.Equal(t, 0, fr.Veiculos)
	require.Equal(t, "Bom dia! Em 26/10 nenhum veículo da frota Caju rodou, então não há resumo da frota para este dia.", fr.TextoGestor("", nil))
}

func TestGestorTiraDesligadosEMarcaEnviados(t *testing.T) {
	ctx := context.Background()
	d, p, g, tel, rep := new(DiarioMock_t), new(PremiacaoMock_t), new(GestoresMock_t), new(TelefonesMock_t), new(RepoMock_t)
	des := new(DesligadosMock_t)
	agora := time.Date(2026, 10, 27, 10, 0, 0, 0, time.UTC)
	svc := mensagem.NewMensagemCom(mensagem.Deps_t{Repo: rep, Telefones: tel, Desligados: des, Gestores: g, Diario: d, Premiacao: p, Agora: func() time.Time { return agora }})

	regs := []diario.Registro_t{veic("AAA1", "ANA", "2026-10-26", 70, 10), veic("BBB2", "DESLIGADO", "2026-10-26", 70, 10)}
	d.On("ListarMotoristas", ctx, int64(1), "2026-10-19", "2026-10-26").Return(regs, nil)
	d.On("Listar", ctx, int64(1), "2026-10-19", "2026-10-26").Return(regs, nil)
	p.On("Listar", ctx, int64(1), "2026-10").Return([]premiacao.Premiacao_t{nota("ANA", 80), nota("DESLIGADO", 10)}, nil)
	p.On("Listar", ctx, int64(1), "2026-09").Return([]premiacao.Premiacao_t{}, nil)
	des.On("Listar", ctx, int64(1)).Return([]mensagem_repo.DesligadoRow_t{{Chave: "DESLIGADO"}}, nil)
	g.On("Listar", ctx, int64(1)).Return([]mensagem_repo.GestorRow_t{{Telefone: "5511999990000", Nome: "Roberto"}, {Telefone: "5511988880000"}}, nil)
	g.On("EnviadasDia", ctx, int64(1), "2026-10-26").Return([]mensagem_repo.GestorEnviadaRow_t{{Telefone: "5511999990000", MarcadoEm: agora}}, nil)

	r, err := svc.Gestor(ctx, 1, "Caju", "2026-10-26")
	require.NoError(t, err)
	require.Equal(t, 1, r.Condutores)
	require.Equal(t, 80.0, *r.Nota)
	require.Equal(t, 2, r.Veiculos) // o veículo continua na frota; só o condutor desligado sai
	require.Len(t, r.Atencao, 1)
	require.Len(t, r.Gestores, 2)
	require.NotNil(t, r.Gestores[0].Enviada)
	require.Nil(t, r.Gestores[1].Enviada)
	require.True(t, strings.HasPrefix(r.Gestores[0].Texto, "Bom dia, Roberto!"))
	require.NotContains(t, r.Texto, "Desligado")

	_, err = svc.Gestor(ctx, 1, "Caju", "2026-10-27")
	require.ErrorIs(t, err, mensagem.ErrDiaFuturo)
}

func TestSalvarEMarcarGestor(t *testing.T) {
	ctx := context.Background()
	g := new(GestoresMock_t)
	agora := time.Date(2026, 10, 27, 10, 0, 0, 0, time.UTC)
	svc := mensagem.NewMensagemCom(mensagem.Deps_t{Gestores: g, Agora: func() time.Time { return agora }})

	g.On("Salvar", ctx, mensagem_repo.GestorRow_t{ClienteID: 1, Telefone: "5511999990000", Nome: "Roberto Alves", AtualizadoPor: ptr(int64(7))}).Return(nil)
	n, err := svc.SalvarGestor(ctx, 1, "  Roberto   Alves ", "(11) 99999-0000", nil, 7)
	require.NoError(t, err)
	require.Equal(t, "5511999990000", n)

	_, err = svc.SalvarGestor(ctx, 1, "X", "123", nil, 7)
	require.ErrorIs(t, err, mensagem.ErrTelefone)
	_, err = svc.SalvarGestor(ctx, 1, "X", "", nil, 7)
	require.ErrorIs(t, err, mensagem.ErrGestorTelefone)

	g.On("Listar", ctx, int64(1)).Return([]mensagem_repo.GestorRow_t{{Telefone: "5511999990000"}}, nil)
	g.On("MarcarEnviada", ctx, mensagem_repo.GestorEnviadaRow_t{ClienteID: 1, Dia: "2026-10-26", Telefone: "5511999990000"}).Return(nil)
	require.NoError(t, svc.MarcarGestor(ctx, 1, "2026-10-26", "11999990000", 0))
	require.ErrorIs(t, svc.MarcarGestor(ctx, 1, "2026-10-26", "11977770000", 0), mensagem.ErrGestorNaoEncontr)
	require.ErrorIs(t, svc.MarcarGestor(ctx, 1, "2026-10-27", "11999990000", 0), mensagem.ErrDiaFuturo)
}

func ptr[T any](v T) *T { return &v }

func TestTextoGestorSoComAsPartesEscolhidas(t *testing.T) {
	regs := []diario.Registro_t{veic("AAA1", "ANA", "2026-10-24", 60, 10), veic("AAA1", "ANA", "2026-10-26", 70, 15)}
	fr := mensagem.MontarFrota("Caju", "2026-10-26", regs, []mensagem.Resumo_t{{Motorista: "ANA", Nota: f(50)}}, []premiacao.Premiacao_t{nota("ANA", 50)}, nil, false)

	txt := fr.TextoGestor("Roberto", []string{"nota", "motor_ocioso", "atencao"})
	require.Equal(t, "Bom dia, Roberto! Aqui está o resumo da frota Caju de 26/10 (comparado com 24/10):\n\n"+
		"⭐ Nota de premiação: 50,0 em outubro\n\n"+
		"📊 Indicadores da frota:\n⏸️ Motor Ligado Parado: 15,0% 🔸 a melhorar (5,0 pts de diferença)\n\n"+
		"🔸 Condutores que mais precisam de atenção:\n1. Ana: nota 50,0\n\n"+
		"Bom trabalho!", txt)

	// sem indicador escolhido não aparece o título dos indicadores; vazio = tudo
	so := fr.TextoGestor("", []string{"produtividade", "resumo"})
	require.NotContains(t, so, "📊")
	require.NotContains(t, so, "Condutores que mais precisam")
	require.Contains(t, so, "📈 A frota melhorou")
	require.Contains(t, fr.TextoGestor("", nil), "🦶 Pedal Crítico")
}

func TestGravarELerSecoes(t *testing.T) {
	g, err := mensagem.GravarSecoes([]string{"atencao", "nota"})
	require.NoError(t, err)
	require.Equal(t, "nota,atencao", g) // na ordem da mensagem
	require.Equal(t, []string{"nota", "atencao"}, mensagem.LerSecoes(g))

	todas := []string{}
	for _, s := range mensagem.SecoesGestor {
		todas = append(todas, s.Chave)
	}
	g, err = mensagem.GravarSecoes(todas)
	require.NoError(t, err)
	require.Equal(t, "", g) // todas = vazio (recebe também o que entrar depois)
	require.Equal(t, todas, mensagem.LerSecoes(""))

	_, err = mensagem.GravarSecoes([]string{"nota", "inventado"})
	require.ErrorIs(t, err, mensagem.ErrGestorSecao)
}

func TestSalvarGestorComPartesEscolhidas(t *testing.T) {
	ctx := context.Background()
	g := new(GestoresMock_t)
	svc := mensagem.NewMensagemCom(mensagem.Deps_t{Gestores: g, Agora: time.Now})
	g.On("Salvar", ctx, mensagem_repo.GestorRow_t{ClienteID: 1, Telefone: "5511999990000", Nome: "Roberto", Secoes: "nota,kml"}).Return(nil)
	_, err := svc.SalvarGestor(ctx, 1, "Roberto", "11999990000", []string{"kml", "nota"}, 0)
	require.NoError(t, err)
	_, err = svc.SalvarGestor(ctx, 1, "Roberto", "11999990000", []string{"xyz"}, 0)
	require.ErrorIs(t, err, mensagem.ErrGestorSecao)
}
