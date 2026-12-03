// Package retrospectiva tem os casos de uso do link da retrospectiva para o cliente: gerar, listar, revogar
// e abrir a página pública (sem login, só os números já calculados daquele cliente e período).
package retrospectiva

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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

// Opcoes_t é o que se escolhe no painel ao gerar o link
type Opcoes_t struct {
	Periodo   string
	Dias      int
	ComNomes  bool
	MetaMotor *float64
	Diesel    *float64
	Telas     []string // nil = todas
	// Indicadores: as chaves dos indicadores da tela "Todos os indicadores Gobrax" (nil = todos)
	Indicadores []string
	Projeto     *modmensagem.RetroProjeto_t
	Mensagens   *modmensagem.RetroMensagens_t
}

// extrasLink_t é o JSON guardado no link com o que vem do painel
type extrasLink_t struct {
	Projeto     *modmensagem.RetroProjeto_t   `json:"projeto,omitempty"`
	Mensagens   *modmensagem.RetroMensagens_t `json:"mensagens,omitempty"`
	Indicadores []string                      `json:"indicadores,omitempty"` // os indicadores escolhidos (nil = todos)
}

// Criar gera o link (o token só aparece nesta resposta) de um período já fechado
func (l Link_t) Criar(ctx context.Context, o Opcoes_t) *middleware.Response_t {
	periodo := o.Periodo
	for _, t := range o.Telas {
		if !modmensagem.TelaRetroValida(t) {
			return middleware.RetErro(fmt.Errorf("%w: %q", modmensagem.ErrTelaRetro, t))
		}
	}
	extras := ""
	if o.Indicadores != nil && len(o.Indicadores) == 0 {
		return middleware.RetErro(modmensagem.ErrIndicadorRetro)
	}
	if o.Projeto != nil || o.Mensagens != nil || o.Indicadores != nil {
		j, err := json.Marshal(extrasLink_t{Projeto: o.Projeto, Mensagens: o.Mensagens, Indicadores: o.Indicadores})
		if err != nil {
			return middleware.RetErro(err)
		}
		extras = string(j)
	}
	if _, err := modcliente.NewCliente().Buscar(ctx, l.ClienteID); err != nil {
		return middleware.RetErro(err)
	}
	if p, ok := modmensagem.PeriodoRetro(periodo); ok && !p.Fechado(utils.DiaBR(time.Now())) {
		return middleware.RetErro(modmensagem.ErrMesRetro)
	}
	r, err := retrolink.NewRetrolink().Criar(ctx, retrolink.Novo_t{ClienteID: l.ClienteID, Periodo: periodo, Dias: o.Dias, ComNomes: o.ComNomes,
		MetaMotor: o.MetaMotor, Diesel: o.Diesel, Telas: o.Telas, Extras: extras, UsuarioID: l.UsuarioID})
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

// ParaOCliente aplica as escolhas do link: as telas escolhidas, o que veio do painel (projeto e mensagens), a meta
// de motor ligado parado e o diesel das Regras e, sem nomes, troca cada condutor por "Condutor 1", "Condutor 2"...
// (o mesmo condutor fica com o mesmo número em todas as telas)
func ParaOCliente(r modmensagem.Retrospectiva_t, l retrolink.Link_t) modmensagem.Retrospectiva_t {
	r.Fict = false
	if len(l.Telas) > 0 {
		r.Telas = l.Telas
	}
	if l.Extras != "" {
		var x extrasLink_t
		if err := json.Unmarshal([]byte(l.Extras), &x); err != nil {
			log.Printf("retrospectiva: extras do link %d ilegíveis: %v", l.ID, err)
		} else {
			r.Projeto, r.Mensagens = x.Projeto, x.Mensagens
			if x.Indicadores != nil {
				quer := map[string]bool{}
				for _, k := range x.Indicadores {
					quer[k] = true
				}
				ind := []modmensagem.RetroIndicador_t{}
				for _, i := range r.Indicadores {
					if quer[i.Chave] {
						ind = append(ind, i)
					}
				}
				r.Indicadores = ind
			}
		}
	}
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
