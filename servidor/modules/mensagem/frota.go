package mensagem

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"analisefrota/modules/diario"
	"analisefrota/modules/premiacao"
)

// Compilado do gestor: a frota inteira num dia, diferente da análise individual dos motoristas. Nota de premiação
// (média simples dos motoristas, como a "Performance média" da plataforma Gobrax), produtividade (km, veículos,
// km por veículo), condutores avaliados, média de consumo e os indicadores da frota contra o último dia em que a
// frota rodou, e os condutores que mais precisam de atenção (menor nota do mês entre os que rodaram no dia).

// QuantosAtencao: quantos condutores entram na lista de atenção do gestor
const QuantosAtencao = 5

// ResumoFrota_t são os números do compilado da frota num dia
type ResumoFrota_t struct {
	Dia          string             `json:"dia"` // fim do período
	Periodo      Periodo_t          `json:"periodo"`
	DiaAnterior  string             `json:"dia_anterior"` // último dia antes em que a frota rodou (vazio = nenhum em DiasComparacao)
	Km           *float64           `json:"km"`
	Veiculos     int                `json:"veiculos"` // veículos que rodaram no dia
	KmPorVeiculo *float64           `json:"km_por_veiculo"`
	Condutores   int                `json:"condutores"` // condutores avaliados no dia (com análise, sem desligados)
	Kml          *float64           `json:"kml"`
	Nota         *float64           `json:"nota"`          // média das notas do mês do dia
	NotaAnterior *float64           `json:"nota_anterior"` // média das notas do mês anterior
	Melhorou     int                `json:"melhorou"`
	Piorou       int                `json:"piorou"`
	Comparados   int                `json:"comparados"`
	Foco         string             `json:"foco"`
	FocoRotulo   string             `json:"foco_rotulo"`
	Atencao      []Atencao_t        `json:"atencao"`
	Indicadores  []IndicadorFrota_t `json:"indicadores"`
	textos       map[string]string
}

// IndicadorFrota_t é um indicador da frota no dia contra o dia anterior
type IndicadorFrota_t struct {
	Chave    string   `json:"chave"`
	Rotulo   string   `json:"rotulo"`
	Valor    *float64 `json:"valor"`
	Anterior *float64 `json:"anterior"`
	Sentido  int      `json:"sentido"` // 1 melhorou, -1 piorou, 0 estável ou sem comparação
}

// Atencao_t é um condutor que precisa de atenção: a nota do mês e o ponto que mais piorou no dia
type Atencao_t struct {
	Motorista  string   `json:"motorista"`
	Nota       *float64 `json:"nota"`
	Foco       string   `json:"foco"`
	FocoRotulo string   `json:"foco_rotulo"`
	Piorou     int      `json:"piorou"`
}

// MensagemGestor_t é o compilado pronto para mandar e a quem mandar
type MensagemGestor_t struct {
	ResumoFrota_t
	Texto    string          `json:"texto"` // sem o nome do gestor
	Gestores []GestorEnvio_t `json:"gestores"`
}

// GestorEnvio_t é um gestor do cliente com o texto dele (com o nome) e se o compilado do dia já foi enviado
type GestorEnvio_t struct {
	Nome     string  `json:"nome"`
	Telefone string  `json:"telefone"`
	Texto    string  `json:"texto"`
	Enviada  *string `json:"enviada"` // quando foi marcado (RFC 3339); nil = ainda não
	// Frequencias: diario, semanal e/ou mensal (sempre ao menos uma)
	Frequencias []string `json:"frequencias"`
	// Secoes: o que o gestor recebe (chaves de SecoesGestor), na ordem da mensagem; sempre preenchido
	Secoes []string `json:"secoes"`
}

// Secao_t é uma parte do resumo do gestor que pode ser ligada ou desligada para cada gestor
type Secao_t struct {
	Chave  string `json:"chave"`
	Rotulo string `json:"rotulo"`
	Grupo  string `json:"grupo"`
	linha  string // emoji e rótulo antes do valor ("" = bloco com formato próprio)
}

