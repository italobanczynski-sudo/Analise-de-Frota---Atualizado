// Package middleware tem os casos de uso: orquestram os módulos e montam a resposta.
package middleware

import (
	"errors"
	"net/http"

	"github.com/sirupsen/logrus"

	"analisefrota/adapters/gobraxapi"
	"analisefrota/modules/base"
	"analisefrota/modules/cliente"
	"analisefrota/modules/coleta"
	"analisefrota/modules/diario"
	"analisefrota/modules/mensagem"
	"analisefrota/modules/premiacao"
	"analisefrota/modules/retrolink"
	"analisefrota/modules/sessao"
	"analisefrota/modules/trajeto"
	"analisefrota/modules/usuario"
)

type Response_t struct {
	Status int
	Data   any
	Erro   string
}

func RetOkData(data any) *Response_t { return &Response_t{Status: http.StatusOK, Data: data} }

func RetCriado(data any) *Response_t { return &Response_t{Status: http.StatusCreated, Data: data} }

func RetAceito(data any) *Response_t { return &Response_t{Status: http.StatusAccepted, Data: data} }

func RetFail(status int, msg string) *Response_t { return &Response_t{Status: status, Erro: msg} }

// erros que o usuário pode corrigir: a mensagem vai como está
var (
	errosDeEntrada = []error{
		cliente.ErrNomeVazio, cliente.ErrNomeLongo, cliente.ErrTokenVazio, cliente.ErrTokenEstranho, cliente.ErrSemToken, cliente.ErrTokenRecusado,
		base.ErrValorContrato, base.ErrQtdContrato, base.ErrUFDiesel,
		diario.ErrDiaInvalido, diario.ErrPeriodoInvertido, diario.ErrPeriodoLongo, premiacao.ErrMesInvalido, coleta.ErrDiasColeta,
		usuario.ErrNome, usuario.ErrEmail, usuario.ErrPapel, usuario.ErrSenhaFraca, usuario.ErrSenhaLonga, usuario.ErrConviteInvalido,
		usuario.ErrCodigoInvalido, base.ErrColecao, base.ErrID, base.ErrDados, base.ErrGrande,
		mensagem.ErrDiaFuturo, mensagem.ErrMotoristaSemDia, mensagem.ErrTelefone, mensagem.ErrSemMotorista,
		mensagem.ErrGestorNome, mensagem.ErrGestorTelefone, mensagem.ErrGestorSecao, mensagem.ErrGestorFrequencia, mensagem.ErrMesRetro, retrolink.ErrPeriodo, retrolink.ErrDias,
		mensagem.ErrTelaRetro, mensagem.ErrIndicadorRetro, retrolink.ErrTelas, retrolink.ErrExtras,
		trajeto.ErrPlaca, trajeto.ErrDia, trajeto.ErrDiaFuturo, trajeto.ErrDiaAntigo, trajeto.ErrHoras, trajeto.ErrPlacas,
	}
	errosNaoAutenticado = []error{usuario.ErrLogin, sessao.ErrSessaoInvalida, ErrMuitasTentativas}
	errosProibido       = []error{usuario.ErrInativo, usuario.ErrDominio, ErrSemPermissao}
	errosNaoEncontrado  = []error{cliente.ErrNaoEncontrado, usuario.ErrNaoEncontrado, mensagem.ErrNaoMarcada, mensagem.ErrGestorNaoEncontr, retrolink.ErrNaoEncontr, retrolink.ErrLinkInvalido, gobraxapi.ErrVeiculoNaoEncontrado}
	// serviço externo fora do ar ou mal configurado: a mensagem diz o que acertar
	errosIndisponivel = []error{gobraxapi.ErrTokenInvalido, gobraxapi.ErrSemAcesso, gobraxapi.ErrLimite}
	errosConflito     = []error{mensagem.ErrTelefoneRepetido, mensagem.ErrMotoristaDesligado, cliente.ErrNomeRepetido, coleta.ErrEmAndamento, usuario.ErrEmailRepetido, usuario.ErrUltimoAdmin, usuario.ErrExcluirASiMesmo}

	ErrSemPermissao     = errors.New("seu perfil não permite esta ação; fale com um administrador")
	ErrMuitasTentativas = errors.New("muitas tentativas de entrar; espere 15 minutos e tente de novo")
)

// RetErro traduz o erro de um módulo na resposta certa; erro inesperado vai para o log e não para o usuário
func RetErro(err error) *Response_t {
	for _, grupo := range []struct {
		lista  []error
		status int
	}{{errosDeEntrada, http.StatusBadRequest}, {errosNaoAutenticado, http.StatusUnauthorized}, {errosProibido, http.StatusForbidden},
		{errosNaoEncontrado, http.StatusNotFound}, {errosConflito, http.StatusConflict}, {errosIndisponivel, http.StatusServiceUnavailable}} {
		for _, e := range grupo.lista {
			if errors.Is(err, e) {
				return RetFail(grupo.status, err.Error())
			}
		}
	}
	logrus.Errorf("erro inesperado: %v", err)
	return RetFail(http.StatusInternalServerError, "erro interno; veja o log do servidor")
}
