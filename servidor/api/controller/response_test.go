package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestIDParamDizDeQuemEOID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := func(c *gin.Context) {
		if _, ok := IDParam(c); ok {
			c.Status(http.StatusOK)
		}
	}
	r.PUT("/api/v1/usuarios/:id", h)
	r.GET("/api/v1/clientes/:id/coleta", h)
	casos := []struct{ caminho, msg string }{
		{"/api/v1/usuarios/abc", "id do usuário inválido"},
		{"/api/v1/clientes/0/coleta", "id do cliente inválido"},
	}
	for _, c := range casos {
		w := httptest.NewRecorder()
		metodo := http.MethodGet
		if strings.Contains(c.caminho, "usuarios") {
			metodo = http.MethodPut
		}
		r.ServeHTTP(w, httptest.NewRequest(metodo, c.caminho, nil))
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), c.msg) {
			t.Errorf("%s: %d %s", c.caminho, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/clientes/7/coleta", nil))
	if w.Code != http.StatusOK {
		t.Errorf("id válido recusado: %d", w.Code)
	}
}
