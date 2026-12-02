// Package retrospectiva tem os casos de uso do link da retrospectiva para o cliente: gerar, listar, revogar
// e abrir a página pública (sem login, só os números já calculados daquele cliente e período).
package retrospectiva

import (
	"context"
	"fmt"
	"time"

	"analisefrota/api/middleware"
	"analisefrota/common/utils"
	modcliente "analisefrota/modules/cliente"
	modmensagem "analisefrota/modules/mensagem"
	"analisefrota/modules/retrolink"
)

// Link_t reúne o que os casos de uso recebem do controller
type Link_t struct {
	ClienteID int64
	UsuarioID int64
}

// Criar gera o link (o token só aparece nesta resposta) de um período já fechado
func (l Link_t) Criar(ctx context.Context, periodo string, dias int, comNomes bool, metaMotor, diesel *float64) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, l.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	if p, ok := modmensagem.PeriodoRetro(periodo); ok && !p.Fechado(utils.DiaBR(time.Now())) {
		return middleware.RetErro(modmensagem.ErrMesRetro)
	}
	r, err := retrolink.NewRetrolink().Criar(ctx, retrolink.Novo_t{ClienteID: l.ClienteID, Periodo: periodo, Dias: dias, ComNomes: comNomes,
		MetaMotor: metaMotor, Diesel: diesel, UsuarioID: l.UsuarioID})
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}

// Listar devolve os links do cliente (sem o token)
func (l Link_t) Listar(ctx context.Context) *middleware.Response_t {
	if _, err := modcliente.NewCliente().Buscar(ctx, l.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	r, err := retrolink.NewRetrolink().Listar(ctx, l.ClienteID)
	if err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(r)
}

// Revogar desliga o link: quem abrir depois vê "link vencido ou revogado"
func (l Link_t) Revogar(ctx context.Context, id int64) *middleware.Response_t {
	if err := retrolink.NewRetrolink().Revogar(ctx, l.ClienteID, id); err != nil {
		return middleware.RetErro(err)
	}
	return middleware.RetOkData(map[string]bool{"revogado": true})
}

// Publica confere o token e devolve os números da retrospectiva daquele link (retrolink.ErrLinkInvalido se não vale)
func Publica(ctx context.Context, token string) (modmensagem.Retrospectiva_t, error) {
	l, err := retrolink.NewRetrolink().Abrir(ctx, token)
	if err != nil {
		return modmensagem.Retrospectiva_t{}, err
	}
	c, err := modcliente.NewCliente().Buscar(ctx, l.ClienteID)
	if err != nil {
		return modmensagem.Retrospectiva_t{}, err
	}
	r, err := modmensagem.NewMensagem().Retrospectiva(ctx, l.ClienteID, c.Nome, l.Periodo)
	if err != nil {
		return modmensagem.Retrospectiva_t{}, err
	}
	return ParaOCliente(r, l), nil
}

// ParaOCliente aplica as escolhas do link: a meta de motor ligado parado e o diesel das Regras e, sem nomes,
// troca cada condutor por "Condutor 1", "Condutor 2"... (o mesmo condutor fica com o mesmo número em todas as telas)
func ParaOCliente(r modmensagem.Retrospectiva_t, l retrolink.Link_t) modmensagem.Retrospectiva_t {
	r.Fict = false
	if r.Mlp != nil && l.MetaMotor != nil {
		mlp := *r.Mlp
		mlp.Meta = l.MetaMotor
		r.Mlp = &mlp
	}
	if r.Consumo != nil && l.Diesel != nil && *l.Diesel > 0 {
		c := *r.Consumo
		c.Diesel = l.Diesel
		r.Consumo = &c
	}
	if l.ComNomes {
		return r
	}
	num := map[string]string{}
	anon := func(nome string) string {
		if nome == "" {
			return ""
		}
		if v, ok := num[nome]; ok {
			return v
		}
		num[nome] = fmt.Sprintf("Condutor %d", len(num)+1)
		return num[nome]
	}
	if r.Top != nil {
		top := make([]modmensagem.RetroNome_t, len(r.Top))
		for i, t := range r.Top {
			top[i] = modmensagem.RetroNome_t{Nome: anon(t.Nome), Nota: t.Nota}
		}
		r.Top = top
	}
	if r.Destaques != nil {
		dest := make([]modmensagem.RetroDestaque_t, len(r.Destaques))
		for i, d := range r.Destaques {
			d.Nome = anon(d.Nome)
			dest[i] = d
		}
		r.Destaques = dest
	}
	if r.Evolucao != nil {
		e := *r.Evolucao
		e.Nome = anon(e.Nome)
		r.Evolucao = &e
	}
	return r
}
