package mensagem_repo

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"analisefrota/adapters/dbPostgres"
)

// GestorRow_t é um gestor da frota do cliente, que recebe o compilado diário da frota
type GestorRow_t struct {
	ClienteID     int64  `db:"cliente_id"`
	Telefone      string `db:"telefone"`
	Nome          string `db:"nome"`
	Secoes        string `db:"secoes"`      // o que o gestor recebe, separado por vírgula; vazio = tudo
	Frequencias   string `db:"frequencias"` // diario, semanal e/ou mensal, separados por vírgula
	AtualizadoPor *int64 `db:"atualizado_por"`
}

// GestorEnviadaRow_t é o compilado de um dia marcado como enviado a um gestor
type GestorEnviadaRow_t struct {
	ClienteID  int64     `db:"cliente_id"`
	Dia        string    `db:"dia"`
	Telefone   string    `db:"telefone"`
	Periodo    string    `db:"periodo"` // diario, semanal ou mensal (Dia = último dia do período)
	MarcadoEm  time.Time `db:"marcado_em"`
	MarcadoPor *int64    `db:"marcado_por"`
}

type Gestores_I interface {
	// Salvar grava o gestor (o mesmo telefone troca o nome)
	Salvar(ctx context.Context, row GestorRow_t) error
	// Apagar tira o gestor (sem erro se não havia)
	Apagar(ctx context.Context, clienteID int64, telefone string) error
	// Listar devolve os gestores do cliente, em ordem de nome
	Listar(ctx context.Context, clienteID int64) ([]GestorRow_t, error)
	// MarcarEnviada registra o compilado do dia enviado ao telefone (marcar de novo não falha)
	MarcarEnviada(ctx context.Context, row GestorEnviadaRow_t) error
	// EnviadasDia devolve as marcas do período (dia = último dia do período)
	EnviadasDia(ctx context.Context, clienteID int64, dia, periodo string) ([]GestorEnviadaRow_t, error)
}

type Gestores_t struct {
	Db *sqlx.DB
}

func NewGestores() Gestores_I {
	return &Gestores_t{Db: dbPostgres.GetPgConn()}
}

const sqlSalvarGestor = `INSERT INTO telefones_gestores (cliente_id, telefone, nome, secoes, frequencias, atualizado_por)
VALUES (:cliente_id, :telefone, :nome, :secoes, :frequencias, :atualizado_por)
ON CONFLICT (cliente_id, telefone) DO UPDATE SET nome = EXCLUDED.nome, secoes = EXCLUDED.secoes, frequencias = EXCLUDED.frequencias,
	atualizado_por = EXCLUDED.atualizado_por, atualizado_em = now()`

func (r *Gestores_t) Salvar(ctx context.Context, row GestorRow_t) error {
	_, err := r.Db.NamedExecContext(ctx, sqlSalvarGestor, row)
	return err
}

func (r *Gestores_t) Apagar(ctx context.Context, clienteID int64, telefone string) error {
	_, err := r.Db.ExecContext(ctx, `DELETE FROM telefones_gestores WHERE cliente_id = $1 AND telefone = $2`, clienteID, telefone)
	return err
}

func (r *Gestores_t) Listar(ctx context.Context, clienteID int64) ([]GestorRow_t, error) {
	rows := []GestorRow_t{}
	err := r.Db.SelectContext(ctx, &rows, `SELECT cliente_id, telefone, nome, secoes, frequencias, atualizado_por FROM telefones_gestores WHERE cliente_id = $1 ORDER BY nome, telefone`, clienteID)
	return rows, err
}

const sqlMarcarGestor = `INSERT INTO mensagens_gestor_enviadas (cliente_id, dia, telefone, periodo, marcado_por)
VALUES (:cliente_id, :dia, :telefone, :periodo, :marcado_por)
ON CONFLICT (cliente_id, dia, telefone, periodo) DO NOTHING`

func (r *Gestores_t) MarcarEnviada(ctx context.Context, row GestorEnviadaRow_t) error {
	_, err := r.Db.NamedExecContext(ctx, sqlMarcarGestor, row)
	return err
}

func (r *Gestores_t) EnviadasDia(ctx context.Context, clienteID int64, dia, periodo string) ([]GestorEnviadaRow_t, error) {
	rows := []GestorEnviadaRow_t{}
	err := r.Db.SelectContext(ctx, &rows, `SELECT cliente_id, to_char(dia, 'YYYY-MM-DD') AS dia, telefone, periodo, marcado_em, marcado_por
FROM mensagens_gestor_enviadas WHERE cliente_id = $1 AND dia = $2 AND periodo = $3`, clienteID, dia, periodo)
	return rows, err
}
