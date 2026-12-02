-- Link da retrospectiva para o cliente: abre sem login e mostra só a retrospectiva daquele cliente e período
-- (periodo: 2026-11, 2026-T3, 2026-S2 ou 2026).
-- O token não fica no banco (só o hash, como as sessões); o link vence (expira_em) e pode ser revogado.
-- meta_motor e diesel: as regras do painel no momento em que o link foi gerado (a página pública não lê o painel).
CREATE TABLE retrospectiva_links (
	id            BIGSERIAL PRIMARY KEY,
	token_hash    BYTEA NOT NULL UNIQUE,
	cliente_id    BIGINT NOT NULL REFERENCES clientes (id) ON DELETE CASCADE,
	periodo       TEXT NOT NULL,
	com_nomes     BOOLEAN NOT NULL DEFAULT TRUE,
	meta_motor    DOUBLE PRECISION,
	diesel        DOUBLE PRECISION,
	criado_em     TIMESTAMPTZ NOT NULL DEFAULT now(),
	criado_por    BIGINT REFERENCES usuarios (id) ON DELETE SET NULL,
	expira_em     TIMESTAMPTZ NOT NULL,
	revogado_em   TIMESTAMPTZ,
	acessos       INTEGER NOT NULL DEFAULT 0,
	ultimo_acesso TIMESTAMPTZ
);
CREATE INDEX retrospectiva_links_cliente ON retrospectiva_links (cliente_id, criado_em DESC);
