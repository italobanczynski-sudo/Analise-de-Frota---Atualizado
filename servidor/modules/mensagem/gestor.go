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
	ErrGestorSecao      = errors.New("parte do resumo do gestor desconhecida")
)

// Secoes devolve as partes do resumo do gestor que podem ser escolhidas, na ordem da mensagem
func Secoes() []Secao_t { return append([]Secao_t{}, SecoesGestor...) }

// Gestor monta o compilado da frota no último período completo do tipo (diario, semanal, mensal; vazio = diário)
// até o dia de referência (até ontem), e a lista dos gestores com essa frequência, com o texto de cada um
func (m *mensagem_t) Gestor(ctx context.Context, clienteID int64, cliente, dia, tipo string) (MensagemGestor_t, error) {
	if dia >= utils.DiaBR(m.d.Agora()) {
		return MensagemGestor_t{}, ErrDiaFuturo
	}
	p, err := PeriodoGestor(tipo, dia)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	regs, err := m.registrosMotoristas(ctx, clienteID, p.AntIni, p.Fim)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	notas, err := m.notas(ctx, clienteID, p.Fim)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	desligados, err := m.desligados(ctx, clienteID)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	ativos := []Resumo_t{}
	for _, r := range MontarResumosPeriodo(p, regs, notas) {
		if !desligados[ChaveMotorista(r.Motorista)] {
			ativos = append(ativos, r)
		}
	}
	veic, err := m.d.Diario.Listar(ctx, clienteID, p.AntIni, p.Fim)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	mes := p.Fim[:7]
	atual, err := m.premiacaoAtiva(ctx, clienteID, mes, desligados)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	anterior, err := m.premiacaoAtiva(ctx, clienteID, MesAnterior(mes), desligados)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	parcial := mes == utils.DiaBR(m.d.Agora())[:7]
	f := MontarFrota(cliente, p, veic, ativos, atual, anterior, parcial)
	out := MensagemGestor_t{ResumoFrota_t: f, Texto: f.TextoGestor("", nil), Gestores: []GestorEnvio_t{}}
	if m.d.Gestores == nil {
		return out, nil
	}
	gs, err := m.d.Gestores.Listar(ctx, clienteID)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	marcas, err := m.d.Gestores.EnviadasDia(ctx, clienteID, p.Fim, p.Tipo)
	if err != nil {
		return MensagemGestor_t{}, err
	}
	quando := map[string]string{}
	for _, e := range marcas {
		quando[e.Telefone] = e.MarcadoEm.Format(time.RFC3339)
	}
	for _, g := range gs {
		if !temFrequencia(g.Frequencias, p.Tipo) {
			continue
		}
		sec := LerSecoes(g.Secoes)
		e := GestorEnvio_t{Nome: g.Nome, Telefone: g.Telefone, Secoes: sec, Frequencias: LerFrequencias(g.Frequencias), Texto: f.TextoGestor(g.Nome, sec)}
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
		out = append(out, GestorEnvio_t{Nome: g.Nome, Telefone: g.Telefone, Secoes: LerSecoes(g.Secoes), Frequencias: LerFrequencias(g.Frequencias)})
	}
	return out, nil
}

// SalvarGestor cadastra o gestor com o que ele recebe (secoes vazio = tudo) e quando (frequencias vazio = diário);
// o mesmo telefone troca nome, partes e frequências. Devolve o telefone como ficou gravado.
func (m *mensagem_t) SalvarGestor(ctx context.Context, clienteID int64, nome, telefone string, secoes, frequencias []string, usuarioID int64) (string, error) {
	nome = strings.Join(strings.Fields(nome), " ")
	if len([]rune(nome)) > 80 {
		return "", ErrGestorNome
	}
	sec, err := GravarSecoes(secoes)
	if err != nil {
		return "", err
	}
	freq, err := GravarFrequencias(frequencias)
	if err != nil {
		return "", err
	}
	n, err := NormalizarTelefone(telefone)
	if err != nil {
		return "", err
	}
	if n == "" || m.d.Gestores == nil {
		return "", ErrGestorTelefone
	}
	var por *int64
	if usuarioID > 0 {
		por = &usuarioID
	}
	return n, m.d.Gestores.Salvar(ctx, mensagem_repo.GestorRow_t{ClienteID: clienteID, Telefone: n, Nome: nome, Secoes: sec, Frequencias: freq, AtualizadoPor: por})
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

// MarcarGestor registra o resumo do período (o último completo do tipo até o dia) como enviado ao gestor
func (m *mensagem_t) MarcarGestor(ctx context.Context, clienteID int64, dia, tipo, telefone string, usuarioID int64) error {
	if dia >= utils.DiaBR(m.d.Agora()) {
		return ErrDiaFuturo
	}
	p, err := PeriodoGestor(tipo, dia)
	if err != nil {
		return err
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
			return m.d.Gestores.MarcarEnviada(ctx, mensagem_repo.GestorEnviadaRow_t{ClienteID: clienteID, Dia: p.Fim, Periodo: p.Tipo, Telefone: n, MarcadoPor: por})
		}
	}
	return ErrGestorNaoEncontr
}
