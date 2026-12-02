package mensagem

import (
	"github.com/gin-gonic/gin"

	"analisefrota/api/controller"
	mwmensagem "analisefrota/api/middleware/mensagem"
	"analisefrota/common/utils"
	"analisefrota/modules/usuario"
)

type GestorRequest struct {
	Nome     string `json:"nome" validate:"max=80"`
	Telefone string `json:"telefone" validate:"required,max=30"`
	// Secoes: o que o gestor recebe (GET /mensagens/gestor/secoes); vazio ou ausente = tudo
	Secoes []string `json:"secoes" validate:"max=30"`
	// Frequencias: diario, semanal e/ou mensal; vazio ou ausente = diário
	Frequencias []string `json:"frequencias" validate:"max=3"`
}

type GestorDiaRequest struct {
	Dia     string `form:"dia" validate:"omitempty,datetime=2006-01-02"`
	Periodo string `form:"periodo" validate:"omitempty,oneof=diario semanal mensal"`
}

// SecoesGestor: GET /api/v1/mensagens/gestor/secoes — as partes do resumo do gestor que podem ser escolhidas
func SecoesGestor(c *gin.Context) {
	controller.Response(c, mwmensagem.SecoesGestor())
}

type GestorTelefoneRequest struct {
	Telefone string `form:"telefone" validate:"required,max=30"`
}

type GestorMarcaRequest struct {
	Dia      string `json:"dia" validate:"omitempty,datetime=2006-01-02"`
	Periodo  string `json:"periodo" validate:"omitempty,oneof=diario semanal mensal"`
	Telefone string `json:"telefone" validate:"required,max=30"`
}

// Gestor: GET /api/v1/clientes/:id/mensagens/gestor?dia=AAAA-MM-DD&periodo=diario|semanal|mensal (sem dia: ontem)
// — compilado da frota no último período completo até o dia
func Gestor(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req GestorDiaRequest
	_ = c.ShouldBindQuery(&req)
	if utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "dia no formato AAAA-MM-DD e periodo diario, semanal ou mensal")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, Dia: req.Dia, Periodo: req.Periodo, VerTelefone: controller.UsuarioLogado(c).Papel != usuario.PapelLeitor}.Gestor(c.Request.Context()))
}

// Gestores: GET /api/v1/clientes/:id/gestores
func Gestores(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id}.Gestores(c.Request.Context()))
}

// SalvarGestor: PUT /api/v1/clientes/:id/gestores {"nome", "telefone"}
func SalvarGestor(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req GestorRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "envie o telefone do gestor (e o nome, até 80 caracteres)")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, UsuarioID: controller.UsuarioLogado(c).ID}.SalvarGestor(c.Request.Context(), req.Nome, req.Telefone, req.Secoes, req.Frequencias))
}

// ApagarGestor: DELETE /api/v1/clientes/:id/gestores?telefone=55...
func ApagarGestor(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req GestorTelefoneRequest
	_ = c.ShouldBindQuery(&req)
	if utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "informe o telefone do gestor")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id}.ApagarGestor(c.Request.Context(), req.Telefone))
}

// MarcarGestor: PUT /api/v1/clientes/:id/mensagens/gestor/enviada {"dia", "periodo", "telefone"}
func MarcarGestor(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req GestorMarcaRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "envie o dia (AAAA-MM-DD) e o telefone do gestor")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, UsuarioID: controller.UsuarioLogado(c).ID, Dia: req.Dia, Periodo: req.Periodo}.MarcarGestor(c.Request.Context(), req.Telefone))
}
