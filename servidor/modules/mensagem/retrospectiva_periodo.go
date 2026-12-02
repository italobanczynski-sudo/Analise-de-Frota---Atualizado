package mensagem

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"analisefrota/common/utils"
	"analisefrota/modules/premiacao"
)

// Período da retrospectiva, escrito como:
//   - mensal:     2026-11
//   - trimestral: 2026-T3 (T1 a T4)
//   - semestral:  2026-S2 (S1 ou S2)
//   - anual:      2026
//
// Tudo é comparado com o período anterior do mesmo tamanho (o 3º trimestre com o 2º, 2026 com 2025...).
const (
	RetroMensal     = "mensal"
	RetroTrimestral = "trimestral"
	RetroSemestral  = "semestral"
	RetroAnual      = "anual"
)

// PeriodoRetro_t: os meses (AAAA-MM, em ordem) e os dias de um período da retrospectiva
type PeriodoRetro_t struct {
	Ref   string
	Tipo  string
	Ano   int
	Meses []string
	Ini   string // AAAA-MM-DD
	Fim   string
}

var formatoPeriodo = regexp.MustCompile(`^(\d{4})(?:-(0[1-9]|1[0-2])|-T([1-4])|-S([12]))?$`)

// PeriodoRetro lê a referência do período (2026-11, 2026-T3, 2026-S2 ou 2026)
func PeriodoRetro(ref string) (PeriodoRetro_t, bool) {
	m := formatoPeriodo.FindStringSubmatch(ref)
	if m == nil {
		return PeriodoRetro_t{}, false
	}
	ano, _ := strconv.Atoi(m[1])
	switch {
	case m[2] != "":
		mes, _ := strconv.Atoi(m[2])
		return periodoDe(RetroMensal, ano, mes), true
	case m[3] != "":
		t, _ := strconv.Atoi(m[3])
		return periodoDe(RetroTrimestral, ano, (t-1)*3+1), true
	case m[4] != "":
		s, _ := strconv.Atoi(m[4])
		return periodoDe(RetroSemestral, ano, (s-1)*6+1), true
	}
	return periodoDe(RetroAnual, ano, 1), true
}

func tamanhoRetro(tipo string) int {
	switch tipo {
	case RetroTrimestral:
		return 3
	case RetroSemestral:
		return 6
	case RetroAnual:
		return 12
	}
	return 1
}

// periodoDe monta o período do tipo que começa no mês (ano, primeiro)
func periodoDe(tipo string, ano, primeiro int) PeriodoRetro_t {
	ini := time.Date(ano, time.Month(primeiro), 1, 0, 0, 0, 0, time.UTC)
	n := tamanhoRetro(tipo)
	p := PeriodoRetro_t{Tipo: tipo, Ano: ini.Year()}
	for i := 0; i < n; i++ {
		p.Meses = append(p.Meses, ini.AddDate(0, i, 0).Format("2006-01"))
	}
	p.Ini, p.Fim = ini.Format(utils.LayoutDia), ini.AddDate(0, n, -1).Format(utils.LayoutDia)
	m := int(ini.Month())
	switch tipo {
	case RetroMensal:
		p.Ref = p.Meses[0]
	case RetroTrimestral:
		p.Ref = fmt.Sprintf("%d-T%d", p.Ano, (m-1)/3+1)
	case RetroSemestral:
		p.Ref = fmt.Sprintf("%d-S%d", p.Ano, (m-1)/6+1)
	default:
		p.Ref = strconv.Itoa(p.Ano)
	}
	return p
}

// Anterior: o período do mesmo tamanho logo antes
func (p PeriodoRetro_t) Anterior() PeriodoRetro_t {
	t, _ := time.Parse("2006-01", p.Meses[0])
	t = t.AddDate(0, -len(p.Meses), 0)
	return periodoDe(p.Tipo, t.Year(), int(t.Month()))
}

// Fechado: o último dia do período já passou (hoje: AAAA-MM-DD)
func (p PeriodoRetro_t) Fechado(hoje string) bool { return p.Fim < hoje }

// Ultimo: o último mês do período
func (p PeriodoRetro_t) Ultimo() string { return p.Meses[len(p.Meses)-1] }

// textos da tela animada: "Novembro" / "3º trimestre" / "2º semestre" / "2026", a palavra do período ("mês",
// "trimestre"...), o rótulo ("novembro de 2026", "3º trimestre de 2026", "2026"), a preposição e o nome curto
func (p PeriodoRetro_t) textos() (titulo, palavra, rotulo, prep, curto string) {
	ano := strconv.Itoa(p.Ano)
	switch p.Tipo {
	case RetroTrimestral:
		n := p.Ref[len(p.Ref)-1:]
		return n + "º trimestre", "trimestre", n + "º trimestre de " + ano, "do", n + "º tri"
	case RetroSemestral:
		n := p.Ref[len(p.Ref)-1:]
		return n + "º semestre", "semestre", n + "º semestre de " + ano, "do", n + "º sem"
	case RetroAnual:
		return ano, "ano", ano, "de", ano
	}
	nm := nomeMes(p.Meses[0])
	return maiuscula(nm), "mês", nm + " de " + ano, "de", nm
}

// notasPeriodo junta a premiação dos meses: a nota de cada condutor é a média das notas dele nos meses e o km é a
// soma (num mês só, é a própria lista)
func notasPeriodo(prem map[string][]premiacao.Premiacao_t, meses []string) []premiacao.Premiacao_t {
	if len(meses) == 1 {
		return prem[meses[0]]
	}
	type acc_t struct {
		nome  string
		soma  float64
		n     int
		km    float64
		temKm bool
	}
	por := map[string]*acc_t{}
	ordem := []string{}
	for _, mm := range meses {
		for _, p := range prem[mm] {
			k := ChaveMotorista(p.Motorista)
			if k == "" {
				continue
			}
			a := por[k]
			if a == nil {
				a = &acc_t{}
				por[k] = a
				ordem = append(ordem, k)
			}
			a.nome = p.Motorista // o nome do mês mais recente
			if p.Nota != nil && *p.Nota >= 0 && *p.Nota <= 100 {
				a.soma += *p.Nota
				a.n++
			}
			if p.Km != nil {
				a.km += *p.Km
				a.temKm = true
			}
		}
	}
	out := make([]premiacao.Premiacao_t, 0, len(ordem))
	for _, k := range ordem {
		a := por[k]
		p := premiacao.Premiacao_t{Motorista: a.nome}
		if a.n > 0 {
			v := a.soma / float64(a.n)
			p.Nota = &v
		}
		if a.temKm {
			km := a.km
			p.Km = &km
		}
		out = append(out, p)
	}
	return out
}

// mesesSerieRetro: os meses da evolução da nota — no mensal, os MesesSerieRetro até o mês; nos outros, os do período
func mesesSerieRetro(p PeriodoRetro_t) []string {
	if p.Tipo != RetroMensal {
		return p.Meses
	}
	out := []string{}
	mm := p.Meses[0]
	for i := 0; i < MesesSerieRetro; i++ {
		out = append([]string{mm}, out...)
		mm = MesAnterior(mm)
	}
	return out
}

// mesesPremRetro: todos os meses de premiação que a retrospectiva lê (série, período e período anterior)
func mesesPremRetro(p PeriodoRetro_t) []string {
	vistos := map[string]bool{}
	out := []string{}
	for _, l := range [][]string{mesesSerieRetro(p), p.Meses, p.Anterior().Meses} {
		for _, m := range l {
			if !vistos[m] {
				vistos[m] = true
				out = append(out, m)
			}
		}
	}
	return out
}
