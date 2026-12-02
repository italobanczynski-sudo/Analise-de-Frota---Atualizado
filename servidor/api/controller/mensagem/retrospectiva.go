package mensagem

import (
	"github.com/gin-gonic/gin"

	"analisefrota/api/controller"
	mwmensagem "analisefrota/api/middleware/mensagem"
	"analisefrota/common/utils"
)

type RetrospectivaRequest struct {
	// Periodo: 2026-11 (mês), 2026-T3 (trimestre), 2026-S2 (semestre) ou 2026 (ano); mes é o nome antigo (só AAAA-MM)
	Periodo string `form:"periodo" validate:"max=7"`
	Mes     string `form:"mes" validate:"omitempty,datetime=2006-01"`
}

// Retrospectiva: GET /api/v1/clientes/:id/retrospectiva?periodo=2026-11|2026-T3|2026-S2|2026 (sem período: o mês
// passado) — os números do período fechado para a retrospectiva animada do painel
func Retrospectiva(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req RetrospectivaRequest
	_ = c.ShouldBindQuery(&req)
	if utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "periodo no formato AAAA-MM, AAAA-T1 a T4, AAAA-S1 ou S2, ou AAAA")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, Mes: primeiro(req.Periodo, req.Mes)}.Retrospectiva(c.Request.Context()))
}

func primeiro(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
