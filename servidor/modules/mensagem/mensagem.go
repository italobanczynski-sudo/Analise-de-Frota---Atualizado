// Package mensagem monta, para cada motorista que rodou num dia, a análise individual pronta para mandar
// pelo WhatsApp: km, média, início da faixa verde, embalo, motor ligado parado, piloto automático, pedal crítico
// (cada um contra a média dos 7 dias anteriores), nota do mês contra o mês anterior, evolução e dica do dia.
// Lê o dia a dia de cada motorista no tempo do vínculo dele com cada veículo (diario, registros_motoristas) e a nota (premiacao); não envia nada: quem manda é a pessoa, pelo próprio WhatsApp
// (o painel abre a conversa do motorista com o telefone guardado aqui), e marca a mensagem como enviada. Cada marca guarda um retrato da análise para o acompanhamento do motorista.
package mensagem

import (
	"context"
	"errors"
	"strings"
	"time"

	"analisefrota/common/utils"
	"analisefrota/modules/diario"
	"analisefrota/modules/mensagem/mensagem_repo"
	"analisefrota/modules/premiacao"
)

type Service_I interface {
	// Listar monta as mensagens do dia (AAAA-MM-DD, até ontem) de cada motorista que rodou
	Listar(ctx context.Context, clienteID int64, dia string) ([]Mensagem_t, error)
	// Marcar registra que a mensagem do motorista no dia foi enviada (guarda o retrato da análise)
	Marcar(ctx context.Context, clienteID int64, dia, motorista string, usuarioID int64) (Mensagem_t, error)
	Desmarcar(ctx context.Context, clienteID int64, dia, motorista string) error
	// Acompanhamento: dias com mensagem enviada e se o motorista melhorou depois no ponto apontado
	Acompanhamento(ctx context.Context, clienteID int64, motorista string) (Acompanhamento_t, error)
	// Enviadas: por motorista, quantas mensagens foram enviadas, a nota em cada dia e os indicadores apontados
	Enviadas(ctx context.Context, clienteID int64) ([]Enviadas_t, error)
	// SalvarTelefone grava o telefone do motorista (vazio apaga) e devolve o número como ficou gravado
	SalvarTelefone(ctx context.Context, clienteID int64, motorista, telefone string, usuarioID int64) (string, error)
	// Condutores: motoristas dos últimos 90 dias e os que têm telefone, para o cadastro em Configurações
	Condutores(ctx context.Context, clienteID int64) ([]Condutor_t, error)
	// Desligar tira o motorista da fila de mensagens (e do robô) e o marca como desligado na lista de condutores
	Desligar(ctx context.Context, clienteID int64, motorista string, usuarioID int64) error
	// Reativar devolve o motorista desligado à fila de mensagens
	Reativar(ctx context.Context, clienteID int64, motorista string) error
	// Desligados lista os motoristas desligados do cliente (para reativar); NovoFiltro os tira dos demais dados
	Desligados(ctx context.Context, clienteID int64) ([]Desligado_t, error)

	// Gestor monta o compilado da frota no dia para o gestor (cliente = nome que vai no texto) e os gestores com o texto de cada um
	// tipo: diario, semanal ou mensal (vazio = diário); o resumo é do último período completo até o dia
	Gestor(ctx context.Context, clienteID int64, cliente, dia, tipo string) (MensagemGestor_t, error)
	// Gestores lista os gestores cadastrados do cliente
	Gestores(ctx context.Context, clienteID int64) ([]GestorEnvio_t, error)
	// SalvarGestor cadastra o gestor (o mesmo telefone troca o nome) e devolve o telefone gravado
	SalvarGestor(ctx context.Context, clienteID int64, nome, telefone string, secoes, frequencias []string, usuarioID int64) (string, error)
	ApagarGestor(ctx context.Context, clienteID int64, telefone string) error
	// MarcarGestor registra o compilado do dia como enviado ao telefone do gestor
	MarcarGestor(ctx context.Context, clienteID int64, dia, tipo, telefone string, usuarioID int64) error

	// Retrospectiva: os números de um mês fechado (AAAA-MM; vazio = o mês passado) para a retrospectiva animada
	Retrospectiva(ctx context.Context, clienteID int64, cliente, mes string) (Retrospectiva_t, error)
}

