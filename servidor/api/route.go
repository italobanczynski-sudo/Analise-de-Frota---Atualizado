package api

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	ctauth "analisefrota/api/controller/auth"
	ctbase "analisefrota/api/controller/base"
	ctcliente "analisefrota/api/controller/cliente"
	ctcoleta "analisefrota/api/controller/coleta"
	ctfrota "analisefrota/api/controller/frota"
	ctmapa "analisefrota/api/controller/mapa"
	ctmensagem "analisefrota/api/controller/mensagem"
	ctretro "analisefrota/api/controller/retrospectiva"
	ctusuario "analisefrota/api/controller/usuario"
	"analisefrota/api/web"
	"analisefrota/modules/usuario"
)

// GetRoutes registra todas as rotas do servidor
func GetRoutes(r *gin.Engine) {
	// público e sem credencial: o painel confere aqui se há versão nova no ar, e o GitHub Actions mantém o servidor acordado
	r.GET("/saude", func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		// versao: o commit publicado (o Render informa em RENDER_GIT_COMMIT), para conferir se a última mudança já está no ar
		versao := os.Getenv("RENDER_GIT_COMMIT")
		if len(versao) > 7 {
			versao = versao[:7]
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "versao": versao})
	})

	// telas
	r.GET("/", web.Pagina("entrar.html"))
	r.GET("/convite", web.Pagina("convite.html"))
	r.GET("/plataforma", web.Pagina("plataforma.html"))
	// link da retrospectiva do mês para o cliente: sem login, o token (aleatório, com validade e revogável) é o acesso
	r.GET("/retrospectiva/:token", ctretro.Publica)
	r.StaticFS("/estatico", web.Estatico())
	// navegadores pedem /favicon.ico por conta própria: vai para o ícone da Gobrax
	r.GET("/favicon.ico", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/estatico/icone.svg") })
	// painel (painel-v2): só com login; sem sessão volta para a tela de entrada
	r.GET("/painel", paginaLogada(), web.Painel())
	// o painel clássico saiu: links antigos vão para o painel
	r.GET("/painel/classico", func(c *gin.Context) { c.Redirect(http.StatusFound, "/painel") })
	// fundo do mapa do painel, buscado pelo servidor no OpenStreetMap (só logado)
	r.GET("/mapa/:z/:x/:y", autenticar(), ctmapa.Imagem)

	// login (sem sessão)
	pub := r.Group("/api/v1/auth", exigirCabecalhoApp())
	pub.POST("/entrar", ctauth.Entrar)
	pub.POST("/convite", ctauth.AceitarConvite)
	pub.POST("/sair", ctauth.Sair)
	pub.POST("/codigo", ctauth.SolicitarCodigo)
	pub.POST("/codigo/confirmar", ctauth.ConfirmarCodigo)

	// qualquer pessoa logada
	v1 := r.Group("/api/v1", exigirCabecalhoApp(), autenticar())
	v1.GET("/auth/eu", ctauth.Eu)
	v1.GET("/clientes", ctcliente.Listar)
	// checklist de implantação: o que falta para cada cliente ser acompanhado (token, busca, histórico, contrato...)
	v1.GET("/clientes/implantacao", ctcliente.ImplantacaoTodos)
	v1.GET("/clientes/:id/implantacao", ctcliente.Implantacao)
	v1.GET("/clientes/:id/coleta", ctcoleta.Situacao)
	v1.GET("/clientes/:id/registros", ctfrota.Registros)
	v1.GET("/clientes/:id/odometros", ctfrota.Odometros)
	v1.GET("/clientes/:id/premiacoes", ctfrota.Premiacoes)
	v1.GET("/clientes/:id/trajeto", ctfrota.Trajeto)
	v1.GET("/clientes/:id/ao-vivo", ctfrota.AoVivo)
	v1.GET("/clientes/:id/mensagens", ctmensagem.Listar)
	v1.GET("/clientes/:id/mensagens/acompanhamento", ctmensagem.Acompanhamento)
	v1.GET("/clientes/:id/mensagens/enviadas", ctmensagem.Enviadas)
	// compilado da frota para o gestor (o leitor recebe sem os telefones)
	v1.GET("/clientes/:id/mensagens/gestor", ctmensagem.Gestor)
	// o que pode ser escolhido para cada gestor receber
	v1.GET("/mensagens/gestor/secoes", ctmensagem.SecoesGestor)
	v1.GET("/clientes/:id/retrospectiva", ctmensagem.Retrospectiva)
	v1.GET("/painel/dados", ctbase.Dados)
	v1.GET("/base/:colecao", ctbase.Listar)

	// colaborador e administrador
	colab := v1.Group("", exigirPapel(usuario.PapelAdmin, usuario.PapelColaborador))
	colab.POST("/clientes/:id/coleta", ctcoleta.Iniciar)
	// contrato e estado do diesel do cliente (o mesmo documento de premissas que o painel usa)
	colab.PUT("/clientes/:id/premissas", ctcliente.SalvarPremissas)
	// mensagens dos motoristas: quem manda pelo WhatsApp marca como enviada
	colab.PUT("/clientes/:id/mensagens/enviada", ctmensagem.Marcar)
	colab.DELETE("/clientes/:id/mensagens/enviada", ctmensagem.Desmarcar)
	// telefone do motorista para a fila de envio (o painel abre a conversa no WhatsApp; não há envio automático)
	colab.PUT("/clientes/:id/mensagens/telefone", ctmensagem.Telefone)
	colab.GET("/clientes/:id/condutores", ctmensagem.Condutores)
	// condutor desligado: sai da fila de mensagens e do robô (desligado=false reativa)
	colab.PUT("/clientes/:id/condutores/desligado", ctmensagem.Desligado)
	// lista dos desligados (eles saem de condutores, mensagens, premiação e dos motoristas do painel), para reativar
	colab.GET("/clientes/:id/condutores/desligados", ctmensagem.Desligados)
	// gestores da frota: recebem o compilado diário da frota (robô e painel)
	colab.GET("/clientes/:id/gestores", ctmensagem.Gestores)
	colab.PUT("/clientes/:id/gestores", ctmensagem.SalvarGestor)
	colab.DELETE("/clientes/:id/gestores", ctmensagem.ApagarGestor)
	colab.PUT("/clientes/:id/mensagens/gestor/enviada", ctmensagem.MarcarGestor)
	colab.GET("/clientes/:id/retrospectiva/links", ctretro.Links)
	colab.POST("/clientes/:id/retrospectiva/links", ctretro.CriarLink)
	colab.DELETE("/clientes/:id/retrospectiva/links/:link", ctretro.RevogarLink)
	// base do painel: o leitor só lê (como o Leitor do Artifact); colaborador e admin gravam
	colab.PUT("/base/:colecao/:doc", ctbase.Gravar)
	colab.POST("/base/:colecao", ctbase.Criar)
	colab.DELETE("/base/:colecao/:doc", ctbase.Apagar)

	// só administrador
	adm := v1.Group("", exigirPapel(usuario.PapelAdmin))
	adm.POST("/clientes", ctcliente.Criar)
	// confere o token na API Gobrax sem gravar nada (tela de cadastro)
	adm.POST("/clientes/verificar-token", ctcliente.ConferirToken)
	adm.PUT("/clientes/:id/token", ctcliente.SalvarToken)
	adm.DELETE("/clientes/:id", ctcliente.Excluir)
	adm.GET("/usuarios", ctusuario.Listar)
	adm.POST("/usuarios", ctusuario.Criar)
	adm.POST("/usuarios/:id/convite", ctusuario.NovoConvite)
	adm.PUT("/usuarios/:id", ctusuario.Alterar)
	adm.DELETE("/usuarios/:id", ctusuario.Excluir)
}
