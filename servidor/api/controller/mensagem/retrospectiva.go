package mensagem

import (
	"github.com/gin-gonic/gin"

	"analisefrota/api/controller"
	mwmensagem "analisefrota/api/middleware/mensagem"
	"analisefrota/common/utils"
)

type RetrospectivaRequest struct {
	Mes string `form:"mes" validate:"omitempty,datetime=2006-01"`
}

// Retrospectiva: GET /api/v1/clientes/:id/retrospectiva?mes=AAAA-MM (sem mes: o mês passado) — os números do mês
// fechado para a retrospectiva animada do painel
func Retrospectiva(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req RetrospectivaRequest
	_ = c.ShouldBindQuery(&req)
	if utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "mes no formato AAAA-MM")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, Mes: req.Mes}.Retrospectiva(c.Request.Context()))
}
