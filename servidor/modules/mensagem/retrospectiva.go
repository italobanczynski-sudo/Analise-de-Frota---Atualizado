package mensagem

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"unicode"

	"analisefrota/common/utils"
	"analisefrota/modules/diario"
	"analisefrota/modules/premiacao"
)

// Retrospectiva (estilo "Wrapped"): os números de um período fechado da frota — mês, trimestre, semestre ou ano, ver
// retrospectiva_periodo.go — no formato que a tela animada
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

var ErrMesRetro = errors.New("a retrospectiva é de um período que já terminou: escolha um mês (AAAA-MM), trimestre (AAAA-T1 a T4), semestre (AAAA-S1 ou S2) ou ano (AAAA) já fechado")

type Retrospectiva_t struct {
	Fict         bool              `json:"fict"`
	Cliente      string            `json:"cliente"`
	MesRef       string            `json:"mes_ref"` // o período: 2026-11, 2026-T3, 2026-S2 ou 2026
	Mes          string            `json:"mes"`     // o título: "Novembro", "3º trimestre", "2º semestre" ou "2026"
	Ano          int               `json:"ano"`
	Tipo         string            `json:"tipo"`       // mensal, trimestral, semestral ou anual
	Periodo      string            `json:"periodo"`    // a palavra nos textos: "mês", "trimestre", "semestre" ou "ano"
	Rotulo       string            `json:"rotulo"`     // "novembro de 2026", "3º trimestre de 2026", "2026"
	Prep         string            `json:"prep"`       // "de" ou "do" (Retrospectiva de novembro / do 3º trimestre)
	Curto        string            `json:"curto"`      // "novembro", "3º tri", "2º sem", "2026"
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
	// Indicadores: todos os indicadores Gobrax do período contra o anterior (consumo, Faixa Verde e os percentuais)
	Indicadores []RetroIndicador_t `json:"indicadores"`
	// Projeto e Mensagens vêm do painel (a linha de base do projeto e os envios estão lá): só no link do cliente e na
	// prévia do painel. Telas: as telas escolhidas para mandar ao cliente (vazio = todas).
	Projeto   *RetroProjeto_t   `json:"projeto,omitempty"`
	Mensagens *RetroMensagens_t `json:"mensagens,omitempty"`
	Telas     []string          `json:"telas,omitempty"`
}

// RetroIndicador_t é um indicador Gobrax da frota no período e no período anterior
type RetroIndicador_t struct {
	Chave       string   `json:"chave"`
	Rotulo      string   `json:"rotulo"`
	Unidade     string   `json:"unidade"` // "%" ou " km/L"
	Casas       int      `json:"casas"`
	Valor       float64  `json:"valor"`
	Anterior    *float64 `json:"anterior"`
	MenorMelhor bool     `json:"menorMelhor"`
}

// RetroProjeto_t é a evolução do cliente desde o início do projeto Gobrax, como a tela Estudo do projeto calcula:
// a linha de base é o consumo do começo do projeto; a economia é km rodados ÷ km/L da base − litros usados.
type RetroProjeto_t struct {
	Inicio        string   `json:"inicio" validate:"omitempty,datetime=2006-01-02"`
	Base          string   `json:"base" validate:"max=60"` // de quando é a linha de base ("as 4 primeiras semanas")
	KmlBase       float64  `json:"kmlBase" validate:"gt=0,lt=100"`
	KmlAtual      *float64 `json:"kmlAtual" validate:"omitempty,gt=0,lt=100"`
	LitrosPeriodo *float64 `json:"litrosPeriodo" validate:"omitempty,gt=-100000000,lt=100000000"`
	LitrosTotal   *float64 `json:"litrosTotal" validate:"omitempty,gt=-100000000,lt=100000000"`
	Reais         *float64 `json:"reais" validate:"omitempty,gt=-1000000000,lt=1000000000"`
	NotaIni       *float64 `json:"notaIni" validate:"omitempty,min=0,max=100"`
	MesNotaIni    string   `json:"mesNotaIni" validate:"max=20"`
	NotaAtual     *float64 `json:"notaAtual" validate:"omitempty,min=0,max=100"`
	KmDiaIni      *float64 `json:"kmDiaIni" validate:"omitempty,min=0,max=5000"`
	KmDiaAtual    *float64 `json:"kmDiaAtual" validate:"omitempty,min=0,max=5000"`
}

// RetroMensagens_t são as mensagens do dia enviadas aos condutores no período e a Nota Gobrax de quem recebeu
type RetroMensagens_t struct {
	Total      int                 `json:"total" validate:"min=0,max=1000000"`
	Condutores int                 `json:"condutores" validate:"min=0,max=100000"`
	NotaIni    *float64            `json:"notaIni" validate:"omitempty,min=0,max=100"`
	NotaFim    *float64            `json:"notaFim" validate:"omitempty,min=0,max=100"`
	Serie      []RetroEnvioPonto_t `json:"serie" validate:"max=62,dive"`
}

// RetroEnvioPonto_t é um dia (retrospectiva mensal) ou um mês: quantas mensagens saíram e a nota média de quem recebeu
type RetroEnvioPonto_t struct {
	M string   `json:"m" validate:"max=12"`
	N int      `json:"n" validate:"min=0,max=100000"`
	V *float64 `json:"v" validate:"omitempty,min=0,max=100"`
}

// TelasRetro: as telas que dá para escolher ao mandar ao cliente (a abertura e o encerramento sempre vão)
var TelasRetro = []string{"km", "nota", "projeto", "faixaVerde", "diesel", "indicadores", "mlp", "mensagens", "distribuicao",
	"podio", "destaques", "evolucao", "serie", "atencao"}

