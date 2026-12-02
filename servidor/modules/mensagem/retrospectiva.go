package mensagem

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"

	"analisefrota/common/utils"
	"analisefrota/modules/diario"
	"analisefrota/modules/premiacao"
)

// Retrospectiva do mês (estilo "Wrapped"): os números de um mês fechado da frota, no formato que a tela animada
// (painel-v2/src/retrospectiva.html) lê. Só entra o que a plataforma tem: km, veículos e indicadores do diário por
// veículo, o dia a dia de cada motorista (registros_motoristas) e a nota da premiação de cada mês. Não há meta por
// grupo de bonificação nem agrupamento por rota na plataforma, então tudo é comparado com o mês anterior; a meta de
// motor ligado parado e o preço do diesel são as regras do painel e entram pelo painel. Tela sem dado fica de fora.

// KmMinRetro: km mínimo no mês para o condutor entrar no pódio, nos destaques e na maior evolução
const KmMinRetro = 1500

// MesesSerieRetro: quantos meses (até o da retrospectiva) entram na evolução da nota
const MesesSerieRetro = 6

// Faixas da Nota Gobrax (as do painel): Bom a partir de 70, Atenção de 40 a 69, Crítico abaixo de 40
var (
	cortesRetro  = []float64{70, 40}
	rotulosRetro = []string{"Bom", "Atenção", "Crítico"}
)

var ErrMesRetro = errors.New("a retrospectiva é de um mês que já terminou: escolha um mês anterior ao atual")

type Retrospectiva_t struct {
	Fict         bool              `json:"fict"`
	Cliente      string            `json:"cliente"`
	MesRef       string            `json:"mes_ref"` // AAAA-MM
	Mes          string            `json:"mes"`     // "Novembro"
	Ano          int               `json:"ano"`
	Veiculos     int               `json:"veiculos"`   // veículos que rodaram no mês
	Condutores   int               `json:"condutores"` // condutores que rodaram no mês (sem desligados)
	Km           float64           `json:"km"`
	Nota         *RetroNota_t      `json:"nota"`
	FaixaVerde   *RetroInd_t       `json:"faixaVerde"`
	Consumo      *RetroConsumo_t   `json:"consumo"`
	Mlp          *RetroInd_t       `json:"mlp"` // motor ligado parado
	Embalo       *RetroInd_t       `json:"embalo"`
	Distribuicao *RetroDist_t      `json:"distribuicao"`
	Top          []RetroNome_t     `json:"top"`
	Destaques    []RetroDestaque_t `json:"destaques"`
	Evolucao     *RetroEvolucao_t  `json:"evolucao"`
	Atencao      *RetroAtencao_t   `json:"atencao"`
}

type RetroNota_t struct {
	Atual    float64        `json:"atual"`
	Anterior *float64       `json:"anterior"`
	Serie    []RetroPonto_t `json:"serie"` // meses com nota, do mais antigo ao do relatório
}

type RetroPonto_t struct {
	M string  `json:"m"` // "Nov"
	V float64 `json:"v"`
}

type RetroInd_t struct {
	Valor    float64  `json:"valor"`
	Anterior *float64 `json:"anterior"`
}

type RetroConsumo_t struct {
	KmlAtual    float64  `json:"kmlAtual"`
	KmlAnterior *float64 `json:"kmlAnterior"`
}

type RetroDist_t struct {
	Cortes  []float64 `json:"cortes"`
	Rotulos []string  `json:"rotulos"`
	V       []int     `json:"v"`
}

type RetroNome_t struct {
	Nome string  `json:"nome"`
	Nota float64 `json:"nota"`
}

type RetroDestaque_t struct {
	K    string  `json:"k"`
	V    float64 `json:"v"`
	D    int     `json:"d"`
	Suf  string  `json:"suf"`
	Nome string  `json:"nome"`
}

type RetroEvolucao_t struct {
	Nome string  `json:"nome"`
	De   float64 `json:"de"`
	Para float64 `json:"para"`
}

// RetroAtencao_t é o indicador da frota que mais piorou contra o mês anterior
type RetroAtencao_t struct {
	Indicador   string  `json:"indicador"`
	Valor       float64 `json:"valor"`
	Anterior    float64 `json:"anterior"`
	MenorMelhor bool    `json:"menorMelhor"`
	Escala      float64 `json:"escala"`
	Condutores  int     `json:"condutores"` // quantos concentram Pct% do indicador (só nos que quanto menor, melhor)
	Pct         int     `json:"pct"`
}

