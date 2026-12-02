package mensagem

import (
	"context"

	"analisefrota/api/middleware"
	modcliente "analisefrota/modules/cliente"
	modmensagem "analisefrota/modules/mensagem"
)

// Gestor devolve o compilado da frota no dia para o gestor; quem só lê (leitor) recebe sem os telefones
func (m Mensagem_t) Gestor(ctx context.Context) *middleware.Response_t {
	c, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID)
	if err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Gestor(ctx, m.ClienteID, c.Nome, m.dia(), m.Periodo)
	if err != nil {
		return middleware.RetErro(err)
	}
	if !m.VerTelefone {
		for i := range r.Gestores {
			r.Gestores[i].Telefone = ""
		}
	}
	return middleware.RetOkData(r)
}

// Gestores lista os gestores do cliente (Configurações)
func (m Mensagem_t) Gestores(ctx context.Context) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	r, err := modmensagem.NewMensagem().Gestores(ctx, m.ClienteID)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}

// SalvarGestor cadastra o gestor do cliente com o que ele recebe (secoes vazio = tudo) e quando (frequencias vazio = diário)
func (m Mensagem_t) SalvarGestor(ctx context.Context, nome, telefone string, secoes, frequencias []string) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	n, err := modmensagem.NewMensagem().SalvarGestor(ctx, m.ClienteID, nome, telefone, secoes, frequencias, m.UsuarioID)
	if err != nil {
		return middleware.RetErro(err)
	}
	gravadas, _ := modmensagem.GravarSecoes(secoes)
	freq, _ := modmensagem.GravarFrequencias(frequencias)
	return middleware.RetOkData(map[string]any{"nome": nome, "telefone": n, "secoes": modmensagem.LerSecoes(gravadas), "frequencias": modmensagem.LerFrequencias(freq)})
}

// SecoesGestor devolve as partes do resumo do gestor que podem ser escolhidas
func SecoesGestor() *middleware.Response_t {
	return middleware.RetOkData(modmensagem.Secoes())
}

// ApagarGestor tira o gestor do cliente
func (m Mensagem_t) ApagarGestor(ctx context.Context, telefone string) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	if err := modmensagem.NewMensagem().ApagarGestor(ctx, m.ClienteID, telefone); err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(map[string]bool{"apagado": true})
}

// MarcarGestor registra o compilado do dia como enviado ao gestor
func (m Mensagem_t) MarcarGestor(ctx context.Context, telefone string) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, m.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	if err := modmensagem.NewMensagem().MarcarGestor(ctx, m.ClienteID, m.dia(), m.Periodo, telefone, m.UsuarioID); err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(map[string]any{"dia": m.dia(), "enviada": true})
}
