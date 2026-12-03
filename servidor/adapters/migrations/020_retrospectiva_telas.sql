-- O que vai no link da retrospectiva para o cliente:
-- telas: as telas escolhidas no painel, separadas por vírgula (NULL = todas);
-- extras: o que o painel calcula e a página pública não tem como refazer, em JSON: a evolução desde o início do
-- projeto Gobrax (linha de base, redução de diesel) e as mensagens enviadas aos condutores no período.
ALTER TABLE retrospectiva_links ADD COLUMN telas TEXT;
ALTER TABLE retrospectiva_links ADD COLUMN extras TEXT;
