package api

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"analisefrota/api/controller"
	"analisefrota/api/middleware"
	mwauth "analisefrota/api/middleware/auth"
	"analisefrota/environment"
	"analisefrota/modules/sessao"
	"analisefrota/modules/usuario"
)

// identificar diz de quem é o cookie (variável para os testes trocarem o banco)
var identificar = func(ctx context.Context, token string) (usuario.Usuario_t, error) {
	return mwauth.Auth_t{Token: token}.Identificar(ctx)
}

// loginRecusado: a sessão não vale mais (vencida, desconhecida ou pessoa desativada). Outro erro é falha
// passageira (banco fora): responde 503 sem apagar o cookie, para ninguém ser deslogado por isso.
func loginRecusado(err error) bool {
	return errors.Is(err, sessao.ErrSessaoInvalida) || errors.Is(err, usuario.ErrInativo)
}

const msgSemConferir = "não foi possível conferir o login agora; tente de novo em instantes"

// autenticar exige um login válido (cookie de sessão) e guarda quem é no contexto
func autenticar() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie(controller.CookieSessao)
		u, err := identificar(c.Request.Context(), token)
		if err != nil && !loginRecusado(err) {
			logrus.Errorf("login: conferir a sessão: %v", err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"ok": false, "erro": msgSemConferir})
			return
		}
		if err != nil {
			status := http.StatusUnauthorized
			if errors.Is(err, usuario.ErrInativo) {
				status = http.StatusForbidden
			}
			controller.LimparCookieSessao(c)
			c.AbortWithStatusJSON(status, gin.H{"ok": false, "erro": "entre na plataforma para continuar"})
			return
		}
		controller.GuardarUsuario(c, controller.UsuarioCtx_t{ID: u.ID, Nome: u.Nome, Email: u.Email, Papel: u.Papel})
		c.Next()
	}
}

// paginaLogada serve a tela só para quem tem login válido; sem login, volta para a tela de entrada
func paginaLogada() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie(controller.CookieSessao)
		_, err := identificar(c.Request.Context(), token)
		if err != nil && !loginRecusado(err) {
			logrus.Errorf("login: conferir a sessão: %v", err)
			c.Header("Retry-After", "5")
			c.String(http.StatusServiceUnavailable, "Não foi possível conferir o login agora. Recarregue a página em instantes.")
			c.Abort()
			return
		}
		if err != nil {
			controller.LimparCookieSessao(c)
			c.Redirect(http.StatusFound, "/")
			c.Abort()
			return
		}
		c.Next()
	}
}

// exigirPapel deixa passar só os perfis listados (vem depois de autenticar)
func exigirPapel(papeis ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(papeis, controller.UsuarioLogado(c).Papel) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"ok": false, "erro": middleware.ErrSemPermissao.Error()})
			return
		}
		c.Next()
	}
}

// exigirCabecalhoApp: pedidos que mudam algo precisam do cabeçalho X-Requisicao, que só a própria plataforma manda.
// Junto com o cookie SameSite=Strict, impede que outro site faça pedidos em nome de quem está logado (CSRF).
func exigirCabecalhoApp() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && c.GetHeader("X-Requisicao") != "plataforma" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"ok": false, "erro": "pedido recusado: use a própria plataforma"})
			return
		}
		c.Next()
	}
}

// cabecalhosSeguranca: a página só carrega o que vem do próprio servidor e não pode ser embutida em outro site
func cabecalhosSeguranca() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		// a única origem externa é a fonte Inter (Google Fonts), usada pelo CSS das telas
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		if environment.Cfg.Servidor.HTTPS() {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		c.Next()
	}
}

// cors libera o navegador só para as origens configuradas em ORIGENS_PERMITIDAS
func cors() gin.HandlerFunc {
	origens := environment.Cfg.Servidor.OrigensPermitidas
	return func(c *gin.Context) {
		if o := c.GetHeader("Origin"); o != "" && slices.Contains(origens, o) {
			c.Header("Access-Control-Allow-Origin", o)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Content-Type, X-Requisicao")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