var faixaVerde = indicador_t{chave: "faixa_verde", rotulo: "Faixa Verde", unidade: "%", casas: 1, estavel: 1, melhor: 1,
	valor: func(r diario.Registro_t) *float64 { return r.FaixaVerde }, peso: horas}

// indicador: o percentual da chave (sempre uma das conhecidas)
func indicador(chave string) indicador_t {
	i, ok := indicadorPorChave(chave)
	if !ok {
		panic("indicador desconhecido: " + chave)
	}
	return i
}

// Retrospectiva monta a retrospectiva de um mês fechado (AAAA-MM; vazio = o mês passado)
func (m *mensagem_t) Retrospectiva(ctx context.Context, clienteID int64, cliente, mes string) (Retrospectiva_t, error) {
	atual := utils.DiaBR(m.d.Agora())[:7]
	if mes == "" {
		mes = MesAnterior(atual)
	}
	ini, fim, ok := limitesMes(mes)
	if !ok || mes >= atual {
		return Retrospectiva_t{}, ErrMesRetro
	}
	antIni, _, _ := limitesMes(MesAnterior(mes))
	veic, err := m.d.Diario.Listar(ctx, clienteID, antIni, fim)
	if err != nil {
		return Retrospectiva_t{}, err
	}
	mot, err := m.registrosMotoristas(ctx, clienteID, ini, fim)
	if err != nil {
		return Retrospectiva_t{}, err
	}
	desligados, err := m.desligados(ctx, clienteID)
	if err != nil {
		return Retrospectiva_t{}, err
	}
	ativos := mot[:0:0]
	for _, r := range mot {
		if !desligados[ChaveMotorista(r.Motorista)] {
			ativos = append(ativos, r)
		}
	}
	prem := map[string][]premiacao.Premiacao_t{}
	mm := mes
	for i := 0; i < MesesSerieRetro; i++ {
		l, err := m.premiacaoAtiva(ctx, clienteID, mm, desligados)
		if err != nil {
			return Retrospectiva_t{}, err
		}
		prem[mm] = l
		mm = MesAnterior(mm)
	}
	return MontarRetrospectiva(cliente, mes, veic, ativos, prem), nil
}

// limitesMes: primeiro e último dia do mês AAAA-MM
func limitesMes(mes string) (string, string, bool) {
	d, err := time.Parse("2006-01", mes)
	if err != nil {
		return "", "", false
	}
	return d.Format(utils.LayoutDia), d.AddDate(0, 1, -1).Format(utils.LayoutDia), true
}

