// Package retrolink cuida dos links da retrospectiva para o cliente: gera (token aleatório, só o hash vai
// para o banco), lista, revoga e abre. O link é de um cliente e um período (mês, trimestre,
// semestre ou ano), vence e pode ser revogado. Se o período já fechou, quem confere é a retrospectiva (mensagem).
package retrolink

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"analisefrota/common/cripto"
	"analisefrota/modules/retrolink/retrolink_repo"
)

// DiasPadrao: validade do link quando não se escolhe; DiasMax: o máximo
const (
	DiasPadrao = 30
	DiasMax    = 90
)

var (
	ErrPeriodo      = errors.New("período no formato AAAA-MM (mês), AAAA-T1 a T4 (trimestre), AAAA-S1 ou S2 (semestre) ou AAAA (ano)")
	ErrDias         = errors.New("a validade do link vai de 1 a 90 dias")
	ErrLinkInvalido = errors.New("este link da retrospectiva não existe, venceu ou foi revogado")
	ErrNaoEncontr   = errors.New("este link não é deste cliente")
	ErrTelas        = errors.New("escolha ao menos uma tela da retrospectiva")
	ErrExtras       = errors.New("os dados do painel para o link passaram do tamanho máximo")
)

// ExtrasMax: o tamanho máximo do JSON do painel guardado no link
const ExtrasMax = 16 * 1024

// Link_t é um link da retrospectiva; Token e Caminho só vêm na criação (depois não há como recuperar o token)
type Link_t struct {
	ID           int64      `json:"id"`
	ClienteID    int64      `json:"cliente_id"`
	Periodo      string     `json:"periodo"`
	ComNomes     bool       `json:"com_nomes"`
	MetaMotor    *float64   `json:"meta_motor"`
	Diesel       *float64   `json:"diesel"`
	Telas        []string   `json:"telas"` // vazio = todas
	Extras       string     `json:"-"`     // JSON do painel (projeto e mensagens); vai só para a página pública
	CriadoEm     time.Time  `json:"criado_em"`
	ExpiraEm     time.Time  `json:"expira_em"`
	RevogadoEm   *time.Time `json:"revogado_em"`
	Acessos      int        `json:"acessos"`
	UltimoAcesso *time.Time `json:"ultimo_acesso"`
	Ativo        bool       `json:"ativo"` // não revogado e não vencido
	Token        string     `json:"token,omitempty"`
	Caminho      string     `json:"caminho,omitempty"` // /retrospectiva/<token>
}

// Novo_t é o que se escolhe ao gerar o link
type Novo_t struct {
	ClienteID int64
	Periodo   string // 2026-11, 2026-T3, 2026-S2 ou 2026
	Dias      int    // 0 = DiasPadrao
	ComNomes  bool
	MetaMotor *float64
	Diesel    *float64
	Telas     []string // nil = todas; vazio (não nil) é recusado
	Extras    string   // JSON já validado por quem chama (até ExtrasMax)
	UsuarioID int64
}

type Service_I interface {
	Criar(ctx context.Context, n Novo_t) (Link_t, error)
	Listar(ctx context.Context, clienteID int64) ([]Link_t, error)
	Revogar(ctx context.Context, clienteID, id int64) error
	// Abrir confere o token do link público e conta o acesso
	Abrir(ctx context.Context, token string) (Link_t, error)
}

type retrolink_t struct {
	repo  retrolink_repo.Repository_I
	agora func() time.Time
}

func NewRetrolink() Service_I {
	return &retrolink_t{repo: retrolink_repo.NewRepository(), agora: time.Now}
}

// NewRetrolinkCom recebe as dependências (usado nos testes)
func NewRetrolinkCom(repo retrolink_repo.Repository_I, agora func() time.Time) Service_I {
	return &retrolink_t{repo: repo, agora: agora}
}

var formatoPeriodo = regexp.MustCompile(`^\d{4}(-(0[1-9]|1[0-2])|-T[1-4]|-S[12])?$`)

// o token tem 32 bytes em base64 para URL (43 caracteres)
var formatoToken = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

func (s *retrolink_t) Criar(ctx context.Context, n Novo_t) (Link_t, error) {
	if !formatoPeriodo.MatchString(n.Periodo) {
		return Link_t{}, ErrPeriodo
	}
	if n.Dias == 0 {
		n.Dias = DiasPadrao
	}
	if n.Dias < 1 || n.Dias > DiasMax {
		return Link_t{}, ErrDias
	}
	var telas, extras *string
	if n.Telas != nil {
		if len(n.Telas) == 0 {
			return Link_t{}, ErrTelas
		}
		t := strings.Join(n.Telas, ",")
		telas = &t
	}
	if n.Extras != "" {
		if len(n.Extras) > ExtrasMax {
			return Link_t{}, ErrExtras
		}
		extras = &n.Extras
	}
	token, err := cripto.TokenAleatorio()
	if err != nil {
		return Link_t{}, err
	}
	var por *int64
	if n.UsuarioID > 0 {
		por = &n.UsuarioID
	}
	row, err := s.repo.Criar(ctx, retrolink_repo.LinkRow_t{TokenHash: cripto.HashToken(token), ClienteID: n.ClienteID, Periodo: n.Periodo, ComNomes: n.ComNomes,
		MetaMotor: n.MetaMotor, Diesel: n.Diesel, Telas: telas, Extras: extras, CriadoPor: por, ExpiraEm: s.agora().Add(time.Duration(n.Dias) * 24 * time.Hour)})
	if err != nil {
		return Link_t{}, err
	}
	l := s.link(row)
	l.Token, l.Caminho = token, "/retrospectiva/"+token
	return l, nil
}

func (s *retrolink_t) Listar(ctx context.Context, clienteID int64) ([]Link_t, error) {
	rows, err := s.repo.Listar(ctx, clienteID)
	if err != nil {
		return nil, err
	}
	out := make([]Link_t, len(rows))
	for i, r := range rows {
		out[i] = s.link(r)
	}
	return out, nil
}

func (s *retrolink_t) Revogar(ctx context.Context, clienteID, id int64) error {
	err := s.repo.Revogar(ctx, clienteID, id, s.agora())
	if errors.Is(err, retrolink_repo.ErrNaoEncontrado) {
		return ErrNaoEncontr
	}
	return err
}

func (s *retrolink_t) Abrir(ctx context.Context, token string) (Link_t, error) {
	if !formatoToken.MatchString(token) {
		return Link_t{}, ErrLinkInvalido
	}
	row, err := s.repo.Abrir(ctx, cripto.HashToken(token), s.agora())
	if errors.Is(err, retrolink_repo.ErrNaoEncontrado) {
		return Link_t{}, ErrLinkInvalido
	}
	if err != nil {
		return Link_t{}, err
	}
	return s.link(row), nil
}

func (s *retrolink_t) link(r retrolink_repo.LinkRow_t) Link_t {
	l := Link_t{ID: r.ID, ClienteID: r.ClienteID, Periodo: r.Periodo, ComNomes: r.ComNomes, MetaMotor: r.MetaMotor, Diesel: r.Diesel, Telas: []string{}, CriadoEm: r.CriadoEm,
		ExpiraEm: r.ExpiraEm, RevogadoEm: r.RevogadoEm, Acessos: r.Acessos, UltimoAcesso: r.UltimoAcesso, Ativo: r.RevogadoEm == nil && r.ExpiraEm.After(s.agora())}
	if r.Telas != nil && *r.Telas != "" {
		l.Telas = strings.Split(*r.Telas, ",")
	}
	if r.Extras != nil {
		l.Extras = *r.Extras
	}
	return l
}
