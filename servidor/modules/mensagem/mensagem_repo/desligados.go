package mensagem_repo

import (
	"context"
	"time"

	"analisefrota/adapters/dbPostgres"

	"github.com/jmoiron/sqlx"
)

// DesligadoRow_t é um motorista desligado do cliente (chave = nome sem diferença de maiúsculas e espaços)
type DesligadoRow_t struct {
	ClienteID    int64     `db:"cliente_id"`
	Chave        string    `db:"chave"`
	Motorista    string    `db:"motorista"`
	DesligadoPor *int64    `db:"desligado_por"`
	DesligadoEm  time.Time `db:"desligado_em"`
}

type Desligados_I interface {
	// Desligar marca o motorista como desligado (sem erro se já estava)
	Desligar(ctx context.Context, row DesligadoRow_t) error
	// Reativar tira a marca (sem erro se não havia)
	Reativar(ctx context.Context, clienteID int64, chave string) error
	// Listar devolve os desligados do cliente
	Listar(ctx context.Context, clienteID int64) ([]DesligadoRow_t, error)
}

type Desligados_t struct {
	Db *sqlx.DB
}

func NewDesligados() Desligados_I {
	return &Desligados_t{Db: dbPostgres.GetPgConn()}
}

const sqlDesligar = `INSERT INTO motoristas_desligados (cliente_id, chave, motorista, desligado_por)
VALUES (:cliente_id, :chave, :motorista, :desligado_por)
ON CONFLICT (cliente_id, chave) DO NOTHING`

func (r *Desligados_t) Desligar(ctx context.Context, row DesligadoRow_t) error {
	_, err := r.Db.NamedExecContext(ctx, sqlDesligar, row)
	return err
}

func (r *Desligados_t) Reativar(ctx context.Context, clienteID int64, chave string) error {
	_, err := r.Db.ExecContext(ctx, `DELETE FROM motoristas_desligados WHERE cliente_id = $1 AND chave = $2`, clienteID, chave)
	return err
}

func (r *Desligados_t) Listar(ctx context.Context, clienteID int64) ([]DesligadoRow_t, error) {
	rows := []DesligadoRow_t{}
	err := r.Db.SelectContext(ctx, &rows, `SELECT cliente_id, chave, motorista, desligado_por, desligado_em FROM motoristas_desligados WHERE cliente_id = $1 ORDER BY motorista`, clienteID)
	return rows, err
}
