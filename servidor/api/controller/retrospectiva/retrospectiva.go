// Package retrospectiva tem os handlers do link da retrospectiva para o cliente.
package retrospectiva

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"analisefrota/api/controller"
	mwretro "analisefrota/api/middleware/retrospectiva"
	"analisefrota/api/web"
	"analisefrota/common/utils"
	"analisefrota/modules/retrolink"
)

type LinkRequest struct {
	// Periodo: 2026-11 (mês), 2026-T3 (trimestre), 2026-S2 (semestre) ou 2026 (ano), já fechado
	Periodo string `json:"periodo" validate:"required,max=7"`
	// Dias de validade (1 a 90; 0 ou ausente = 30)
	Dias int `json:"dias" validate:"min=0,max=90"`
	// ComNomes: false troca os nomes por "Condutor 1", "Condutor 2"...
	ComNomes  *bool    `json:"com_nomes"`
	MetaMotor *float64 `json:"meta_motor" validate:"omitempty,min=0,max=100"`
	Diesel    *float64 `json:"diesel" validate:"omitempty,min=0,max=100"`
}

// CriarLink: POST /api/v1/clientes/:id/retrospectiva/links {"periodo", "dias", "com_nomes", "meta_motor", "diesel"}
func CriarLink(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	var req LinkRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		controller.RetFail(c, "envie o periodo (AAAA-MM, AAAA-T1 a T4, AAAA-S1 ou S2, ou AAAA), a validade em dias (1 a 90) e, se quiser, com_nomes, meta_motor e diesel")
		return
	}
	comNomes := req.ComNomes == nil || *req.ComNomes
	controller.Response(c, mwretro.Link_t{ClienteID: id, UsuarioID: controller.UsuarioLogado(c).ID}.Criar(c.Request.Context(), req.Periodo, req.Dias, comNomes, req.MetaMotor, req.Diesel))
}

// Links: GET /api/v1/clientes/:id/retrospectiva/links — os links gerados (sem o token), com validade e acessos
func Links(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	controller.Response(c, mwretro.Link_t{ClienteID: id}.Listar(c.Request.Context()))
}

// RevogarLink: DELETE /api/v1/clientes/:id/retrospectiva/links/:link
func RevogarLink(c *gin.Context) {
	id, ok := controller.IDParam(c)
	if !ok {
		return
	}
	link, err := strconv.ParseInt(c.Param("link"), 10, 64)
	if err != nil || link <= 0 {
		controller.RetFail(c, "link inválido")
		return
	}
	controller.Response(c, mwretro.Link_t{ClienteID: id}.Revogar(c.Request.Context(), link))
}

// Publica: GET /retrospectiva/:token — a página que o cliente abre, sem login (só os números daquele cliente e período)
func Publica(c *gin.Context) {
	r, err := mwretro.Publica(c.Request.Context(), c.Param("token"))
	if errors.Is(err, retrolink.ErrLinkInvalido) {
		web.RetrospectivaIndisponivel(c, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		log.Printf("retrospectiva pública: %v", err)
		web.RetrospectivaIndisponivel(c, http.StatusInternalServerError, "não foi possível montar a retrospectiva agora; tente de novo em alguns minutos")
		return
	}
	web.Retrospectiva(c, r, r.Cliente, r.Mes, r.Ano)
}
