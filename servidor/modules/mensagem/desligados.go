package mensagem

import (
	"context"
	"errors"
	"time"

	"analisefrota/modules/diario"
	"analisefrota/modules/premiacao"
)

// Motorista desligado sai da plataforma: não aparece nas listas de motoristas e condutores, nas mensagens (nem no
// robô), na premiação e nos rankings que o painel monta com os dados do servidor, e não pode ter mensagem marcada.
// Os totais da frota e de cada veículo continuam com o que ele rodou (o veículo rodou de verdade): nas linhas por
// veículo só o nome dele é apagado. A lista dos desligados (para reativar) é GET .../condutores/desligados.

var ErrMotoristaDesligado = errors.New("este motorista está desligado do cliente; reative-o em Telefones dos condutores para voltar a mandar mensagens")

// Desligado_t é um motorista desligado do cliente, para a lista de reativação
type Desligado_t struct {
	Motorista   string    `json:"motorista"`
	DesligadoEm time.Time `json:"desligado_em"`
}

// Desligados lista os motoristas desligados do cliente, em ordem alfabética
func (m *mensagem_t) Desligados(ctx context.Context, clienteID int64) ([]Desligado_t, error) {
	l, err := m.d.listarDesligados(ctx, clienteID)
	if err != nil {
		return nil, err
	}
	out := make([]Desligado_t, 0, len(l))
	for _, d := range l {
		out = append(out, Desligado_t{Motorista: d.Motorista, DesligadoEm: d.DesligadoEm})
	}
	return out, nil
}

// Filtro_t tira os desligados dos dados que o servidor entrega (chaves pela ChaveMotorista)
type Filtro_t map[string]bool

// NovoFiltro monta o filtro a partir da lista de desligados
func NovoFiltro(l []Desligado_t) Filtro_t {
	f := Filtro_t{}
	for _, d := range l {
		if k := ChaveMotorista(d.Motorista); k != "" {
			f[k] = true
		}
	}
	return f
}

// Desligado diz se o nome é de um motorista desligado
func (f Filtro_t) Desligado(nome string) bool { return f[ChaveMotorista(nome)] }

// Motoristas tira as linhas por vínculo (registros_motoristas) dos desligados
func (f Filtro_t) Motoristas(regs []diario.Registro_t) []diario.Registro_t {
	if len(f) == 0 {
		return regs
	}
	out := make([]diario.Registro_t, 0, len(regs))
	for _, r := range regs {
		if !f.Desligado(r.Motorista) {
			out = append(out, r)
		}
	}
	return out
}

// Veiculos mantém as linhas por veículo (km, litros e indicadores continuam nos totais da frota) e apaga só o nome
// do motorista desligado
func (f Filtro_t) Veiculos(regs []diario.Registro_t) []diario.Registro_t {
	if len(f) == 0 {
		return regs
	}
	for i := range regs {
		if f.Desligado(regs[i].Motorista) {
			regs[i].Motorista = ""
		}
	}
	return regs
}

// Premiacoes tira a premiação dos desligados
func (f Filtro_t) Premiacoes(ps []premiacao.Premiacao_t) []premiacao.Premiacao_t {
	if len(f) == 0 {
		return ps
	}
	out := make([]premiacao.Premiacao_t, 0, len(ps))
	for _, p := range ps {
		if !f.Desligado(p.Motorista) {
			out = append(out, p)
		}
	}
	return out
}
