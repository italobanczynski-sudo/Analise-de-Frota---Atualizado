package web

import (
	"bytes"
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"
)

// A página pública da retrospectiva só tem o próprio script e estilo e as fontes do Google: não chama nenhuma API
// (os números já vêm dentro do HTML) e não pode ser aberta dentro de outro site.
const cspRetro = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline' https://fonts.googleapis.com; " +
	"font-src https://fonts.gstatic.com; img-src data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

var blocoRetro = regexp.MustCompile(`(?s)/\*RETRO_DATA_START\*/.*?/\*RETRO_DATA_END\*/`)

func cabecalhosRetro(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Security-Policy", cspRetro)
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("X-Robots-Tag", "noindex, nofollow")
	c.Header("X-Content-Type-Options", "nosniff")
}

// RetrospectivaHTML monta a página: o template (painel-v2/src/retrospectiva.html, copiado pelo Dockerfile) com o
// bloco de dados trocado pelos números. json.Marshal já escapa <, > e & (vira < etc.), então nada fecha o <script>.
func RetrospectivaHTML(tpl []byte, dados any, cliente, mes string, ano int) ([]byte, error) {
	j, err := json.Marshal(dados)
	if err != nil {
		return nil, err
	}
	titulo := html.EscapeString("Retrospectiva " + cliente + " · " + mes + " " + strconv.Itoa(ano))
	desc := html.EscapeString("O mês da frota em telas: nota, faixa verde, consumo, destaques e o ponto de atenção.")
	head := `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">` +
		`<meta name="robots" content="noindex, nofollow"><meta name="referrer" content="no-referrer">` +
		`<meta property="og:title" content="` + titulo + `"><meta property="og:description" content="` + desc + `">` +
		`<meta property="og:type" content="website">`
	corpo := blocoRetro.ReplaceAllFunc(tpl, func([]byte) []byte {
		return append(append([]byte("/*RETRO_DATA_START*/"), j...), "/*RETRO_DATA_END*/"...)
	})
	corpo = bytes.Replace(corpo, []byte("<title>Retrospectiva Gobrax</title>"), []byte("<title>"+titulo+"</title>"), 1)
	return append([]byte(head), corpo...), nil
}

// Retrospectiva responde a página pública com os números do link
func Retrospectiva(c *gin.Context, dados any, cliente, mes string, ano int) {
	tpl, _ := painel.ReadFile("painel/retrospectiva.html")
	if len(tpl) == 0 {
		RetrospectivaIndisponivel(c, http.StatusServiceUnavailable, "a retrospectiva não está incluída nesta versão do servidor")
		return
	}
	pg, err := RetrospectivaHTML(tpl, dados, cliente, mes, ano)
	if err != nil {
		RetrospectivaIndisponivel(c, http.StatusInternalServerError, "não foi possível montar a retrospectiva agora")
		return
	}
	cabecalhosRetro(c)
	c.Data(http.StatusOK, "text/html; charset=utf-8", pg)
}

// RetrospectivaIndisponivel é a página amigável de link vencido, revogado ou inexistente (sem dizer qual: não ajuda a adivinhar)
func RetrospectivaIndisponivel(c *gin.Context, status int, msg string) {
	cabecalhosRetro(c)
	pg := `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<meta name="robots" content="noindex, nofollow"><title>Retrospectiva indisponível</title><style>` +
		// Eixo, o design system da Gobrax: fundo cinza, card branco com hairline, título em tinta principal
		`body{margin:0;min-height:100vh;display:grid;place-items:center;background:#F1F3F4;color:#3C4043;font:13.5px/1.55 -apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif}` +
		`main{box-sizing:border-box;width:min(420px,calc(100% - 32px));padding:24px;background:#fff;border:1px solid #E3E6E8;border-radius:12px}` +
		`h1{font-size:18px;line-height:1.3;letter-spacing:-.01em;margin:0 0 8px;color:#202124}p{margin:0}p+p{color:#5F6368;font-size:12px}` +
		`</style></head><body><main><h1>Retrospectiva indisponível</h1><p>` + html.EscapeString(msg) +
		`.</p><p style="margin-top:12px">Peça um link novo para quem enviou.</p></main></body></html>`
	c.Data(status, "text/html; charset=utf-8", []byte(pg))
}
