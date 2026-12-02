-- Quando cada gestor recebe o resumo da frota: diario, semanal e/ou mensal (separados por vírgula).
-- Os gestores já cadastrados continuam no diário.
ALTER TABLE telefones_gestores ADD COLUMN frequencias TEXT NOT NULL DEFAULT 'diario';

-- O envio passa a ser marcado por período: o mesmo dia pode fechar o resumo diário, o semanal (domingo) e o
-- mensal (último dia do mês) do mesmo gestor. dia = último dia do período.
ALTER TABLE mensagens_gestor_enviadas ADD COLUMN periodo TEXT NOT NULL DEFAULT 'diario';
ALTER TABLE mensagens_gestor_enviadas DROP CONSTRAINT mensagens_gestor_enviadas_pkey;
ALTER TABLE mensagens_gestor_enviadas ADD PRIMARY KEY (cliente_id, dia, telefone, periodo);
