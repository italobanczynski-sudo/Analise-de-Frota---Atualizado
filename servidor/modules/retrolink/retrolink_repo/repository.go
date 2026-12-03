package retrolink_repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	"analisefrota/adapters/dbPostgres"
)

var ErrNaoEncontrado = errors.New("retrolink_repo: não encontrado")

// LinkRow_t é um link da retrospectiva (sem o token: só o hash dele fica no banco)
type LinkRow_t struct {
	ID           int64      `db:"id"`
	TokenHash    []byte     `db:"token_hash"`
	ClienteID    int64      `db:"cliente_id"`
	Periodo      string     `db:"periodo"`
	ComNomes     bool       `db:"com_nomes"`
	MetaMotor    *float64   `db:"meta_motor"`
	Diesel       *float64   `db:"diesel"`
	Telas        *string    `db:"telas"`  // separadas por vírgula; nil = todas
	Extras       *string    `db:"extras"` // JSON com o que vem do painel (projeto e mensagens)
	CriadoEm     time.Time  `db:"criado_em"`
	CriadoPor    *int64     `db:"criado_por"`
	ExpiraEm     time.Time  `db:"expira_em"`
	RevogadoEm   *time.Time `db:"revogado_em"`
	Acessos      int        `db:"acessos"`
	UltimoAcesso *time.Time `db:"ultimo_acesso"`
}

type Repository_I interface {
	// Criar grava o link e devolve como ficou (id e criado_em do banco)
	Criar(ctx context.Context, row LinkRow_t) (LinkRow_t, error)
	// Listar devolve os links do cliente, do mais novo ao mais antigo (até 50)
	Listar(ctx context.Context, clienteID int64) ([]LinkRow_t, error)
	// Revogar marca o link como revogado; ErrNaoEncontrado se não é do cliente
	Revogar(ctx context.Context, clienteID, id int64, agora time.Time) error
	// Abrir acha o link válido (não revogado e não vencido) pelo hash e conta o acesso; ErrNaoEncontrado se não há
	Abrir(ctx context.Context, tokenHash []byte, agora time.Time) (LinkRow_t, error)
}

type Repository_t struct {
	Db *sqlx.DB
}

func NewRepository() Repository_I {
	return &Repository_t{Db: dbPostgres.GetPgConn()}
}

const colunas = `id, token_hash, cliente_id, periodo, com_nomes, meta_motor, diesel, telas, extras, criado_em, criado_por, expira_em, revogado_em, acessos, ultimo_acesso`

const sqlCriar = `INSERT INTO retrospectiva_links (token_hash, cliente_id, periodo, com_nomes, meta_motor, diesel, telas, extras, criado_por, expira_em)
VALUES (:token_hash, :cliente_id, :periodo, :com_nomes, :meta_motor, :diesel, :telas, :extras, :criado_por, :expira_em)
RETURNING ` + colunas

func (r *Repository_t) Criar(ctx context.Context, row LinkRow_t) (LinkRow_t, error) {
	q, args, err := r.Db.BindNamed(sqlCriar, row)
	if err != nil {
		return LinkRow_t{}, err
	}
	var out LinkRow_t
	err = r.Db.GetContext(ctx, &out, q, args...)
	return out, err
}

func (r *Repository_t) Listar(ctx context.Context, clienteID int64) ([]LinkRow_t, error) {
	rows := []LinkRow_t{}
	err := r.Db.SelectContext(ctx, &rows, `SELECT `+colunas+` FROM retrospectiva_links WHERE cliente_id = $1 ORDER BY criado_em DESC, id DESC LIMIT 50`, clienteID)
	return rows, err
}

func (r *Repository_t) Revogar(ctx context.Context, clienteID, id int64, agora time.Time) error {
	res, err := r.Db.ExecContext(ctx, `UPDATE retrospectiva_links SET revogado_em = COALESCE(revogado_em, $3) WHERE cliente_id = $1 AND id = $2`, clienteID, id, agora)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

const sqlAbrir = `UPDATE retrospectiva_links SET acessos = acessos + 1, ultimo_acesso = $2
WHERE token_hash = $1 AND revogado_em IS NULL AND expira_em > $2
RETURNING ` + colunas

func (r *Repository_t) Abrir(ctx context.Context, tokenHash []byte, agora time.Time) (LinkRow_t, error) {
	var out LinkRow_t
	err := r.Db.GetContext(ctx, &out, sqlAbrir, tokenHash, agora)
	if errors.Is(err, sql.ErrNoRows) {
		return LinkRow_t{}, ErrNaoEncontrado
	}
	return out, err
}