// MontarRetrospectiva: veic são as linhas por veículo do mês e do mês anterior; mot, as linhas por motorista do mês
// (já sem desligados); prem, a premiação de cada mês (AAAA-MM, já sem desligados), do mês do relatório para trás
func MontarRetrospectiva(cliente, mes string, veic, mot []diario.Registro_t, prem map[string][]premiacao.Premiacao_t) Retrospectiva_t {
	ini, fim, _ := limitesMes(mes)
	antIni, antFim, _ := limitesMes(MesAnterior(mes))
	ano := 0
	if t, err := time.Parse("2006-01", mes); err == nil {
		ano = t.Year()
	}
	r := Retrospectiva_t{Cliente: strings.TrimSpace(cliente), MesRef: mes, Mes: maiuscula(nomeMes(mes)), Ano: ano, Top: []RetroNome_t{}, Destaques: []RetroDestaque_t{}}

	var hoje, antes []diario.Registro_t
	for _, x := range veic {
		if !x.Rodou {
			continue
		}
		if x.Dia >= ini && x.Dia <= fim {
			hoje = append(hoje, x)
		} else if x.Dia >= antIni && x.Dia <= antFim {
			antes = append(antes, x)
		}
	}
	placas := map[string]bool{}
	for _, x := range hoje {
		placas[x.Placa] = true
	}
	r.Veiculos = len(placas)
	if k := soma(hoje, km); k != nil {
		r.Km = math.Round(*k)
	}
	if r.Veiculos == 0 {
		return r
	}

	// nota da premiação: média simples, a série dos meses com nota
	if n := mediaNotas(prem[mes]); n != nil {
		r.Nota = &RetroNota_t{Atual: arred1(*n), Anterior: arred1p(mediaNotas(prem[MesAnterior(mes)])), Serie: []RetroPonto_t{}}
		meses := []string{}
		mm := mes
		for i := 0; i < MesesSerieRetro; i++ {
			meses = append([]string{mm}, meses...)
			mm = MesAnterior(mm)
		}
		for _, m := range meses {
			if v := mediaNotas(prem[m]); v != nil {
				r.Nota.Serie = append(r.Nota.Serie, RetroPonto_t{M: maiuscula(nomeMes(m))[:3], V: arred1(*v)})
			}
		}
	}

	ind := func(i indicador_t) *RetroInd_t {
		v := agregar(hoje, i)
		if v == nil {
			return nil
		}
		return &RetroInd_t{Valor: *v, Anterior: agregar(antes, i)}
	}
	r.FaixaVerde = ind(faixaVerde)
	r.Mlp = ind(indicador("motor_ocioso"))
	r.Embalo = ind(indicador("embalo"))
	if v := agregar(hoje, kml); v != nil {
		r.Consumo = &RetroConsumo_t{KmlAtual: *v, KmlAnterior: agregar(antes, kml)}
	}

	// distribuição das notas do mês nas faixas da Nota Gobrax
	dist := []int{0, 0, 0}
	tem := false
	for _, p := range prem[mes] {
		if p.Nota == nil || *p.Nota < 0 || *p.Nota > 100 {
			continue
		}
		tem = true
		switch {
		case *p.Nota >= cortesRetro[0]:
			dist[0]++
		case *p.Nota >= cortesRetro[1]:
			dist[1]++
		default:
			dist[2]++
		}
	}
	if tem {
		r.Distribuicao = &RetroDist_t{Cortes: cortesRetro, Rotulos: rotulosRetro, V: dist}
	}

	// cada condutor no mês (linhas por motorista)
	conds := condutoresRetro(mot)
	r.Condutores = len(conds)
	kmDe := map[string]float64{}
	for k, c := range conds {
		kmDe[k] = c.km
	}

	// pódio: maior nota do mês entre quem rodou o mínimo (km da premiação; sem ele, o do diário)
	kmPrem := func(p premiacao.Premiacao_t) float64 {
		if p.Km != nil {
			return *p.Km
		}
		return kmDe[ChaveMotorista(p.Motorista)]
	}
	top := []premiacao.Premiacao_t{}
	for _, p := range prem[mes] {
		if p.Nota != nil && *p.Nota >= 0 && *p.Nota <= 100 && kmPrem(p) >= KmMinRetro {
			top = append(top, p)
		}
	}
	sort.SliceStable(top, func(i, j int) bool {
		if *top[i].Nota != *top[j].Nota {
			return *top[i].Nota > *top[j].Nota
		}
		return ChaveMotorista(top[i].Motorista) < ChaveMotorista(top[j].Motorista)
	})
	for i, p := range top {
		if i == 5 {
			break
		}
		r.Top = append(r.Top, RetroNome_t{Nome: abreviarNome(p.Motorista), Nota: arred1(*p.Nota)})
	}

	// maior evolução: quem mais subiu a nota contra o mês anterior
	antDe := map[string]float64{}
	for _, p := range prem[MesAnterior(mes)] {
		if p.Nota != nil && *p.Nota >= 0 && *p.Nota <= 100 {
			antDe[ChaveMotorista(p.Motorista)] = *p.Nota
		}
	}
	var melhor *RetroEvolucao_t
	melhorGanho := 0.0
	for _, p := range top {
		de, ok := antDe[ChaveMotorista(p.Motorista)]
		if g := *p.Nota - de; ok && g > melhorGanho {
			melhorGanho = g
			melhor = &RetroEvolucao_t{Nome: abreviarNome(p.Motorista), De: arred1(de), Para: arred1(*p.Nota)}
		}
	}
	r.Evolucao = melhor

	r.Destaques = destaquesRetro(conds)
	r.Atencao = atencaoRetro(hoje, antes, mot)
	return r
}

type condRetro_t struct {
	nome           string
	km             float64
	regs           []diario.Registro_t
	kml, fv, ocios *float64
}

func condutoresRetro(mot []diario.Registro_t) map[string]*condRetro_t {
	out := map[string]*condRetro_t{}
	ult := map[string]string{}
	for _, x := range mot {
		k := ChaveMotorista(x.Motorista)
		if k == "" || !x.Rodou {
			continue
		}
		c := out[k]
		if c == nil {
			c = &condRetro_t{}
			out[k] = c
		}
		if x.Dia >= ult[k] {
			c.nome, ult[k] = strings.Join(strings.Fields(x.Motorista), " "), x.Dia
		}
		c.regs = append(c.regs, x)
	}
	for _, c := range out {
		if k := soma(c.regs, km); k != nil {
			c.km = *k
		}
		c.kml = agregar(c.regs, kml)
		c.fv = agregar(c.regs, faixaVerde)
		c.ocios = agregar(c.regs, indicador("motor_ocioso"))
	}
	return out
}