// SecoesGestor: as partes do resumo, na ordem da mensagem. Grupos: visao (números da frota), indicadores, analise.
var SecoesGestor = []Secao_t{
	{"nota", "Nota de premiação", "visao", "⭐ Nota de premiação: "},
	{"produtividade", "Produtividade (km, veículos, km por veículo)", "visao", "🛣️ Produtividade: "},
	{"condutores", "Condutores avaliados", "visao", "👥 Condutores avaliados {{per}}: "},
	{"kml", "Média geral da frota (km/l)", "visao", "⛽ Média geral da frota: "},
	{"inicio_faixa_verde", "Início de Faixa Verde", "indicadores", "🟢 Início de Faixa Verde: "},
	{"embalo", "Aproveitamento de Embalo", "indicadores", "🚛 Aproveitamento de Embalo: "},
	{"motor_ocioso", "Motor Ligado Parado", "indicadores", "⏸️ Motor Ligado Parado: "},
	{"excesso_rotacao", "Acelerando acima do Verde", "indicadores", "🔺 Acelerando acima do Verde: "},
	{"tempo_excesso_velocidade", "Excesso de Velocidade", "indicadores", "🚨 Excesso de Velocidade: "},
	{"piloto_automatico", "Piloto Automático", "indicadores", "🎯 Piloto Automático: "},
	{"pressao_acelerador", "Pedal Crítico", "indicadores", "🦶 Pedal Crítico: "},
	{"resumo", "Evolução e ponto de atenção da frota", "analise", ""},
	{"atencao", "Os 5 condutores que mais precisam de atenção", "analise", ""},
}

// LerSecoes: a lista gravada ("a,b"; vazio = todas) nas chaves conhecidas, na ordem da mensagem
func LerSecoes(gravado string) []string {
	quer := map[string]bool{}
	for _, s := range strings.Split(gravado, ",") {
		if s = strings.TrimSpace(s); s != "" {
			quer[s] = true
		}
	}
	out := []string{}
	for _, s := range SecoesGestor {
		if len(quer) == 0 || quer[s.Chave] {
			out = append(out, s.Chave)
		}
	}
	return out
}

// GravarSecoes confere as chaves e devolve o que vai para o banco: vazio quando são todas (o gestor também recebe
// o que entrar no resumo depois). Nenhuma chave = todas.
func GravarSecoes(secoes []string) (string, error) {
	conhecidas := map[string]bool{}
	for _, s := range SecoesGestor {
		conhecidas[s.Chave] = true
	}
	quer := map[string]bool{}
	for _, s := range secoes {
		if !conhecidas[s] {
			return "", fmt.Errorf("%w: %q", ErrGestorSecao, s)
		}
		quer[s] = true
	}
	if len(quer) == 0 || len(quer) == len(SecoesGestor) {
		return "", nil
	}
	l := []string{}
	for _, s := range SecoesGestor {
		if quer[s.Chave] {
			l = append(l, s.Chave)
		}
	}
	return strings.Join(l, ","), nil
}

