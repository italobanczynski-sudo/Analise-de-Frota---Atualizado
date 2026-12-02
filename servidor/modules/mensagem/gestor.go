package mensagem

import (
	"context"
	"errors"
	"strings"
	"time"

	"analisefrota/common/utils"
	"analisefrota/modules/mensagem/mensagem_repo"
	"analisefrota/modules/premiacao"
)

var (
	ErrGestorNome       = errors.New("o nome do gestor pode ter no máximo 80 caracteres")
	ErrGestorTelefone   = errors.New("informe o telefone do gestor")
	ErrGestorNaoEncontr = errors.New("este telefone não está cadastrado como gestor do cliente")
)

// Gestor monta o compilado da frota no dia (até ontem) e a lista de gestores com o texto de cada um
func (m *mensagem_t) Gestor(ctx context.Context, clienteID int64, cliente, dia string) (MensagemGestor_t, error) {
	if dia >= utils.DiaBR(m.d.Agora()) {
		return MensagemGestor_t{}, ErrDiaFuturo
	}
	res, err := m.resumos(ctx, clienteID, dia)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	desligados, err := m.desligados(ctx, clienteID)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	ativos := make([]Resumo_t, 0, len(res))
	for _, r := range res {
		if !desligados[ChaveMotorista(r.Motorista)] {
			ativos = append(ativos, r)
		}
	}
	veic, err := m.d.Diario.Listar(ctx, clienteID, utils.SomarDias(dia, -DiasComparacao), dia)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	mes := dia[:7]
	atual, err := m.premiacaoAtiva(ctx, clienteID, mes, desligados)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	anterior, err := m.premiacaoAtiva(ctx, clienteID, MesAnterior(mes), desligados)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	parcial := mes == utils.DiaBR(m.d.Agora())[:7]
	f := MontarFrota(cliente, dia, veic, ativos, atual, anterior, parcial)
	out := MensagemGestor_t{ResumoFrota_t: f, Texto: f.TextoGestor(""), Gestores: []GestorEnvio_t{}}
	if m.d.Gestores == nil {
		return out, nil
	}
	gs, err := m.d.Gestores.Listar(ctx, clienteID)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	marcas, err := m.d.Gestores.EnviadasDia(ctx, clienteID, dia)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	quando := map[string]string{}
	for _, e := range marcas {
		quando[e.Telefone] = e.MarcadoEm.Format(time.RFC3339)
	}
	for _, g := range gs {
		e := GestorEnvio_t{Nome: g.Nome, Telefone: g.Telefone, Texto: f.TextoGestor(g.Nome)}
		if q, ok := quando[g.Telefone]; ok {
			e.Enviada = &q
		}
		out.Gestores = append(out.Gestores, e)
	}
	return out, nil
}

func (m *mensagem_t) premiacaoAtiva(ctx context.Context, clienteID int64, mes string, desligados map[string]bool) ([]premiacao.Premiacao_t, error) {
	l, err := m.d.Premiacao.Listar(ctx, clienteID, mes)
	if err != nil {
		return nil, err
	}
	out := l[:0:0]
	for _, p := range l {
		if !desligados[ChaveMotorista(p.Motorista)] {
			out = append(out, p)
		}
	}
	return out, nil
}

// Gestores lista os gestores do cliente
func (m *mensagem_t) Gestores(ctx context.Context, clienteID int64) ([]GestorEnvio_t, error) {
	out := []GestorEnvio_t{}
	if m.d.Gestores == nil {
		return out, nil
	}
	gs, err := m.d.Gestores.Listar(ctx, clienteID)
	if err != nil {
		return nil, err
	}
	for _, g := range gs {
		out = append(out, GestorEnvio_t{Nome: g.Nome, Telefone: g.Telefone})
	}
	return out, nil
}

// SalvarGestor cadastra o gestor (o mesmo telefone troca o nome) e devolve o telefone como ficou gravado
func (m *mensagem_t) SalvarGestor(ctx context.Context, clienteID int64, nome, telefone string, usuarioID int64) (string, error) {
	nome = strings.Join(strings.Fields(nome), " ")
	if len([]rune(nome)) > 80 {
		return "", ErrGestorNome
	}
	n, err := NormalizarTelefone(telefone)
	if err != nil {
		return "", err
	}
	if n == "" {
		return "", ErrGestorTelefone
	}
	if m.d.Gestores == nil {
		return "", ErrGestorTelefone
	}
	var por *int64
	if usuarioID > 0 {
		por = &usuarioID
	}
	return n, m.d.Gestores.Salvar(ctx, mensagem_repo.GestorRow_t{ClienteID: clienteID, Telefone: n, Nome: nome, AtualizadoPor: por})
}

// ApagarGestor tira o gestor do cliente
func (m *mensagem_t) ApagarGestor(ctx context.Context, clienteID int64, telefone string) error {
	n, err := NormalizarTelefone(telefone)
	if err != nil {
		return err
	}
	if n == "" || m.d.Gestores == nil {
		return ErrGestorTelefone
	}
	return m.d.Gestores.Apagar(ctx, clienteID, n)
}

// MarcarGestor registra o compilado do dia como enviado ao gestor (só telefone cadastrado)
func (m *mensagem_t) MarcarGestor(ctx context.Context, clienteID int64, dia, telefone string, usuarioID int64) error {
	if dia >= utils.DiaBR(m.d.Agora()) {
		return ErrDiaFuturo
	}
	n, err := NormalizarTelefone(telefone)
	if err != nil {
		return err
	}
	if n == "" || m.d.Gestores == nil {
		return ErrGestorTelefone
	}
	gs, err := m.d.Gestores.Listar(ctx, clienteID)
	if err != nil {
		return err
	}
	for _, g := range gs {
		if g.Telefone == n {
			var por *int64
			if usuarioID > 0 {
				por = &usuarioID
			}
			return m.d.Gestores.MarcarEnviada(ctx, mensagem_repo.GestorEnviadaRow_t{ClienteID: clienteID, Dia: dia, Telefone: n, MarcadoPor: por})
		}
	}
	return ErrGestorNaoEncontr
}
