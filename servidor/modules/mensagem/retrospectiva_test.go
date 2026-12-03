package mensagem_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"analisefrota/modules/diario"
	"analisefrota/modules/mensagem"
	"analisefrota/modules/premiacao"
)

func premKm(mot string, v, km float64) premiacao.Premiacao_t {
	return premiacao.Premiacao_t{Motorista: mot, Nota: f(v), Km: f(km)}
}

func TestMontarRetrospectivaDoMes(t *testing.T) {
	var regs, mot []diario.Registro_t
	for _, d := range []string{"2026-11-02", "2026-11-03", "2026-11-04", "2026-11-05", "2026-11-06"} {
		r := veic("AAA1", "ANA SOUZA", d, 70, 15)
		r.FaixaVerde = f(80)
		regs, mot = append(regs, r), append(mot, r)
	}
	b := veic("BBB2", "BRUNO LIMA", "2026-11-10", 50, 15)
	regs, mot = append(regs, b), append(mot, b)
	for _, d := range []string{"2026-10-05", "2026-10-06"} {
		regs = append(regs, veic("AAA1", "ANA SOUZA", d, 70, 8))
	}
	regs = append(regs, diario.Registro_t{Placa: "CCC3", Dia: "2026-11-11", Rodou: false})
	prem := map[string][]premiacao.Premiacao_t{
		"2026-11": {premKm("ANA SOUZA", 85, 2500), premKm("BRUNO LIMA", 30, 500), premKm("CARLA DIAS", 60, 1800)},
		"2026-10": {premKm("ANA SOUZA", 70, 2000), premKm("CARLA DIAS", 65, 1900)},
		"2026-09": {premKm("ANA SOUZA", 60, 2000)},
	}
	r := mensagem.MontarRetrospectiva(" Caju ", "2026-11", regs, mot, prem)

	require.False(t, r.Fict)
	require.Equal(t, "Caju", r.Cliente)
	require.Equal(t, "Novembro", r.Mes)
	require.Equal(t, 2026, r.Ano)
	require.Equal(t, 2, r.Veiculos)
	require.Equal(t, 3000.0, r.Km)
	require.Equal(t, 2, r.Condutores)

	require.Equal(t, 58.3, r.Nota.Atual)
	require.Equal(t, 67.5, *r.Nota.Anterior)
	require.Equal(t, []mensagem.RetroPonto_t{{M: "Set", V: 60}, {M: "Out", V: 67.5}, {M: "Nov", V: 58.3}}, r.Nota.Serie)
	require.Equal(t, []int{1, 1, 1}, r.Distribuicao.V)

	require.Equal(t, 80.0, r.FaixaVerde.Valor)
	require.Nil(t, r.FaixaVerde.Anterior) // outubro sem faixa verde registrada
	require.Equal(t, 15.0, r.Mlp.Valor)
	require.Equal(t, 8.0, *r.Mlp.Anterior)
	require.Equal(t, 2.5, r.Consumo.KmlAtual)

	// todos os indicadores Gobrax: consumo e Faixa Verde primeiro, depois os percentuais da mensagem do dia
	require.Equal(t, "kml", r.Indicadores[0].Chave)
	require.Equal(t, " km/L", r.Indicadores[0].Unidade)
	require.Equal(t, 2.5, r.Indicadores[0].Valor)
	require.Equal(t, "faixa_verde", r.Indicadores[1].Chave)
	porChave := map[string]mensagem.RetroIndicador_t{}
	for _, i := range r.Indicadores {
		porChave[i.Chave] = i
	}
	require.Equal(t, 15.0, porChave["motor_ocioso"].Valor)
	require.Equal(t, 8.0, *porChave["motor_ocioso"].Anterior)
	require.True(t, porChave["motor_ocioso"].MenorMelhor)
	require.False(t, porChave["inicio_faixa_verde"].MenorMelhor)
	require.Equal(t, "Início de Faixa Verde", porChave["inicio_faixa_verde"].Rotulo)

	// pódio e destaques só com 1.500 km no mês: Bruno fica de fora
	require.Equal(t, []mensagem.RetroNome_t{{Nome: "Ana S.", Nota: 85}, {Nome: "Carla D.", Nota: 60}}, r.Top)
	require.Equal(t, &mensagem.RetroEvolucao_t{Nome: "Ana S.", De: 70, Para: 85}, r.Evolucao)
	require.Len(t, r.Destaques, 4)
	require.Equal(t, mensagem.RetroDestaque_t{K: "Mais quilômetros", V: 2500, D: 0, Suf: " km", Nome: "Ana S."}, r.Destaques[3])

	// o indicador que mais piorou: motor ligado parado (8% → 15%), Ana concentra mais de 80%
	require.Equal(t, "Motor Ligado Parado", r.Atencao.Indicador)
	require.True(t, r.Atencao.MenorMelhor)
	require.Equal(t, 1, r.Atencao.Condutores)
	require.Equal(t, 23.0, r.Atencao.Escala)
}

func TestMontarRetrospectivaSemFrotaNoMes(t *testing.T) {
	r := mensagem.MontarRetrospectiva("Caju", "2026-11", nil, nil, nil)
	require.Equal(t, 0, r.Veiculos)
	require.Nil(t, r.Nota)
	require.Empty(t, r.Top)
}

