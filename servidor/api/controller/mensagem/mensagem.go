package mensagem

import (
	"github.com/gin-gonic/gin"

	"analisefrota/api/controller"
	mwmensagem "analisefrota/api/middleware/mensagem"
	"analisefrota/common/utils"
	"analisefrota/modules/usuario"
)

type DiaRequest struct {
	Dia string `form:"dia" validate:"omitempty,datetime=2006-01-02"`
}

type MarcaRequest struct {
	Dia       string `form:"dia" json:"dia" validate:"omitempty,datetime=2006-01-02"`
	Motorista string `form:"motorista" json:"motorista" validate:"required,max=120"`
}

type MotoristaRequest struct {
	Motorista string `form:"motorista" validate:"required,max=120"`
}

// Listar: GET /api/v1/clientes/:id/mensagens?dia=AAAA-MM-DD (sem dia: ontem)
func Listar(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req DiaRequest
	_ = c.ShouldBindQuery(&req)
	if utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "dia no formato AAAA-MM-DD")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, Dia: req.Dia, VerTelefone: controller.UsuarioLogado(c).Papel != usuario.PapelLeitor}.Listar(c.Request.Context()))
}

// Marcar: PUT /api/v1/clientes/:id/mensagens/enviada {"dia", "motorista"}
func Marcar(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req MarcaRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "envie o dia (AAAA-MM-DD) e o motorista")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, UsuarioID: controller.UsuarioLogado(c).ID, Dia: req.Dia, Motorista: req.Motorista}.Marcar(c.Request.Context()))
}

// Desmarcar: DELETE /api/v1/clientes/:id/mensagens/enviada?dia=AAAA-MM-DD&motorista=Nome
func Desmarcar(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req MarcaRequest
	_ = c.ShouldBindQuery(&req)
	if utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "informe o dia (AAAA-MM-DD) e o motorista")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, Dia: req.Dia, Motorista: req.Motorista}.Desmarcar(c.Request.Context()))
}

type TelefoneRequest struct {
	Motorista string `json:"motorista" validate:"required,max=120"`
	Telefone  string `json:"telefone" validate:"max=30"`
}

// Telefone: PUT /api/v1/clientes/:id/mensagens/telefone {"motorista", "telefone"} (telefone vazio apaga)
func Telefone(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req TelefoneRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "envie o motorista e o telefone")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, UsuarioID: controller.UsuarioLogado(c).ID, Motorista: req.Motorista}.SalvarTelefone(c.Request.Context(), req.Telefone))
}

type DesligadoRequest struct {
	Motorista string `json:"motorista" validate:"required,max=120"`
	Desligado bool   `json:"desligado"`
}

// Desligado: PUT /api/v1/clientes/:id/condutores/desligado {"motorista", "desligado"} (false reativa)
func Desligado(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req DesligadoRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "envie o motorista")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, UsuarioID: controller.UsuarioLogado(c).ID, Motorista: req.Motorista}.Desligar(c.Request.Context(), req.Desligado))
}

// Condutores: GET /api/v1/clientes/:id/condutores (motoristas com o telefone de cada um)
func Condutores(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id}.Condutores(c.Request.Context()))
}

// Acompanhamento: GET /api/v1/clientes/:id/mensagens/acompanhamento?motorista=Nome
func Acompanhamento(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req MotoristaRequest
	_ = c.ShouldBindQuery(&req)
	if utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "informe o motorista")
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id, Motorista: req.Motorista}.Acompanhamento(c.Request.Context()))
}

// Enviadas: GET /api/v1/clientes/:id/mensagens/enviadas
func Enviadas(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id}.Enviadas(c.Request.Context()))
}

// Desligados: GET /api/v1/clientes/:id/condutores/desligados (motoristas desligados, para reativar)
func Desligados(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	controller.Response(c, mwmensagem.Mensagem_t{ClienteID: id}.Desligados(c.Request.Context()))
}
