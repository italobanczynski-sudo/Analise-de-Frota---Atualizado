package implantacao

import "time"

// Estados de cada item do checklist
const (
	EstadoOk        = "ok"        // feito
	EstadoAndamento = "andamento" // o servidor está cuidando (busca rodando, histórico chegando) ou já começou
	EstadoPendente  = "pendente"  // falta alguém da equipe fazer
	EstadoErro      = "erro"      // algo deu errado e precisa de ação
	EstadoBloqueado = "bloqueado" // depende de um item anterior
)

// Chaves dos itens, na ordem em que aparecem (a tela liga cada chave a uma ação)
const (
	ItemToken         = "token"
	ItemPrimeiraBusca = "primeira_busca"
	ItemHistorico     = "historico"
	ItemMotoristas    = "motoristas"
	ItemContrato      = "contrato"
	ItemDiesel        = "diesel"
	ItemTelefones     = "telefones"
	ItemGestores      = "gestores"
)

// Fatos_t é o que se sabe do cliente agora; quem chama junta de cada módulo dono do dado
type Fatos_t struct {
	Agora    time.Time
	CriadoEm time.Time // quando o cliente foi cadastrado (início da conta do histórico)

	TemToken      bool
	TokenRecusado bool // a última busca terminou porque a API recusou o token

	Busca  Busca_t
	Config Config_t

	DiasCompletos int    // dias da janela do histórico que já têm os indicadores gravados
	DiasRodou     int    // dias da janela em que algum veículo rodou
	PrimeiroDia   string // primeiro desses dias (AAAA-MM-DD)
	Veiculos      int    // veículos que rodaram na janela
	Motoristas    int    // motoristas que a API vinculou aos veículos na janela

	Condutores  int // condutores que rodaram nos últimos 90 dias (sem desligados)
	ComTelefone int // desses, os que têm telefone
	Gestores    int

	ValorEquip    *float64 // contrato: valor por unidade (nil = não preenchido)
	Qtd           *float64 // contrato: unidades (nil = não preenchido)
	UF            string   // estado do diesel escolhido ("" = ninguém escolheu)
	UFNome        string   // nome do estado, para o texto
	PrecoDigitado bool     // preço do diesel digitado no painel clássico (vale mais que a UF)
}

// Busca_t é a situação da busca de dados do cliente
type Busca_t struct {
	Situacao  string // nunca, rodando, ok, erro, aguardando
	Mensagem  string
	UltimoDia string // último dia buscado por completo ("" = a primeira busca ainda não terminou)
}

// Config_t é como a busca está configurada neste servidor
type Config_t struct {
	Automatica    bool
	IntervaloMin  int // de quanto em quanto tempo roda a busca completa
	DiasPrimeira  int // dias da primeira busca
	DiasHistorico int // até quantos dias para trás o histórico é completado
	PorBusca      int // dias antigos por busca completa
}

// Item_t é uma linha do checklist
type Item_t struct {
	Chave     string     `json:"chave"`
	Titulo    string     `json:"titulo"`
	Estado    string     `json:"estado"`
	Detalhe   string     `json:"detalhe"`
	Progresso *int       `json:"progresso,omitempty"` // 0 a 100, quando dá para medir
	Previsao  *time.Time `json:"previsao,omitempty"`  // quando deve terminar (histórico)
}

// Implantacao_t é o checklist do cliente
type Implantacao_t struct {
	Itens  []Item_t `json:"itens"`
	Feitos int      `json:"feitos"`
	Total  int      `json:"total"`
	Pronta bool     `json:"pronta"`
}
