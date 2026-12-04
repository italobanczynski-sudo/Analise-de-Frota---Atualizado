package base

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	"analisefrota/common/utils"
)

// ColecaoPremissas guarda o contrato (valor por unidade e unidades) e o diesel (estado ou preço) de cada cliente.
// O documento é o mesmo que o painel lê e grava: id "pr-<nome>", campos cliente, valorEquip, qtd, uf, preco e historico.
const ColecaoPremissas = "premissas"

// máximo de mudanças guardadas no histórico do documento (o painel guarda as mesmas 100)
const maxHistorico = 100

var (
	sufixosEmpresa = regexp.MustCompile(`\b(ltda|eireli|epp|me|s a|sa)\b`)
	pontuacaoNome  = regexp.MustCompile(`[.,/\-]`)
	espacos        = regexp.MustCompile(`\s+`)
	naoAlfanumDoc  = regexp.MustCompile(`[^a-z0-9]+`)
)

// ChaveCliente compara nomes de cliente como o painel (ckeyCli): sem acento, maiúsculas, pontuação nem LTDA/ME/SA,
// para "Transportes São João Ltda." e "transportes sao joao" serem o mesmo cliente
func ChaveCliente(nome string) string {
	k := strings.TrimSpace(espacos.ReplaceAllString(strings.ToLower(utils.SemAcento(nome)), " "))
	k = pontuacaoNome.ReplaceAllString(k, " ")
	k = sufixosEmpresa.ReplaceAllString(k, " ")
	return strings.TrimSpace(espacos.ReplaceAllString(k, " "))
}

// IDPremissas é o id do documento de premissas de um cliente novo, como o painel cria (idDocCli): "pr-" + o nome
// sem acento, em minúsculas, com "-" no lugar do resto (até 140 letras)
func IDPremissas(nome string) string {
	id := naoAlfanumDoc.ReplaceAllString(strings.ToLower(utils.SemAcento(nome)), "-")
	if len(id) > 140 {
		id = id[:140]
	}
	return "pr-" + id
}

// UFsDiesel são os estados aceitos para o preço do diesel; "br" é a média Brasil (o padrão do painel)
var UFsDiesel = map[string]string{
	"br": "média Brasil", "ac": "Acre", "al": "Alagoas", "ap": "Amapá", "am": "Amazonas", "ba": "Bahia", "ce": "Ceará",
	"df": "Distrito Federal", "es": "Espírito Santo", "go": "Goiás", "ma": "Maranhão", "mt": "Mato Grosso",
	"ms": "Mato Grosso do Sul", "mg": "Minas Gerais", "pa": "Pará", "pb": "Paraíba", "pr": "Paraná", "pe": "Pernambuco",
	"pi": "Piauí", "rj": "Rio de Janeiro", "rn": "Rio Grande do Norte", "rs": "Rio Grande do Sul", "ro": "Rondônia",
	"rr": "Roraima", "sc": "Santa Catarina", "sp": "São Paulo", "se": "Sergipe", "to": "Tocantins",
}

// Premissas busca as premissas do cliente pelo nome (comparado pela ChaveCliente); achou = false quando não há documento
func (b *base_t) Premissas(ctx context.Context, nomeCliente string) (Premissas_t, bool, error) {
	_, p, achou, err := b.acharPremissas(ctx, nomeCliente)
	return p, achou, err
}

