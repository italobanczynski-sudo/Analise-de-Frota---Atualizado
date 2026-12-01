package frota

import (
	"context"

	modmensagem "analisefrota/modules/mensagem"
)

// Frota_t reúne o que as consultas de dados da frota recebem do controller
type Frota_t struct {
	ClienteID int64
	Inicio    string // AAAA-MM-DD
	Fim       string // AAAA-MM-DD
	Mes       string // AAAA-MM (premiação; vazio = todos)
}

// filtroDesligados tira os motoristas desligados do cliente do que vai para o painel (os totais dos veículos ficam)
func filtroDesligados(ctx context.Context, clienteID int64) (modmensagem.Filtro_t, error) {
	l, err := modmensagem.NewMensagem().Desligados(ctx, clienteID)
	if err != nil {
		return nil, err
	}
	return modmensagem.NovoFiltro(l), nil
}