func TestPeriodoRetro(t *testing.T) {
	casos := []struct {
		ref, tipo, ini, fim, ant string
		meses                    int
	}{
		{"2026-11", mensal, "2026-11-01", "2026-11-30", "2026-10", 1},
		{"2026-01", mensal, "2026-01-01", "2026-01-31", "2025-12", 1},
		{"2026-T3", trimestral, "2026-07-01", "2026-09-30", "2026-T2", 3},
		{"2026-T1", trimestral, "2026-01-01", "2026-03-31", "2025-T4", 3},
		{"2026-S2", semestral, "2026-07-01", "2026-12-31", "2026-S1", 6},
		{"2026-S1", semestral, "2026-01-01", "2026-06-30", "2025-S2", 6},
		{"2025", anual, "2025-01-01", "2025-12-31", "2024", 12},
	}
	for _, c := range casos {
		p, ok := mensagem.PeriodoRetro(c.ref)
		require.True(t, ok, c.ref)
		require.Equal(t, c.ref, p.Ref)
		require.Equal(t, c.tipo, p.Tipo, c.ref)
		require.Equal(t, c.ini, p.Ini, c.ref)
		require.Equal(t, c.fim, p.Fim, c.ref)
		require.Len(t, p.Meses, c.meses, c.ref)
		require.Equal(t, c.ant, p.Anterior().Ref, c.ref)
	}
	for _, ref := range []string{"", "2026-13", "2026-T5", "2026-S3", "26", "2026-11-01", "nov"} {
		_, ok := mensagem.PeriodoRetro(ref)
		require.False(t, ok, ref)
	}
	p, _ := mensagem.PeriodoRetro("2026-S2")
	require.False(t, p.Fechado("2026-12-02"))
	require.True(t, p.Fechado("2027-01-01"))
}

const (
	mensal     = mensagem.RetroMensal
	trimestral = mensagem.RetroTrimestral
	semestral  = mensagem.RetroSemestral
	anual      = mensagem.RetroAnual
)

func TestMontarRetrospectivaDoTrimestre(t *testing.T) {
	var regs, mot []diario.Registro_t
	// 3º trimestre: Ana roda em julho, agosto e setembro; no 2º trimestre só em junho
	for _, d := range []string{"2026-07-02", "2026-08-03", "2026-09-04"} {
		r := veic("AAA1", "ANA SOUZA", d, 70, 10)
		regs, mot = append(regs, r), append(mot, r)
	}
	regs = append(regs, veic("AAA1", "ANA SOUZA", "2026-06-10", 70, 20))
	prem := map[string][]premiacao.Premiacao_t{
		"2026-07": {premKm("ANA SOUZA", 80, 2000), premKm("CARLA DIAS", 50, 1000)},
		"2026-08": {premKm("ANA SOUZA", 90, 2000)},
		"2026-09": {premKm("ANA SOUZA", 70, 2000)},
		"2026-06": {premKm("ANA SOUZA", 60, 2000)},
	}
	r := mensagem.MontarRetrospectiva("Caju", "2026-T3", regs, mot, prem)
	require.Equal(t, "2026-T3", r.MesRef)
	require.Equal(t, "3º trimestre", r.Mes)
	require.Equal(t, "trimestral", r.Tipo)
	require.Equal(t, "trimestre", r.Periodo)
	require.Equal(t, "3º trimestre de 2026", r.Rotulo)
	require.Equal(t, "do", r.Prep)
	require.Equal(t, 1, r.Veiculos)
	// nota de cada condutor = média dos meses (Ana 80, Carla 50); frota = média dos condutores
	require.Equal(t, 65.0, r.Nota.Atual)
	require.Equal(t, 60.0, *r.Nota.Anterior)
	require.Equal(t, []mensagem.RetroPonto_t{{M: "Jul", V: 65}, {M: "Ago", V: 90}, {M: "Set", V: 70}}, r.Nota.Serie)
	// pódio exige 1.500 km × 3 meses: Ana (6.000 km) entra, Carla (1.000) não
	require.Equal(t, []mensagem.RetroNome_t{{Nome: "Ana S.", Nota: 80}}, r.Top)
	require.Equal(t, &mensagem.RetroEvolucao_t{Nome: "Ana S.", De: 60, Para: 80}, r.Evolucao)
	require.Equal(t, 10.0, r.Mlp.Valor)
	require.Equal(t, 20.0, *r.Mlp.Anterior)
	// km do diário no trimestre (3 × 500) fica abaixo do mínimo: sem destaques
	require.Empty(t, r.Destaques)
}

func TestMontarRetrospectivaDoAno(t *testing.T) {
	r := mensagem.MontarRetrospectiva("Caju", "2025", []diario.Registro_t{veic("AAA1", "ANA SOUZA", "2025-03-02", 100, 5)}, nil, nil)
	require.Equal(t, "2025", r.Mes)
	require.Equal(t, "ano", r.Periodo)
	require.Equal(t, "2025", r.Rotulo)
	require.Equal(t, "de", r.Prep)
	require.Equal(t, 500.0, r.Km)
}