// SalvarPremissas grava o que mudou (campo nil fica como está) no documento do cliente, ou cria o documento.
// Guarda no histórico do documento quem mudou o quê, como o painel faz. Não muda nada = não grava.
func (b *base_t) SalvarPremissas(ctx context.Context, nomeCliente string, m MudancaPremissas_t, quem string, usuarioID int64) (Premissas_t, error) {
	if err := validarMudancaPremissas(m); err != nil {
		return Premissas_t{}, err
	}
	doc, atual, achou, err := b.acharPremissas(ctx, nomeCliente)
	if err != nil {
		return Premissas_t{}, err
	}
	if !achou {
		atual = Premissas_t{ID: IDPremissas(nomeCliente), Cliente: strings.TrimSpace(nomeCliente)}
		doc = map[string]any{"cliente": atual.Cliente}
	}
	mud, alterou := []string{}, !achou
	if m.ValorEquip != nil && !mesmoNumero(atual.ValorEquip, *m.ValorEquip) {
		mud = append(mud, "valor por equipamento "+reais(atual.ValorEquip)+" → "+reais(m.ValorEquip))
		atual.ValorEquip, doc["valorEquip"], alterou = m.ValorEquip, *m.ValorEquip, true
	}
	if m.Qtd != nil && !mesmoNumero(atual.Qtd, *m.Qtd) {
		mud = append(mud, "equipamentos "+inteiro(atual.Qtd)+" → "+inteiro(m.Qtd))
		atual.Qtd, doc["qtd"], alterou = m.Qtd, *m.Qtd, true
	}
	// sem uf gravada o painel usa a média Brasil: escolher "br" grava a escolha, mas não é mudança de preço
	if uf := normalizarUF(m.UF); uf != "" && uf != atual.UF {
		if antes := ufOuBrasil(atual.UF); uf != antes {
			mud = append(mud, "diesel "+UFsDiesel[antes]+" → "+UFsDiesel[uf])
		}
		atual.UF, doc["uf"], alterou = uf, uf, true
	}
	if !alterou {
		return atual, nil
	}
	if len(mud) == 0 {
		mud = append(mud, "cadastro do cliente")
	}
	hist, _ := doc["historico"].([]any)
	entrada := map[string]any{"em": time.Now().UTC().Format(time.RFC3339), "por": quem, "mudou": strings.Join(mud, "; ") + " (pela plataforma)"}
	hist = append([]any{entrada}, hist...)
	if len(hist) > maxHistorico {
		hist = hist[:maxHistorico]
	}
	doc["historico"] = hist
	delete(doc, "id")
	dados, err := json.Marshal(doc)
	if err != nil {
		return Premissas_t{}, err
	}
	if err := b.Gravar(ctx, ColecaoPremissas, atual.ID, dados, usuarioID); err != nil {
		return Premissas_t{}, err
	}
	return atual, nil
}

// acharPremissas devolve o documento cru (para não perder campos que só o painel conhece) e as premissas lidas dele
func (b *base_t) acharPremissas(ctx context.Context, nomeCliente string) (map[string]any, Premissas_t, bool, error) {
	chave := ChaveCliente(nomeCliente)
	if chave == "" {
		return nil, Premissas_t{}, false, nil
	}
	rows, err := b.repo.Listar(ctx, ColecaoPremissas)
	if err != nil {
		return nil, Premissas_t{}, false, err
	}
	for _, r := range rows {
		doc := map[string]any{}
		if json.Unmarshal(r.Dados, &doc) != nil {
			continue
		}
		cli, _ := doc["cliente"].(string)
		if ChaveCliente(cli) != chave {
			continue
		}
		uf, _ := doc["uf"].(string)
		p := Premissas_t{ID: r.ID, Cliente: cli, ValorEquip: numero(doc["valorEquip"]), Qtd: numero(doc["qtd"]),
			UF: strings.ToLower(strings.TrimSpace(uf)), Preco: numero(doc["preco"])}
		return doc, p, true, nil
	}
	return nil, Premissas_t{}, false, nil
}

// numero lê um campo numérico do documento: número ou texto ("159,90", como o painel clássico às vezes grava);
// vazio, zero ou negativo = sem valor
func numero(v any) *float64 {
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case string:
		t := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(x, "R$", ""), " ", ""))
		if strings.Contains(t, ",") {
			t = strings.ReplaceAll(strings.ReplaceAll(t, ".", ""), ",", ".")
		}
		var err error
		if f, err = strconv.ParseFloat(t, 64); err != nil {
			return nil
		}
	default:
		return nil
	}
	if f <= 0 {
		return nil
	}
	return &f
}

func normalizarUF(uf *string) string {
	if uf == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(*uf))
}

func ufOuBrasil(uf string) string {
	if uf == "" {
		return "br"
	}
	return uf
}

func mesmoNumero(a *float64, b float64) bool { return a != nil && *a == b }

func reais(v *float64) string {
	if v == nil || *v <= 0 {
		return "—"
	}
	return "R$ " + strings.Replace(strconv.FormatFloat(*v, 'f', 2, 64), ".", ",", 1)
}

func inteiro(v *float64) string {
	if v == nil || *v <= 0 {
		return "—"
	}
	return strconv.FormatFloat(*v, 'f', 0, 64)
}
