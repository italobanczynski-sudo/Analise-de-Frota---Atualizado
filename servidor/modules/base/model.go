package base

import (
	"encoding/json"
	"time"
)

// Documento_t é um documento da base do painel: o id e os dados como o painel os gravou
type Documento_t struct {
	ID           string          `json:"id"`
	Dados        json.RawMessage `json:"dados"`
	AtualizadoEm time.Time       `json:"atualizado_em"`
}

// Coleções que o painel usa; qualquer outra é recusada. Ao criar uma coleção nova no index.html, inclua aqui:
// sem isso o painel no servidor guarda só no navegador de quem digitou, sem avisar.
var Colecoes = []string{
	"clientes", "planilhas", "tratativas", "relacionamento", "config",
	// retenção: ficha, combinados, marcos, próximos passos, fases e resumo da reunião
	"fichas", "combinados", "marcos", "passos", "dias_excluidos", "premissas",
	// foto diária do risco, histórico do diesel, liberações de bloqueio e dados suspeitos tratados
	"risco_foto", "diesel_hist", "liberacoes", "suspeitos_trat",
	// resumo de cada execução do robô do WhatsApp (enviadas, erros e pendentes): vira alerta no sino do painel
	"robo_envios",
}

// Limite de um documento: o painel divide as planilhas em partes de até 200 KB
const TamanhoMaximo = 1 << 20

// Premissas_t são o contrato e o diesel de um cliente, lidos do documento que o painel também usa
type Premissas_t struct {
	ID         string   `json:"id"`
	Cliente    string   `json:"cliente"`
	ValorEquip *float64 `json:"valor_equip"` // valor mensal por unidade (R$); nil = o painel usa o padrão
	Qtd        *float64 `json:"qtd"`         // unidades contratadas; nil = o painel conta os veículos com dado
	UF         string   `json:"uf"`          // estado do preço do diesel; "" = média Brasil (padrão do painel)
	Preco      *float64 `json:"preco"`       // preço do diesel digitado no painel clássico (tem prioridade sobre a UF)
}

// MudancaPremissas_t é o que gravar; campo nil fica como está
type MudancaPremissas_t struct {
	ValorEquip *float64
	Qtd        *float64
	UF         *string
}