// MontarFrota monta o compilado do período p (PeriodoGestor). veic são as linhas por veículo do período e do
// período anterior (diario.Listar de p.AntIni a p.Fim); resumos são as análises dos condutores do período (já sem
// desligados); premAtual e premAnterior são a premiação do mês do fim do período e do mês anterior (sem desligados).
// No diário, a comparação é com o último dia em que a frota rodou; no semanal e no mensal, com o período anterior.
func MontarFrota(cliente string, p Periodo_t, veic []diario.Registro_t, resumos []Resumo_t, premAtual, premAnterior []premiacao.Premiacao_t, parcial bool) ResumoFrota_t {
	dia := p.Fim
	hoje, antes := []diario.Registro_t{}, []diario.Registro_t{}
	anterior := ""
	for _, r := range veic {
		if !r.Rodou {
			continue
		}
		switch {
		case r.Dia >= p.Ini && r.Dia <= p.Fim:
			hoje = append(hoje, r)
		case p.Tipo == Diario && r.Dia < p.Ini && r.Dia > anterior:
			anterior = r.Dia
		case p.Tipo != Diario && r.Dia >= p.AntIni && r.Dia <= p.AntFim:
			antes = append(antes, r)
			anterior = p.AntFim
		}
	}
	if p.Tipo == Diario {
		for _, r := range veic {
			if r.Rodou && r.Dia == anterior && anterior != "" {
				antes = append(antes, r)
			}
		}
	}
	placas := map[string]bool{}
	for _, r := range hoje {
		placas[r.Placa] = true
	}
	f := ResumoFrota_t{Dia: dia, Periodo: p, DiaAnterior: anterior, Km: soma(hoje, km), Veiculos: len(placas), Condutores: len(resumos),
		Kml: agregar(hoje, kml), Nota: mediaNotas(premAtual), NotaAnterior: mediaNotas(premAnterior), Indicadores: []IndicadorFrota_t{}}
	if f.Km != nil && f.Veiculos > 0 {
		x := *f.Km / float64(f.Veiculos)
		f.KmPorVeiculo = &x
	}
	comps := []comparacao_t{{kml, f.Kml, agregar(antes, kml)}}
	for _, ind := range indicadores {
		comps = append(comps, comparacao_t{ind, agregar(hoje, ind), agregar(antes, ind)})
	}
	f.Melhorou, f.Piorou, f.Comparados = contar(comps)
	for _, c := range comps[1:] {
		f.Indicadores = append(f.Indicadores, IndicadorFrota_t{Chave: c.ind.chave, Rotulo: c.ind.rotulo, Valor: c.hoje, Anterior: c.media, Sentido: c.sentido()})
	}
	pior := piorIndicador(comps[1:])
	if pior != nil {
		f.Foco, f.FocoRotulo = pior.ind.chave, pior.ind.rotulo
	}
	f.Atencao = condutoresAtencao(resumos, QuantosAtencao)

	t := map[string]string{
		"cliente":       strings.TrimSpace(cliente),
		"titulo":        p.titulo(strings.TrimSpace(cliente)),
		"comparado":     p.comparado(anterior),
		"per":           p.noPeriodo(),
		"nota":          textoNotaFrota(f.Nota, f.NotaAnterior, dia[:7], parcial),
		"produtividade": textoProdutividade(f),
		"condutores":    fmt.Sprint(f.Condutores),
		"evolucao":      evolucaoFrota(f, p, anterior),
		"foco":          focoFrota(pior, p, anterior),
		"atencao":       textoAtencao(f.Atencao),
	}
	for _, c := range comps {
		t[c.ind.chave] = c.texto()
	}
	f.textos = t
	return f
}

// TextoGestor monta a mensagem só com as partes escolhidas (secoes: chaves de SecoesGestor; vazio = todas), em
// blocos separados por linha em branco; nome vazio = sem o nome do gestor na saudação
func (f ResumoFrota_t) TextoGestor(nome string, secoes []string) string {
	if f.Veiculos == 0 {
		return fmt.Sprintf("Bom dia%s! Em %s nenhum veículo da frota %s rodou, então não há resumo da frota para este período.", saudacao(nome), f.Periodo.Rotulo, f.textos["cliente"])
	}
	quer := map[string]bool{}
	for _, s := range LerSecoes(strings.Join(secoes, ",")) {
		quer[s] = true
	}
	var visao, inds []string
	for _, s := range SecoesGestor {
		if !quer[s.Chave] || s.linha == "" {
			continue
		}
		l := strings.ReplaceAll(s.linha, "{{per}}", f.textos["per"]) + f.textos[s.Chave]
		if s.Grupo == "indicadores" {
			inds = append(inds, l)
		} else {
			visao = append(visao, l)
		}
	}
	blocos := []string{"Bom dia" + saudacao(nome) + "! Aqui está o " + f.textos["titulo"] + f.textos["comparado"] + ":"}
	if len(visao) > 0 {
		blocos = append(blocos, strings.Join(visao, "\n"))
	}
	if len(inds) > 0 {
		blocos = append(blocos, "📊 Indicadores da frota:\n"+strings.Join(inds, "\n"))
	}
	if quer["resumo"] {
		blocos = append(blocos, "📈 "+f.textos["evolucao"]+"\n🎯 Ponto de atenção: "+f.textos["foco"])
	}
	if quer["atencao"] && f.textos["atencao"] != "" {
		blocos = append(blocos, f.textos["atencao"])
	}
	return strings.Join(append(blocos, "Bom trabalho!"), "\n\n")
}

func saudacao(nome string) string {
	if p := primeiroNome(nome); strings.TrimSpace(nome) != "" {
		return ", " + p
	}
	return ""
}

