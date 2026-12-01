package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"analisefrota/api/controller"
	"analisefrota/environment"
	"analisefrota/modules/sessao"
	"analisefrota/modules/usuario"
)

// Falha passageira do banco ao conferir a sessão não pode deslogar a pessoa (antes virava 401 e apagava o cookie).
func TestConferirSessaoSoApagaOCookieQuandoOLoginNaoVale(t *testing.T) {
	gin.SetMode(gin.TestMode)
	environment.Cfg = &environment.Config_t{}
	original := identificar
	defer func() { identificar = original }()

	casos := []struct {
		nome         string
		err          error
		apiStatus    int
		paginaStatus int
		apagaCookie  bool
	}{
		{"sessão vencida", sessao.ErrSessaoInvalida, http.StatusUnauthorized, http.StatusFound, true},
		{"pessoa desativada", usuario.ErrInativo, http.StatusForbidden, http.StatusFound, true},
		{"banco fora do ar", errors.New("dial tcp: connection refused"), http.StatusServiceUnavailable, http.StatusServiceUnavailable, false},
		{"login válido", nil, http.StatusOK, http.StatusOK, false},
	}
	for _, c := range casos {
		identificar = func(context.Context, string) (usuario.Usuario_t, error) {
			return usuario.Usuario_t{ID: 1, Papel: usuario.PapelLeitor, Ativo: true}, c.err
		}
		r := gin.New()
		r.GET("/api", autenticar(), func(ctx *gin.Context) { ctx.Status(http.StatusOK) })
		r.GET("/pagina", paginaLogada(), func(ctx *gin.Context) { ctx.Status(http.StatusOK) })
		for _, alvo := range []struct {
			caminho string
			status  int
		}{{"/api", c.apiStatus}, {"/pagina", c.paginaStatus}} {
			req := httptest.NewRequest(http.MethodGet, alvo.caminho, nil)
			req.AddCookie(&http.Cookie{Name: controller.CookieSessao, Value: "x"})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != alvo.status {
				t.Errorf("%s %s: status %d, esperava %d", c.nome, alvo.caminho, w.Code, alvo.status)
			}
			apagou := strings.Contains(w.Header().Get("Set-Cookie"), controller.CookieSessao+"=;")
			if apagou != c.apagaCookie {
				t.Errorf("%s %s: apagou o cookie = %v, esperava %v", c.nome, alvo.caminho, apagou, c.apagaCookie)
			}
		}
	}
}