// Deps_t são as dependências; os testes trocam cada uma por um mock
type Deps_t struct {
	Repo      mensagem_repo.Repository_I
	Telefones mensagem_repo.Telefones_I
	// Desligados: nil vale como nenhum desligado
	Desligados mensagem_repo.Desligados_I
	// Gestores: nil vale como nenhum gestor cadastrado
	Gestores  mensagem_repo.Gestores_I
	Diario    diario.Service_I
	Premiacao premiacao.Service_I
	Agora     func() time.Time
}

type mensagem_t struct{ d Deps_t }

func NewMensagem() Service_I {
	return &mensagem_t{d: Deps_t{Repo: mensagem_repo.NewRepository(), Telefones: mensagem_repo.NewTelefones(), Desligados: mensagem_repo.NewDesligados(), Gestores: mensagem_repo.NewGestores(), Diario: diario.NewDiario(), Premiacao: premiacao.NewPremiacao(), Agora: time.Now}}
}

// NewMensagemCom recebe as dependências (usado nos testes)
func NewMensagemCom(d Deps_t) Service_I { return &mensagem_t{d: d} }

var (
	ErrDiaFuturo       = errors.New("a análise só pode ser de um dia que já terminou (até ontem)")
	ErrMotoristaSemDia = errors.New("este motorista não rodou neste dia; não há mensagem para marcar")
	ErrNaoMarcada      = errors.New("esta mensagem não estava marcada como enviada")
)

func (m *mensagem_t) Listar(ctx context.Context, clienteID int64, dia string) ([]Mensagem_t, error) {
	res, err := m.resumos(ctx, clienteID, dia)
	if err != nil {
		return nil, err
	}
	marcadas, err := m.d.Repo.ListarDia(ctx, clienteID, dia)
	if err != nil {
		return nil, err
	}
	telefones, err := m.d.Telefones.Listar(ctx, clienteID)
	if err != nil {
		return nil, err
	}
	desligados, err := m.desligados(ctx, clienteID)
	if err != nil {
		return nil, err
	}
	quando := map[string]time.Time{}
	for _, e := range marcadas {
		quando[ChaveMotorista(e.Motorista)] = e.MarcadoEm
	}
	out := make([]Mensagem_t, 0, len(res))
	for _, r := range res {
		k := ChaveMotorista(r.Motorista)
		if desligados[k] { // desligado: não entra na fila nem recebe pelo robô
			continue
		}
		msg := Mensagem_t{Resumo_t: r, Texto: Texto(r.Variaveis), Telefone: telefones[k]}
		if t, ok := quando[k]; ok {
			msg.Enviada = &t
		}
		out = append(out, msg)
	}
	return out, nil
}

// Marcar grava a mensagem como enviada com o retrato da análise. O motorista é procurado na mesma análise da lista
// (resumos: as linhas por vínculo do motorista, juntas) e, se não estiver mais nela, nas marcas já gravadas do dia
// (marcar de novo não falha). Só sem nada disso responde ErrMotoristaSemDia. Desligado é recusado (ErrMotoristaDesligado).
func (m *mensagem_t) Marcar(ctx context.Context, clienteID int64, dia, motorista string, usuarioID int64) (Mensagem_t, error) {
	chave := ChaveMotorista(motorista)
	if dia >= utils.DiaBR(m.d.Agora()) {
		return Mensagem_t{}, ErrDiaFuturo
	}
	desligados, err := m.desligados(ctx, clienteID)
	if err != nil {
		return Mensagem_t{}, err
	}
	if desligados[chave] {
		return Mensagem_t{}, ErrMotoristaDesligado
	}
	res, err := m.resumos(ctx, clienteID, dia)
	if err != nil {
		return Mensagem_t{}, err
	}
	for _, r := range res {
		if ChaveMotorista(r.Motorista) == chave {
			return m.gravar(ctx, clienteID, dia, r, usuarioID)
		}
	}
	marcadas, err := m.d.Repo.ListarDia(ctx, clienteID, dia)
	if err != nil {
		return Mensagem_t{}, err
	}
	for _, e := range marcadas {
		if ChaveMotorista(e.Motorista) == chave {
			t := e.MarcadoEm
			return Mensagem_t{Resumo_t: Resumo_t{Motorista: e.Motorista, Dia: dia, Nota: e.Nota, Foco: e.Foco, FocoValor: e.FocoValor,
				FocoMedia: e.FocoMedia, Melhorou: e.Melhorou, Piorou: e.Piorou, Comparados: e.Comparados, Pioraram: []string{}}, Enviada: &t}, nil
		}
	}
	return Mensagem_t{}, ErrMotoristaSemDia
}