// mediaNotas: média simples das notas de 0 a 100 (cada motorista conta uma vez, como na plataforma Gobrax)
func mediaNotas(prem []premiacao.Premiacao_t) *float64 {
	var s float64
	n := 0
	for _, p := range prem {
		if p.Nota == nil || *p.Nota < 0 || *p.Nota > 100 {
			continue
		}
		s += *p.Nota
		n++
	}
	if n == 0 {
		return nil
	}
	x := s / float64(n)
	return &x
}

func textoNotaFrota(atual, anterior *float64, mes string, parcial bool) string {
	return textoNota(Nota_t{Mes: mes, Atual: atual, Anterior: anterior, Parcial: parcial})
}

func textoProdutividade(f ResumoFrota_t) string {
	v := "veículos"
	if f.Veiculos == 1 {
		v = "veículo"
	}
	t := textoKm(f.Km) + " rodados · " + fmt.Sprint(f.Veiculos) + " " + v
	if f.KmPorVeiculo != nil {
		t += " · " + num(*f.KmPorVeiculo, 0) + " km por veículo"
	}
	return t
}

func evolucaoFrota(f ResumoFrota_t, p Periodo_t, anterior string) string {
	if anterior == "" {
		return "Ainda não há " + p.umAnterior() + " da frota para comparar."
	}
	if f.Comparados == 0 {
		return "Não houve indicadores registrados para comparar com o período anterior."
	}
	t := fmt.Sprintf("A frota melhorou em %d dos %d indicadores", f.Melhorou, f.Comparados)
	if f.Piorou > 0 {
		t += fmt.Sprintf(" e tem %d a melhorar", f.Piorou)
	}
	return t + "."
}

func focoFrota(c *comparacao_t, p Periodo_t, anterior string) string {
	if anterior == "" {
		return "a partir do próximo resumo ele aponta o indicador que mais piorou."
	}
	if c == nil {
		return "nenhum indicador da frota piorou mais de " + num(pioraMinima, 0) + " pts em relação ao período anterior."
	}
	return fmt.Sprintf("%s ficou em %s%% (%s: %s%%).", c.ind.rotulo, num(*c.hoje, 1), p.refAnterior(anterior), num(*c.media, 1))
}

// condutoresAtencao: os que rodaram no dia, da menor nota do mês para a maior; sem nota vão depois, os que mais
// pioraram no dia primeiro
func condutoresAtencao(resumos []Resumo_t, n int) []Atencao_t {
	l := make([]Atencao_t, 0, len(resumos))
	for _, r := range resumos {
		l = append(l, Atencao_t{Motorista: r.Motorista, Nota: r.Nota, Foco: r.Foco, FocoRotulo: r.FocoRotulo, Piorou: r.Piorou})
	}
	sort.SliceStable(l, func(i, j int) bool {
		a, b := l[i], l[j]
		if (a.Nota == nil) != (b.Nota == nil) {
			return a.Nota != nil
		}
		if a.Nota != nil && *a.Nota != *b.Nota {
			return *a.Nota < *b.Nota
		}
		if a.Piorou != b.Piorou {
			return a.Piorou > b.Piorou
		}
		return ChaveMotorista(a.Motorista) < ChaveMotorista(b.Motorista)
	})
	if len(l) > n {
		l = l[:n]
	}
	return l
}

func textoAtencao(l []Atencao_t) string {
	if len(l) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("🔸 Condutores que mais precisam de atenção:")
	for i, a := range l {
		b.WriteString(fmt.Sprintf("\n%d. %s", i+1, nomeCurto(a.Motorista)))
		partes := []string{}
		if a.Nota != nil {
			partes = append(partes, "nota "+num(*a.Nota, 1))
		} else {
			partes = append(partes, "sem nota no mês")
		}
		if a.FocoRotulo != "" {
			partes = append(partes, a.FocoRotulo)
		}
		b.WriteString(": " + strings.Join(partes, " · "))
	}
	return b.String()
}

// nomeCurto: primeiro e último nome, com só a inicial maiúscula ("JOAO DA SILVA" vira "Joao Silva")
func nomeCurto(nome string) string {
	p := strings.Fields(nome)
	if len(p) == 0 {
		return "condutor"
	}
	if len(p) > 1 {
		p = []string{p[0], p[len(p)-1]}
	}
	for i, s := range p {
		r := []rune(strings.ToLower(s))
		r[0] = unicode.ToUpper(r[0])
		p[i] = string(r)
	}
	return strings.Join(p, " ")
}