// destaquesRetro: mais econômico, melhor Faixa Verde, menos motor parado e mais quilômetros, entre quem rodou o mínimo
func destaquesRetro(conds map[string]*condRetro_t) []RetroDestaque_t {
	chaves := make([]string, 0, len(conds))
	for k, c := range conds {
		if c.km >= KmMinRetro {
			chaves = append(chaves, k)
		}
	}
	sort.Strings(chaves)
	escolher := func(v func(*condRetro_t) *float64, maior bool) (*condRetro_t, float64) {
		var best *condRetro_t
		bv := 0.0
		for _, k := range chaves {
			c := conds[k]
			x := v(c)
			if x == nil {
				continue
			}
			if best == nil || (maior && *x > bv) || (!maior && *x < bv) {
				best, bv = c, *x
			}
		}
		return best, bv
	}
	out := []RetroDestaque_t{}
	if c, v := escolher(func(c *condRetro_t) *float64 { return c.kml }, true); c != nil {
		out = append(out, RetroDestaque_t{K: "Mais econômico", V: v, D: 2, Suf: " km/l", Nome: abreviarNome(c.nome)})
	}
	if c, v := escolher(func(c *condRetro_t) *float64 { return c.fv }, true); c != nil {
		out = append(out, RetroDestaque_t{K: "Melhor Faixa Verde", V: v, D: 1, Suf: "%", Nome: abreviarNome(c.nome)})
	}
	if c, v := escolher(func(c *condRetro_t) *float64 { return c.ocios }, false); c != nil {
		out = append(out, RetroDestaque_t{K: "Menos motor parado", V: v, D: 1, Suf: "%", Nome: abreviarNome(c.nome)})
	}
	if c, v := escolher(func(c *condRetro_t) *float64 { x := c.km; return &x }, true); c != nil {
		out = append(out, RetroDestaque_t{K: "Mais quilômetros", V: math.Round(v), D: 0, Suf: " km", Nome: abreviarNome(c.nome)})
	}
	return out
}

// atencaoRetro: o indicador da frota que mais piorou contra o mês anterior e, se quanto menor melhor, quantos
// condutores concentram 80% dele (valor × base de tempo de cada um)
func atencaoRetro(hoje, antes, mot []diario.Registro_t) *RetroAtencao_t {
	comps := []comparacao_t{}
	for _, i := range indicadores {
		comps = append(comps, comparacao_t{i, agregar(hoje, i), agregar(antes, i)})
	}
	p := piorIndicador(comps)
	if p == nil {
		return nil
	}
	a := &RetroAtencao_t{Indicador: p.ind.rotulo, Valor: *p.hoje, Anterior: *p.media, MenorMelhor: p.ind.melhor < 0, Pct: 80}
	a.Escala = math.Max(4, math.Ceil(math.Max(a.Valor, a.Anterior)*1.5))
	if a.Escala > 100 {
		a.Escala = 100
	}
	if a.MenorMelhor {
		pesos := map[string]float64{}
		for _, x := range mot {
			k := ChaveMotorista(x.Motorista)
			v, b := p.ind.valor(x), p.ind.peso(x)
			if k == "" || !x.Rodou || v == nil || b == nil {
				continue
			}
			pesos[k] += *v * *b
		}
		l := []float64{}
		total := 0.0
		for _, w := range pesos {
			if w > 0 {
				l = append(l, w)
				total += w
			}
		}
		sort.Sort(sort.Reverse(sort.Float64Slice(l)))
		acum := 0.0
		for i, w := range l {
			acum += w
			if acum >= 0.8*total {
				a.Condutores = i + 1
				break
			}
		}
	}
	return a
}

// abreviarNome: primeiro nome e a inicial do último ("MARCOS DA SILVA TAVARES" vira "Marcos T.")
func abreviarNome(nome string) string {
	p := strings.Fields(nome)
	if len(p) == 0 {
		return "Condutor"
	}
	primeiro := maiuscula(strings.ToLower(p[0]))
	if len(p) == 1 {
		return primeiro
	}
	u := []rune(p[len(p)-1])
	return primeiro + " " + string(unicode.ToUpper(u[0])) + "."
}

func maiuscula(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func arred1(v float64) float64 { return math.Round(v*10) / 10 }

func arred1p(v *float64) *float64 {
	if v == nil {
		return nil
	}
	x := arred1(*v)
	return &x
}
