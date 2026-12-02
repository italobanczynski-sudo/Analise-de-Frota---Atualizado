package mensagem

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"analisefrota/common/utils"
	"analisefrota/modules/diario"
)

// Frequências do resumo do gestor: cada gestor escolhe uma ou mais. O resumo é sempre do último período completo
// até o dia de referência (ontem, na rodada do robô): o dia, a semana de segunda a domingo ou o mês. Como o envio é
// marcado por período, o semanal sai na segunda e o mensal no dia 1º; se o robô não rodar nesse dia, sai no próximo.
const (
	Diario  = "diario"
	Semanal = "semanal"
	Mensal  = "mensal"
)

// Frequencias: as opções, na ordem da tela
var Frequencias = []string{Diario, Semanal, Mensal}

var (
	ErrGestorFrequencia = errors.New("frequência do resumo do gestor desconhecida: use diario, semanal ou mensal")
)

// Periodo_t é o trecho que o resumo cobre e o trecho anterior com que ele é comparado (dias AAAA-MM-DD)
type Periodo_t struct {
	Tipo   string `json:"tipo"`
	Ini    string `json:"ini"`
	Fim    string `json:"fim"`
	AntIni string `json:"ant_ini"`
	AntFim string `json:"ant_fim"`
	Rotulo string `json:"rotulo"` // "01/12", "24/11 a 30/11", "novembro de 2026"
}

// PeriodoGestor: o último período completo do tipo até o dia de referência. No diário, a comparação procura o
// último dia em que a frota rodou nos DiasComparacao anteriores.
func PeriodoGestor(tipo, dia string) (Periodo_t, error) {
	d, err := time.Parse(utils.LayoutDia, dia)
	if err != nil {
		return Periodo_t{}, ErrDiaFuturo
	}
	f := func(t time.Time) string { return t.Format(utils.LayoutDia) }
	switch tipo {
	case "", Diario:
		return Periodo_t{Tipo: Diario, Ini: dia, Fim: dia, AntIni: utils.SomarDias(dia, -DiasComparacao), AntFim: utils.SomarDias(dia, -1), Rotulo: dataBR(dia)}, nil
	case Semanal:
		fim := d.AddDate(0, 0, -int(d.Weekday())) // domingo (Weekday 0) até o dia
		ini := fim.AddDate(0, 0, -6)
		return Periodo_t{Tipo: Semanal, Ini: f(ini), Fim: f(fim), AntIni: f(ini.AddDate(0, 0, -7)), AntFim: f(ini.AddDate(0, 0, -1)),
			Rotulo: dataBR(f(ini)) + " a " + dataBR(f(fim))}, nil
	case Mensal:
		primeiro := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
		if d.AddDate(0, 0, 1).Month() != d.Month() { // o dia é o último do mês: o mês já está completo
			primeiro = primeiro.AddDate(0, 1, 0)
		}
		ini, fim := primeiro.AddDate(0, -1, 0), primeiro.AddDate(0, 0, -1)
		return Periodo_t{Tipo: Mensal, Ini: f(ini), Fim: f(fim), AntIni: f(ini.AddDate(0, -1, 0)), AntFim: f(ini.AddDate(0, 0, -1)),
			Rotulo: nomeMes(f(ini)[:7]) + " de " + f(ini)[:4]}, nil
	}
	return Periodo_t{}, ErrGestorFrequencia
}

// LerFrequencias: as frequências gravadas ("diario,mensal"), na ordem de Frequencias; vazio = diário
func LerFrequencias(gravado string) []string {
	quer := map[string]bool{}
	for _, s := range strings.Split(gravado, ",") {
		quer[strings.TrimSpace(s)] = true
	}
	out := []string{}
	for _, f := range Frequencias {
		if quer[f] {
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return []string{Diario}
	}
	return out
}

// GravarFrequencias confere e devolve o que vai para o banco; nenhuma = diário
func GravarFrequencias(l []string) (string, error) {
	ok := map[string]bool{}
	for _, f := range Frequencias {
		ok[f] = true
	}
	for _, f := range l {
		if !ok[f] {
			return "", fmt.Errorf("%w (%q)", ErrGestorFrequencia, f)
		}
	}
	lido := LerFrequencias(strings.Join(l, ","))
	return strings.Join(lido, ","), nil
}

func temFrequencia(gravado, tipo string) bool {
	for _, f := range LerFrequencias(gravado) {
		if f == tipo {
			return true
		}
	}
	return false
}

// MontarResumosPeriodo: a análise de cada condutor que rodou no período, contra o período anterior (no diário, a
// mesma de MontarResumos). Serve à lista de atenção do gestor: a nota do mês e o indicador que mais piorou.
func MontarResumosPeriodo(p Periodo_t, regs []diario.Registro_t, notas map[string]Nota_t) []Resumo_t {
	if p.Tipo == Diario {
		return MontarResumos(p.Fim, regs, notas)
	}
	hoje, antes, nomeDe := map[string][]diario.Registro_t{}, map[string][]diario.Registro_t{}, map[string]string{}
	for _, r := range regs {
		k := ChaveMotorista(r.Motorista)
		if k == "" || !r.Rodou {
			continue
		}
		switch {
		case r.Dia >= p.Ini && r.Dia <= p.Fim:
			if r.Dia >= nomeDe[k+"|dia"] {
				nomeDe[k], nomeDe[k+"|dia"] = strings.Join(strings.Fields(r.Motorista), " "), r.Dia
			}
			hoje[k] = append(hoje[k], r)
		case r.Dia >= p.AntIni && r.Dia <= p.AntFim:
			antes[k] = append(antes[k], r)
		}
	}
	chaves := make([]string, 0, len(hoje))
	for k := range hoje {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	out := make([]Resumo_t, 0, len(chaves))
	for _, k := range chaves {
		out = append(out, montar(nomeDe[k], p.Fim, hoje[k], antes[k], notas[k]))
	}
	return out
}

// textos que mudam com o tipo do período
func (p Periodo_t) titulo(cliente string) string {
	switch p.Tipo {
	case Semanal:
		return "resumo semanal da frota " + cliente + ", de " + p.Rotulo
	case Mensal:
		return "resumo de " + p.Rotulo + " da frota " + cliente
	}
	return "resumo da frota " + cliente + " de " + p.Rotulo
}

func (p Periodo_t) comparado(anterior string) string {
	if anterior == "" {
		return ""
	}
	switch p.Tipo {
	case Semanal:
		return " (comparado com a semana de " + dataBR(p.AntIni) + " a " + dataBR(p.AntFim) + ")"
	case Mensal:
		return " (comparado com " + nomeMes(p.AntIni[:7]) + ")"
	}
	return comparadoCom(anterior)
}

// noPeriodo: "no dia", "na semana", "no mês"
func (p Periodo_t) noPeriodo() string {
	switch p.Tipo {
	case Semanal:
		return "na semana"
	case Mensal:
		return "no mês"
	}
	return "no dia"
}

// refAnterior: como o texto chama o período anterior ("no dia 30/11", "na semana anterior", "em outubro")
func (p Periodo_t) refAnterior(anterior string) string {
	switch p.Tipo {
	case Semanal:
		return "na semana anterior"
	case Mensal:
		return "em " + nomeMes(p.AntIni[:7])
	}
	return "no dia " + dataBR(anterior)
}

// umAnterior: "um dia anterior", "uma semana anterior", "um mês anterior"
func (p Periodo_t) umAnterior() string {
	switch p.Tipo {
	case Semanal:
		return "uma semana anterior"
	case Mensal:
		return "um mês anterior"
	}
	return "um dia anterior"
}
