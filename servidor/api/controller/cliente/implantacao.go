package cliente

import (
	"github.com/gin-gonic/gin"

	"analisefrota/api/controller"
	mwcliente "analisefrota/api/middleware/cliente"
	"analisefrota/common/utils"
	modbase "analisefrota/modules/base"
)

// Implantacao: GET /api/v1/clientes/:id/implantacao (checklist do cliente)
func Implantacao(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	controller.Response(c, mwcliente.Cliente_t{ID: id}.Implantacao(c.Request.Context()))
}

// ImplantacaoTodos: GET /api/v1/clientes/implantacao (checklist de todos os clientes)
func ImplantacaoTodos(c *gin.Context) {
	controller.Response(c, mwcliente.Cliente_t{}.ImplantacaoTodos(c.Request.Context()))
}

// SalvarPremissas: PUT /api/v1/clientes/:id/premissas {"valor_equip", "qtd", "uf"} (campo ausente fica como está)
func SalvarPremissas(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req PremissasRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "envie valor_equip, qtd e/ou uf (sigla do estado ou br)")
		return
	}
	if req.ValorEquip == nil && req.Qtd == nil && req.UF == nil {
		controller.RetFail(c, "nada para gravar: envie valor_equip, qtd e/ou uf")
		return
	}
	quem := controller.UsuarioLogado(c)
	controller.Response(c, mwcliente.Cliente_t{ID: id, QuemPede: quem.ID, QuemNome: quem.Nome,
		Premissas: modbase.MudancaPremissas_t{ValorEquip: req.ValorEquip, Qtd: req.Qtd, UF: req.UF}}.SalvarPremissas(c.Request.Context()))
}