// gravar guarda a marca com o retrato da análise r
func (m *mensagem_t) gravar(ctx context.Context, clienteID int64, dia string, r Resumo_t, usuarioID int64) (Mensagem_t, error) {
	row := mensagem_repo.EnviadaRow_t{ClienteID: clienteID, Motorista: r.Motorista, Dia: dia, Foco: r.Foco, FocoValor: r.FocoValor,
		FocoMedia: r.FocoMedia, Melhorou: r.Melhorou, Piorou: r.Piorou, Comparados: r.Comparados, Nota: r.Nota,
		Pioraram: strings.Join(r.Pioraram, ",")}
	if usuarioID > 0 {
		row.MarcadoPor = &usuarioID
	}
	if err := m.d.Repo.Marcar(ctx, row); err != nil {
		return Mensagem_t{}, err
	}
	agora := m.d.Agora()
	return Mensagem_t{Resumo_t: r, Texto: Texto(r.Variaveis), Enviada: &agora}, nil
}

func (m *mensagem_t) Desmarcar(ctx context.Context, clienteID int64, dia, motorista string) error {
	ok, err := m.d.Repo.Desmarcar(ctx, clienteID, motorista, dia)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNaoMarcada
	}
	return nil
}

func (m *mensagem_t) resumos(ctx context.Context, clienteID int64, dia string) ([]Resumo_t, error) {
	if dia >= utils.DiaBR(m.d.Agora()) {
		return nil, ErrDiaFuturo
	}
	regs, err := m.registrosMotoristas(ctx, clienteID, utils.SomarDias(dia, -DiasComparacao), dia)
	if err != nil {
		return nil, err
	}
	notas, err := m.notas(ctx, clienteID, dia)
	if err != nil {
		return nil, err
	}
	return MontarResumos(dia, regs, notas), nil
}

// registrosMotoristas é a fonte das mensagens, do acompanhamento e do Marcar: o dado de cada motorista só no tempo do
// vínculo dele com cada veículo (registros_motoristas, a mesma fonte da lista de condutores). Quem revezou um veículo
// recebe a análise do trecho dele, e quem dirigiu mais de um veículo no dia tem tudo junto em MontarResumos.
// Dia sem nenhuma linha por vínculo (a performance do dia não veio, ou o dia é anterior a essas linhas) usa as linhas
// por veículo daquele dia, em que o motorista principal leva o dia do veículo, para a mensagem não sumir.
func (m *mensagem_t) registrosMotoristas(ctx context.Context, clienteID int64, ini, fim string) ([]diario.Registro_t, error) {
	vinc, err := m.d.Diario.ListarMotoristas(ctx, clienteID, ini, fim)
	if err != nil {
		return nil, err
	}
	comVinculo := map[string]bool{}
	for _, r := range vinc {
		comVinculo[r.Dia] = true
	}
	veic, err := m.d.Diario.Listar(ctx, clienteID, ini, fim)
	if err != nil {
		return nil, err
	}
	out := append([]diario.Registro_t{}, vinc...)
	for _, r := range veic {
		if !comVinculo[r.Dia] {
			out = append(out, r)
		}
	}
	return out, nil
}

// notas: Nota Gobrax do mês do dia e do mês anterior, por motorista (premiação da API)
func (m *mensagem_t) notas(ctx context.Context, clienteID int64, dia string) (map[string]Nota_t, error) {
	mes := dia[:7]
	atual, err := m.d.Premiacao.Listar(ctx, clienteID, mes)
	if err != nil {
		return nil, err
	}
	anterior, err := m.d.Premiacao.Listar(ctx, clienteID, MesAnterior(mes))
	if err != nil {
		return nil, err
	}
	parcial := mes == utils.DiaBR(m.d.Agora())[:7]
	out := map[string]Nota_t{}
	for _, p := range atual {
		out[ChaveMotorista(p.Motorista)] = Nota_t{Mes: mes, Atual: p.Nota, Parcial: parcial}
	}
	for _, p := range anterior {
		k := ChaveMotorista(p.Motorista)
		if n, ok := out[k]; ok {
			n.Anterior = p.Nota
			out[k] = n
		}
	}
	return out, nil
}
