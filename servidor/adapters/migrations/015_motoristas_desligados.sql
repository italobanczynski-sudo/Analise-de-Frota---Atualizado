-- Motoristas desligados do cliente: saem da fila de Mensagens do dia (e do robô do WhatsApp) e da lista de
-- telefones, mesmo que a API Gobrax ainda traga o vínculo com algum veículo. O histórico de frota continua igual.
-- Casado pelo nome sem diferenciar maiúsculas nem espaços (chave = ChaveMotorista). Reativar apaga a linha.
CREATE TABLE motoristas_desligados (
	cliente_id    BIGINT NOT NULL REFERENCES clientes (id) ON DELETE CASCADE,
	chave         TEXT NOT NULL,
	motorista     TEXT NOT NULL,
	desligado_em  TIMESTAMPTZ NOT NULL DEFAULT now(),
	desligado_por BIGINT REFERENCES usuarios (id) ON DELETE SET NULL,
	PRIMARY KEY (cliente_id, chave)
);
