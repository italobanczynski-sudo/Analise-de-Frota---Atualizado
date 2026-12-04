package cliente

import (
	"time"

	modbase "analisefrota/modules/base"
	modcliente "analisefrota/modules/cliente"
	"analisefrota/modules/implantacao"
)

// Cliente_t reúne o que os casos de uso de cliente recebem do controller
type Cliente_t struct {
	ID        int64
	Nome      string
	Token     string
	Premissas modbase.MudancaPremissas_t
	// quem pede (vai para o histórico das premissas)
	QuemPede int64
	QuemNome string
}

// ClienteComColeta é o cliente com a situação da última busca (resposta da lista)
type ClienteComColeta_t struct {
	modcliente.Cliente_t
	Coleta Coleta_t `json:"coleta"`
}

type Coleta_t struct {
	Situacao    string     `json:"situacao"`
	UltimoDia   string     `json:"ultimo_dia"`
	TerminadaEm *time.Time `json:"terminada_em"`
	Mensagem    string     `json:"mensagem"`
}

// Criado_t é a resposta do cadastro: o cliente, o que a API disse do token e se a busca já começou
type Criado_t struct {
	modcliente.Cliente_t
	Conferencia   *modcliente.Conferencia_t `json:"conferencia,omitempty"`
	BuscaIniciada bool                      `json:"busca_iniciada"`
	Avisos        []string                  `json:"avisos"`
}

// TokenSalvo_t é a resposta da troca de token
type TokenSalvo_t struct {
	Salvo         bool                     `json:"salvo"`
	Conferencia   modcliente.Conferencia_t `json:"conferencia"`
	BuscaIniciada bool                     `json:"busca_iniciada"`
}

// ImplantacaoCliente_t é o checklist de um cliente, com o id e o nome dele
type ImplantacaoCliente_t struct {
	ClienteID int64  `json:"cliente_id"`
	Nome      string `json:"nome"`
	implantacao.Implantacao_t
}