var (
	ErrTelaRetro      = errors.New("tela da retrospectiva desconhecida")
	ErrIndicadorRetro = errors.New("escolha ao menos um indicador para a tela de indicadores (ou desmarque a tela)")
)

// TelaRetroValida diz se a chave é uma das telas da retrospectiva
func TelaRetroValida(k string) bool {
	for _, t := range TelasRetro {
		if t == k {
			return true
		}
	}
	return false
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
	Meta     *float64 `json:"meta,omitempty"` // só no link do cliente: a meta das Regras do painel
}

type RetroConsumo_t struct {
	KmlAtual    float64  `json:"kmlAtual"`
	KmlAnterior *float64 `json:"kmlAnterior"`
	Diesel      *float64 `json:"diesel,omitempty"` // só no link do cliente: o preço do diesel das Regras do painel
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

// Retrospectiva monta a retrospectiva de um período fechado (2026-11, 2026-T3, 2026-S2 ou 2026; vazio = o mês passado)
func (m *mensagem_t) Retrospectiva(ctx context.Context, clienteID int64, cliente, ref string) (Retrospectiva_t, error) {
	hoje := utils.DiaBR(m.d.Agora())
	if ref == "" {
		ref = MesAnterior(hoje[:7])
	}
	per, ok := PeriodoRetro(ref)
	if !ok || !per.Fechado(hoje) {
		return Retrospectiva_t{}, ErrMesRetro
	}
	ini, fim := per.Ini, per.Fim
	// o diário aceita até 400 dias por consulta: o período e o anterior vão separados (no anual, 2 anos)
	ant := per.Anterior()
	veic, err := m.d.Diario.Listar(ctx, clienteID, ant.Ini, ant.Fim)
	if err != nil {
		return Retrospectiva_t{}, err
	}
	agora, err := m.d.Diario.Listar(ctx, clienteID, ini, fim)
	if err != nil {
		return Retrospectiva_t{}, err
	}
	veic = append(veic, agora...)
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
	for _, mm := range mesesPremRetro(per) {
		l, err := m.premiacaoAtiva(ctx, clienteID, mm, desligados)
		if err != nil {
			return Retrospectiva_t{}, err
		}
		prem[mm] = l
	}
	return MontarRetrospectiva(cliente, per.Ref, veic, ativos, prem), nil
}

// MontarRetrospectiva: ref é o período (2026-11, 2026-T3, 2026-S2 ou 2026); veic são as linhas por veículo do período
// e do anterior; mot, as linhas por motorista do período (já sem desligados); prem, a premiação de cada mês (AAAA-MM,
// já sem desligados) do período, do anterior e da série da nota
func MontarRetrospectiva(cliente, ref string, veic, mot []diario.Registro_t, prem map[string][]premiacao.Premiacao_t) Retrospectiva_t {
	per, ok := PeriodoRetro(ref)
	if !ok {
		return Retrospectiva_t{Cliente: strings.TrimSpace(cliente), MesRef: ref, Top: []RetroNome_t{}, Destaques: []RetroDestaque_t{}, Indicadores: []RetroIndicador_t{}}
	}
	ant := per.Anterior()
	ini, fim, antIni, antFim := per.Ini, per.Fim, ant.Ini, ant.Fim
	// km mínimo para pódio, destaques e maior evolução: o do mês vezes os meses do período
	kmMin := float64(KmMinRetro * len(per.Meses))
	notas, notasAnt := notasPeriodo(prem, per.Meses), notasPeriodo(prem, ant.Meses)
	r := Retrospectiva_t{Cliente: strings.TrimSpace(cliente), MesRef: per.Ref, Ano: per.Ano, Tipo: per.Tipo, Top: []RetroNome_t{}, Destaques: []RetroDestaque_t{},
		Indicadores: []RetroIndicador_t{}}
	r.Mes, r.Periodo, r.Rotulo, r.Prep, r.Curto = per.textos()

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
	if n := mediaNotas(notas); n != nil {
		r.Nota = &RetroNota_t{Atual: arred1(*n), Anterior: arred1p(mediaNotas(notasAnt)), Serie: []RetroPonto_t{}}
		for _, m := range mesesSerieRetro(per) {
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

	// todos os indicadores Gobrax: consumo, Faixa Verde e os percentuais da mensagem do dia
	for _, i := range append([]indicador_t{kml, faixaVerde}, indicadores...) {
		v := agregar(hoje, i)
		if v == nil {
			continue
		}
		un := i.unidade
		if i.razao {
			un = " km/L"
		}
		r.Indicadores = append(r.Indicadores, RetroIndicador_t{Chave: i.chave, Rotulo: i.rotulo, Unidade: un, Casas: i.casas, Valor: *v,
			Anterior: agregar(antes, i), MenorMelhor: i.melhor < 0})
	}

	// distribuição das notas do mês nas faixas da Nota Gobrax
	dist := []int{0, 0, 0}
	tem := false
	for _, p := range notas {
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
	for _, p := range notas {
		if p.Nota != nil && *p.Nota >= 0 && *p.Nota <= 100 && kmPrem(p) >= kmMin {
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
	for _, p := range notasAnt {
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

	r.Destaques = destaquesRetro(conds, kmMin)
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
func destaquesRetro(conds map[string]*condRetro_t, kmMin float64) []RetroDestaque_t {
	chaves := make([]string, 0, len(conds))
	for k, c := range conds {
		if c.km >= kmMin {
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
