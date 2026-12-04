package coleta

import (
	"context"

	"analisefrota/api/middleware"
	modcoleta "analisefrota/modules/coleta"
)

// Iniciar começa a busca do cliente em segundo plano e responde na hora (202); a situação sai em GET .../coleta
func (m Coleta_t) Iniciar(ctx context.Context) *middleware.Response_t {
	if err := modcoleta.NewColeta().Disparar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetAceito(map[string]string{"situacao": modcoleta.SituacaoRodando})
}
