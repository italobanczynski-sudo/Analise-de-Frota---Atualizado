-- O que cada gestor recebe no resumo da frota: chaves separadas por vírgula (mensagem.SecoesGestor).
-- Vazio = tudo, inclusive as partes que entrarem no resumo depois.
ALTER TABLE telefones_gestores ADD COLUMN secoes TEXT NOT NULL DEFAULT '';
