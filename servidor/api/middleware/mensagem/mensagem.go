// Package mensagem tem os casos de uso das mensagens prontas dos motoristas: listar, marcar como enviada e acompanhar.
package mensagem

import (
	"context"
	"time"

	"analisefrota/api/middleware"
	"analisefrota/common/utils"
	modcliente "analisefrota/modules/cliente"
	modmensagem "analisefrota/modules/mensagem"
)

// Mensagem_t reúne o que os casos de uso recebem do controller
type Mensagem_t struct {
	ClienteID int64
	UsuarioID int64
	Dia       string // AAAA-MM-DD; vazio = ontem
	Motorista string
	// Periodo do resumo do gestor: diario, semanal ou mensal (vazio = diário)
	Periodo string
	// Mes da retrospectiva (AAAA-MM; vazio = o mês passado)
	Mes string
	// VerTelefone: quem só lê (leitor) não recebe o telefone dos motoristas
	VerTelefone bool
}

func (m Mensagem_t) dia() string {
	if m.Dia != "" {
		return m.Dia
	}
	return utils.SomarDias(utils.DiaBR(time.Now()), -1)
}

// Listar devolve a mensagem pronta de cada motorista que rodou no dia e se já foi marcada como enviada
func (m Mensagem_t) Listar(ctx context.Context) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Listar(ctx, m.ClienteID, m.dia())
	if err != nil {
		return middleware.RetErro(err)
	}
	if !m.VerTelefone {
		for i := range r {
			r[i].Telefone = ""
		}
	}
	return middleware.RetOkData(r)
}

func (m Mensagem_t) Marcar(ctx context.Context) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Marcar(ctx, m.ClienteID, m.dia(), m.Motorista, m.UsuarioID)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}

func (m Mensagem_t) Desmarcar(ctx context.Context) *middleware.Response_t {
	if err := modmensagem.NewMensagem().Desmarcar(ctx, m.ClienteID, m.dia(), m.Motorista); err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(map[string]bool{"desmarcada": true})
}

// Condutores lista os motoristas do cliente com o telefone de cada um (cadastro em Configurações)
func (m Mensagem_t) Condutores(ctx context.Context) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Condutores(ctx, m.ClienteID)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}

// SalvarTelefone grava o telefone do motorista (vazio apaga)
func (m Mensagem_t) SalvarTelefone(ctx context.Context, telefone string) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	n, err := modmensagem.NewMensagem().SalvarTelefone(ctx, m.ClienteID, m.Motorista, telefone, m.UsuarioID)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(map[string]string{"motorista": m.Motorista, "telefone": n})
}

// Desligar tira o motorista da fila de mensagens e do robô (desligado = true) ou devolve (false)
func (m Mensagem_t) Desligar(ctx context.Context, desligado bool) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	svc := modmensagem.NewMensagem()
	err := svc.Reativar(ctx, m.ClienteID, m.Motorista)
	if desligado {
		err = svc.Desligar(ctx, m.ClienteID, m.Motorista, m.UsuarioID)
	}
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(map[string]any{"motorista": m.Motorista, "desligado": desligado})
}

// Acompanhamento devolve os dias com mensagem enviada ao motorista e se ele melhorou depois no ponto apontado
func (m Mensagem_t) Acompanhamento(ctx context.Context) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Acompanhamento(ctx, m.ClienteID, m.Motorista)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}

// Enviadas devolve, por motorista, as mensagens enviadas: quantas, a nota em cada dia e os indicadores apontados
func (m Mensagem_t) Enviadas(ctx context.Context) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Enviadas(ctx, m.ClienteID)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}

// Desligados lista os motoristas desligados do cliente (a única lista em que eles aparecem), para reativar
func (m Mensagem_t) Desligados(ctx context.Context) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Desligados(ctx, m.ClienteID)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}
