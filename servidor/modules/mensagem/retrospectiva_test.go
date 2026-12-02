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
