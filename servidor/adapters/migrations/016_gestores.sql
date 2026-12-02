-- Gestores da frota: recebem todo dia o compilado da frota (Resumo do gestor), diferente da análise individual dos
-- motoristas. Um cliente pode ter mais de um gestor; o telefone é a chave (só dígitos, com o 55 do Brasil).
CREATE TABLE telefones_gestores (
	cliente_id     BIGINT NOT NULL REFERENCES clientes (id) ON DELETE CASCADE,
	telefone       TEXT NOT NULL,
	nome           TEXT NOT NULL DEFAULT '',
	atualizado_em  TIMESTAMPTZ NOT NULL DEFAULT now(),
	atualizado_por BIGINT REFERENCES usuarios (id) ON DELETE SET NULL,
	PRIMARY KEY (cliente_id, telefone)
);

-- Compilado do dia enviado a um gestor: o robô não manda duas vezes o mesmo dia ao mesmo telefone
CREATE TABLE mensagens_gestor_enviadas (
	cliente_id  BIGINT NOT NULL REFERENCES clientes (id) ON DELETE CASCADE,
	dia         DATE NOT NULL,
	telefone    TEXT NOT NULL,
	marcado_em  TIMESTAMPTZ NOT NULL DEFAULT now(),
	marcado_por BIGINT REFERENCES usuarios (id) ON DELETE SET NULL,
	PRIMARY KEY (cliente_id, dia, telefone)
);
