#!/bin/sh
# Teste ponta a ponta do login, das sessões e das permissões, contra o servidor no ar.
# CRIA USUÁRIOS E CLIENTES: rode só num banco de teste (testes/rodar-e2e.sh já monta um descartável).
# Variáveis: BASE (endereço), CONVITE_ADMIN (token do convite do primeiro admin);
# opcionais: LOGS_CMD (lê o log do servidor, para o código por e-mail) e SQL_CMD (psql no banco de teste).
set -u
BASE=${BASE:-http://localhost:8080}
TMP=$(mktemp -d)
falhas=0
total=0

confere() { # descrição esperado obtido
  total=$((total + 1))
  if [ "$2" = "$3" ]; then echo "ok    $1"; else echo "FALHA $1 (esperado $2, veio $3)"; falhas=$((falhas + 1)); fi
}
contem() { # descrição texto (no corpo da última resposta)
  total=$((total + 1))
  if grep -q "$2" "$TMP/resp"; then echo "ok    $1"; else echo "FALHA $1 (resposta sem \"$2\": $(head -c 200 "$TMP/resp"))"; falhas=$((falhas + 1)); fi
}
nao_contem() {
  total=$((total + 1))
  if grep -q "$2" "$TMP/resp"; then echo "FALHA $1 (resposta tem \"$2\")"; falhas=$((falhas + 1)); else echo "ok    $1"; fi
}
# req quem método caminho [corpo] [ip]: imprime o status; o corpo fica em $TMP/resp e o cookie em $TMP/<quem>
req() {
  set -- "$1" "$2" "$3" "${4:-}" "${5:-198.51.100.1}"
  if [ -n "$4" ]; then
    curl -s -o "$TMP/resp" -w '%{http_code}' -b "$TMP/$1" -c "$TMP/$1" -H 'X-Requisicao: plataforma' -H "X-Forwarded-For: $5" \
      -H 'Content-Type: application/json' -X "$2" "$BASE$3" -d "$4"
  else
    curl -s -o "$TMP/resp" -w '%{http_code}' -b "$TMP/$1" -c "$TMP/$1" -H 'X-Requisicao: plataforma' -H "X-Forwarded-For: $5" -X "$2" "$BASE$3"
  fi
}
campo() { sed -n "s/.*\"$1\":\"\{0,1\}\([^\",}]*\).*/\1/p" "$TMP/resp" | head -1; } # valor simples do JSON
token_do_link() { sed -n 's/.*"link_convite":"[^"#]*#\([A-Za-z0-9_-]*\)".*/\1/p' "$TMP/resp"; }
cookie() { awk '$6 == "rg_sessao" { print $7 }' "$TMP/$1"; }
SENHA='SenhaE2e12345'

echo "== páginas e cabeçalhos"
confere "tela de entrada abre" 200 "$(curl -s -o "$TMP/resp" -w '%{http_code}' "$BASE/")"
confere "saúde" 200 "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/saude")"
csp=$(curl -s -D - -o /dev/null "$BASE/" | grep -ci "content-security-policy: default-src 'self'")
confere "CSP presente" 1 "$csp"
confere "pasta /estatico/ não é listada" 404 "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/estatico/")"
confere "CSS da tela de entrada" 200 "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/estatico/login.css")"
acao=$(curl -s -D - -o /dev/null -H 'Origin: https://site-malicioso.exemplo' "$BASE/api/v1/clientes" | grep -ci "access-control-allow-origin")
confere "CORS da API recusa outra origem" 0 "$acao"
# /saude é pública de propósito: o painel confere por ela se há versão nova e o GitHub Actions mantém o servidor acordado
acao=$(curl -s -D - -o /dev/null -H 'Origin: https://site-malicioso.exemplo' "$BASE/saude" | grep -ci "access-control-allow-origin")
confere "/saude aberta a qualquer origem" 1 "$acao"

echo "== sem login"
confere "lista de clientes sem login" 401 "$(req anon GET /api/v1/clientes)"
confere "lista de usuários sem login" 401 "$(req anon GET /api/v1/usuarios)"
confere "login sem o cabeçalho da plataforma (CSRF)" 403 \
  "$(curl -s -o /dev/null -w '%{http_code}' -H 'Content-Type: application/json' -X POST "$BASE/api/v1/auth/entrar" -d '{"email":"a@b.com","senha":"x"}')"
confere "cookie inventado" 401 "$(curl -s -o /dev/null -w '%{http_code}' -b 'rg_sessao=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA' "$BASE/api/v1/auth/eu")"

echo "== convite do administrador"
confere "convite com token errado" 400 "$(req x POST /api/v1/auth/convite '{"token":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","senha":"'$SENHA'"}')"
confere "convite com senha fraca" 400 "$(req admin POST /api/v1/auth/convite '{"token":"'"$CONVITE_ADMIN"'","senha":"curta"}')"
confere "admin aceita o convite" 200 "$(req admin POST /api/v1/auth/convite '{"token":"'"$CONVITE_ADMIN"'","senha":"'$SENHA'"}')"
nao_contem "resposta não traz hash de senha" "senha_hash"
confere "convite não vale duas vezes" 400 "$(req outro POST /api/v1/auth/convite '{"token":"'"$CONVITE_ADMIN"'","senha":"'$SENHA'"}')"
confere "admin logado" 200 "$(req admin GET /api/v1/auth/eu)"
contem "perfil admin" '"papel":"admin"'

echo "== cadastro de pessoas (admin)"
confere "convida colaborador" 201 "$(req admin POST /api/v1/usuarios '{"nome":"Colab E2E","email":"colab.e2e@exemplo.com","papel":"colaborador"}')"
TK_COLAB=$(token_do_link); ID_COLAB=$(sed -n 's/.*"usuario":{"id":\([0-9]*\).*/\1/p' "$TMP/resp")
confere "convida leitor" 201 "$(req admin POST /api/v1/usuarios '{"nome":"Leitor E2E","email":"leitor.e2e@exemplo.com","papel":"leitor"}')"
TK_LEITOR=$(token_do_link); ID_LEITOR=$(sed -n 's/.*"usuario":{"id":\([0-9]*\).*/\1/p' "$TMP/resp")
confere "e-mail repetido" 409 "$(req admin POST /api/v1/usuarios '{"nome":"Outro","email":"COLAB.e2e@exemplo.com","papel":"leitor"}')"
confere "perfil inexistente" 400 "$(req admin POST /api/v1/usuarios '{"nome":"Outro","email":"x.e2e@exemplo.com","papel":"dono"}')"
confere "e-mail inválido" 400 "$(req admin POST /api/v1/usuarios '{"nome":"Outro","email":"sem-arroba","papel":"leitor"}')"
confere "colaborador cria a senha" 200 "$(req colab POST /api/v1/auth/convite '{"token":"'"$TK_COLAB"'","senha":"'$SENHA'"}')"
confere "convida pessoa para o teste da trava" 201 "$(req admin POST /api/v1/usuarios '{"nome":"Trava E2E","email":"trava.e2e@exemplo.com","papel":"leitor"}')"
TK_TRAVA=$(token_do_link)
confere "pessoa da trava cria a senha" 200 "$(req trava POST /api/v1/auth/convite '{"token":"'"$TK_TRAVA"'","senha":"'$SENHA'"}')"
confere "leitor cria a senha" 200 "$(req leitor POST /api/v1/auth/convite '{"token":"'"$TK_LEITOR"'","senha":"'$SENHA'"}')"

echo "== clientes (admin)"
confere "confere token na API (falsa)" 200 "$(req admin POST /api/v1/clientes/verificar-token '{"token":"Bearer token.de.teste-123"}')"
contem "token aceito" '"valido":true'
contem "conta os veículos de ontem" '"veiculos":2'
contem "conta os que rodaram" '"rodaram":1'
nao_contem "conferência não devolve o token" "token.de.teste"
confere "token recusado pela API" 400 "$(req admin POST /api/v1/clientes/verificar-token '{"token":"token.recusado-1"}')"
contem "explica a recusa" "não aceitou este token"
confere "conferir sem token" 400 "$(req admin POST /api/v1/clientes/verificar-token '{}')"
confere "conferir token estranho" 400 "$(req admin POST /api/v1/clientes/verificar-token '{"token":"abc<x>"}')"
confere "cadastro com token recusado não cria o cliente" 400 "$(req admin POST /api/v1/clientes '{"nome":"Cliente E2E","token":"token.recusado-2"}')"
confere "admin cadastra cliente com token" 201 "$(req admin POST /api/v1/clientes '{"nome":"Cliente E2E","token":"token.de.teste-123"}')"
ID_CLI=$(campo id)
contem "resposta diz tem_token" '"tem_token":true'
contem "a primeira busca já começou" '"busca_iniciada":true'
contem "resposta traz a conferência do token" '"conferencia":{"conferido":true'
nao_contem "token nunca volta na resposta" "token.de.teste"
confere "cadastro com estado do diesel inválido" 400 "$(req admin POST /api/v1/clientes '{"nome":"Frota UF E2E","uf":"xx"}')"
confere "cadastro com unidades quebradas" 400 "$(req admin POST /api/v1/clientes '{"nome":"Frota UF E2E","qtd":2.5}')"
confere "cadastro com contrato e diesel" 201 "$(req admin POST /api/v1/clientes '{"nome":"Frota Contrato E2E","valor_equip":159.9,"qtd":12,"uf":"sp"}')"
ID_CONTRATO=$(campo id)
confere "checklist do cliente com contrato" 200 "$(req admin GET /api/v1/clientes/$ID_CONTRATO/implantacao)"
contem "contrato preenchido" '"chave":"contrato","titulo":"[^"]*","estado":"ok"'
contem "diesel escolhido" 'Preço da Petrobras: São Paulo'
contem "sem token fica pendente" '"chave":"token","titulo":"[^"]*","estado":"pendente"'
contem "busca espera o token" '"chave":"primeira_busca","titulo":"[^"]*","estado":"bloqueado"'
confere "premissas gravadas aparecem para o painel" 200 "$(req admin GET /api/v1/base/premissas)"
contem "documento no formato do painel" '"cliente":"Frota Contrato E2E"'
contem "valor no formato do painel" '"valorEquip":159.9'
confere "altera só as unidades" 200 "$(req admin PUT /api/v1/clientes/$ID_CONTRATO/premissas '{"qtd":15}')"
contem "valor que já estava fica" '"valor_equip":159.9'
confere "premissas sem nada" 400 "$(req admin PUT /api/v1/clientes/$ID_CONTRATO/premissas '{}')"
confere "premissas com valor zero" 400 "$(req admin PUT /api/v1/clientes/$ID_CONTRATO/premissas '{"valor_equip":0}')"
confere "premissas de cliente inexistente" 404 "$(req admin PUT /api/v1/clientes/999999/premissas '{"qtd":3}')"
confere "troca de token recusado" 400 "$(req admin PUT /api/v1/clientes/$ID_CONTRATO/token '{"token":"token.recusado-3"}')"
confere "checklist: token recusado não foi salvo" 200 "$(req admin GET /api/v1/clientes/$ID_CONTRATO/implantacao)"
contem "continua sem token" '"chave":"token","titulo":"[^"]*","estado":"pendente"'
confere "troca de token aceito" 200 "$(req admin PUT /api/v1/clientes/$ID_CONTRATO/token '{"token":"token.de.teste-456"}')"
contem "troca de token começa a busca" '"busca_iniciada":true'
nao_contem "troca não devolve o token" "token.de.teste"
# a primeira busca roda em segundo plano contra a API falsa: em poucos segundos o checklist mostra os dados
ok_busca=""
for _ in $(seq 1 40); do
  req admin GET /api/v1/clientes/$ID_CLI/implantacao >/dev/null
  if grep -q '"chave":"primeira_busca","titulo":"[^"]*","estado":"ok"' "$TMP/resp"; then ok_busca=1; break; fi
  sleep 1
done
confere "a primeira busca termina e o checklist mostra" 1 "${ok_busca:-0}"
contem "o checklist conta os itens" '"total":8'
confere "checklist de todos os clientes" 200 "$(req admin GET /api/v1/clientes/implantacao)"
contem "lista com o cliente" '"nome":"Cliente E2E"'
confere "checklist de cliente inexistente" 404 "$(req admin GET /api/v1/clientes/999999/implantacao)"
confere "cliente sem nome" 400 "$(req admin POST /api/v1/clientes '{"nome":""}')"
confere "cliente repetido" 409 "$(req admin POST /api/v1/clientes '{"nome":"Cliente E2E"}')"
confere "admin cadastra cliente sem token" 201 "$(req admin POST /api/v1/clientes '{"nome":"Sem Token E2E"}')"
ID_SEM=$(campo id)
confere "busca de cliente sem token" 400 "$(req admin POST /api/v1/clientes/$ID_SEM/coleta)"
confere "lista de clientes" 200 "$(req admin GET /api/v1/clientes)"
nao_contem "lista sem token" "token.de.teste"
confere "registros com datas válidas" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/registros?inicio=2026-10-01&fim=2026-10-02")"
confere "registros sem datas" 400 "$(req admin GET /api/v1/clientes/$ID_CLI/registros)"
confere "registros com período invertido" 400 "$(req admin GET "/api/v1/clientes/$ID_CLI/registros?inicio=2026-10-05&fim=2026-10-01")"
confere "id de cliente inválido" 400 "$(req admin GET /api/v1/clientes/abc/odometros)"
confere "cliente inexistente" 404 "$(req admin GET /api/v1/clientes/999999/odometros)"
confere "premiação com mês inválido" 400 "$(req admin GET "/api/v1/clientes/$ID_CLI/premiacoes?mes=2026-13")"
confere "premiação" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/premiacoes?mes=2026-10")"
confere "situação da busca" 200 "$(req admin GET /api/v1/clientes/$ID_CLI/coleta)"
confere "mensagens enviadas do cliente" 200 "$(req admin GET /api/v1/clientes/$ID_CLI/mensagens/enviadas)"
contem "sem mensagens enviadas ainda" '"dados":\[\]'
confere "mensagens enviadas de cliente inexistente" 404 "$(req admin GET /api/v1/clientes/999999/mensagens/enviadas)"
confere "salva telefone do motorista" 200 "$(req admin PUT /api/v1/clientes/$ID_CLI/mensagens/telefone '{"motorista":"Motorista E2E","telefone":"(11) 90000-0000"}')"
contem "telefone gravado com o 55" '"telefone":"5511900000000"'
confere "telefone inválido" 400 "$(req admin PUT /api/v1/clientes/$ID_CLI/mensagens/telefone '{"motorista":"Motorista E2E","telefone":"123"}')"
confere "telefone sem motorista" 400 "$(req admin PUT /api/v1/clientes/$ID_CLI/mensagens/telefone '{"telefone":"11900000000"}')"
confere "telefone de cliente inexistente" 404 "$(req admin PUT /api/v1/clientes/999999/mensagens/telefone '{"motorista":"X","telefone":"11900000000"}')"
confere "condutores do cliente" 200 "$(req admin GET /api/v1/clientes/$ID_CLI/condutores)"
confere "condutores de cliente inexistente" 404 "$(req admin GET /api/v1/clientes/999999/condutores)"
confere "apaga telefone (vazio)" 200 "$(req admin PUT /api/v1/clientes/$ID_CLI/mensagens/telefone '{"motorista":"motorista e2e","telefone":""}')"
confere "cadastra gestor da frota" 200 "$(req admin PUT /api/v1/clientes/$ID_CLI/gestores '{"nome":"Gestor E2E","telefone":"(11) 98888-0000"}')"
contem "telefone do gestor com o 55" '"telefone":"5511988880000"'
confere "partes do resumo do gestor" 200 "$(req admin GET /api/v1/mensagens/gestor/secoes)"
contem "lista as partes" '"chave":"atencao"'
confere "gestor com partes escolhidas" 200 "$(req admin PUT /api/v1/clientes/$ID_CLI/gestores '{"nome":"Gestor Partes","telefone":"11988881111","secoes":["atencao","nota"]}')"
contem "partes na ordem da mensagem" '"secoes":\["nota","atencao"\]'
confere "gestor com parte desconhecida" 400 "$(req admin PUT /api/v1/clientes/$ID_CLI/gestores '{"telefone":"11988881111","secoes":["xyz"]}')"
confere "lista gestores com as partes" 200 "$(req admin GET /api/v1/clientes/$ID_CLI/gestores)"
contem "partes gravadas" '"secoes":\["nota","atencao"\]'
contem "sem frequência escolhida recebe o diário" '"frequencias":\["diario"\]'
confere "gestor semanal e mensal" 200 "$(req admin PUT /api/v1/clientes/$ID_CLI/gestores '{"nome":"Gestor Partes","telefone":"11988881111","frequencias":["mensal","semanal"]}')"
contem "frequências na ordem" '"frequencias":\["semanal","mensal"\]'
confere "gestor com frequência desconhecida" 400 "$(req admin PUT /api/v1/clientes/$ID_CLI/gestores '{"telefone":"11988881111","frequencias":["anual"]}')"
confere "resumo semanal do gestor" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/mensagens/gestor?dia=2026-10-07&periodo=semanal")"
contem "semanal só com o gestor semanal" '"nome":"Gestor Partes"'
confere "resumo mensal do gestor" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/mensagens/gestor?dia=2026-10-07&periodo=mensal")"
contem "mensal fecha o mês anterior" 'setembro de 2026'
confere "marca resumo semanal enviado" 200 "$(req admin PUT /api/v1/clientes/$ID_CLI/mensagens/gestor/enviada '{"dia":"2026-10-07","periodo":"semanal","telefone":"11988881111"}')"
confere "resumo com período desconhecido" 400 "$(req admin GET "/api/v1/clientes/$ID_CLI/mensagens/gestor?dia=2026-10-07&periodo=anual")"
confere "retrospectiva de um mês fechado" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/retrospectiva?mes=2026-09")"
contem "retrospectiva com o mês e o cliente" '"mes":"Setembro"'
contem "retrospectiva com dados reais" '"fict":false'
confere "retrospectiva do mês atual" 400 "$(req admin GET "/api/v1/clientes/$ID_CLI/retrospectiva?mes=$(date +%Y-%m)")"
confere "retrospectiva com mês inválido" 400 "$(req admin GET "/api/v1/clientes/$ID_CLI/retrospectiva?mes=2026-13")"
confere "leitor vê a retrospectiva" 200 "$(req leitor GET "/api/v1/clientes/$ID_CLI/retrospectiva?mes=2026-09")"
confere "retrospectiva de cliente inexistente" 404 "$(req admin GET "/api/v1/clientes/999999/retrospectiva?mes=2026-09")"
confere "retrospectiva do trimestre" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/retrospectiva?periodo=2026-T3")"
contem "trimestre com o título e a palavra" '"mes":"3º trimestre"'
contem "trimestre comparado com o anterior" '"periodo":"trimestre"'
confere "retrospectiva do ano" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/retrospectiva?periodo=2025")"
contem "ano com o rótulo" '"rotulo":"2025"'
confere "retrospectiva do semestre ainda aberto" 400 "$(req admin GET "/api/v1/clientes/$ID_CLI/retrospectiva?periodo=$(date +%Y)-S2")"
confere "retrospectiva com período inválido" 400 "$(req admin GET "/api/v1/clientes/$ID_CLI/retrospectiva?periodo=2026-T5")"

echo "== link da retrospectiva para o cliente"
confere "gerar link sem nomes" 200 "$(req admin POST "/api/v1/clientes/$ID_CLI/retrospectiva/links" '{"periodo":"2026-T3","dias":7,"com_nomes":false,"meta_motor":10,"diesel":6.2}')"
RETRO_CAMINHO=$(campo caminho)
RETRO_LINK=$(campo id)
contem "link com o token só na criação" '"token":"'
confere "caminho do link" 1 "$(echo "$RETRO_CAMINHO" | grep -c '^/retrospectiva/[A-Za-z0-9_-]\{43\}$')"
confere "página pública abre sem login" 200 "$(curl -s -o "$TMP/resp" -w '%{http_code}' "$BASE$RETRO_CAMINHO")"
contem "página pública com o período" '3º trimestre'
contem "página pública com dados reais" '"fict":false'
contem "página pública com o tipo do período" '"tipo":"trimestral"'
contem "página pública não indexada" 'name="robots" content="noindex'
nao_contem "página pública sem o token da API" 'token_gobrax'
csp=$(curl -s -D - -o /dev/null "$BASE$RETRO_CAMINHO" | grep -ci "content-security-policy: default-src 'none'")
confere "página pública com CSP fechada" 1 "$csp"
confere "lista dos links" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/retrospectiva/links")"
contem "lista conta o acesso" '"acessos":2'
nao_contem "lista sem o token" '"token"'
confere "leitor não gera link" 403 "$(req leitor POST "/api/v1/clientes/$ID_CLI/retrospectiva/links" '{"periodo":"2026-T3"}')"
confere "link de período aberto" 400 "$(req admin POST "/api/v1/clientes/$ID_CLI/retrospectiva/links" "{\"periodo\":\"$(date +%Y-%m)\"}")"
confere "link com validade demais" 400 "$(req admin POST "/api/v1/clientes/$ID_CLI/retrospectiva/links" '{"periodo":"2026-T3","dias":365}')"
confere "revogar link de outro cliente" 404 "$(req admin DELETE "/api/v1/clientes/999999/retrospectiva/links/$RETRO_LINK")"
confere "revogar link" 200 "$(req admin DELETE "/api/v1/clientes/$ID_CLI/retrospectiva/links/$RETRO_LINK")"
confere "link revogado não abre" 404 "$(curl -s -o "$TMP/resp" -w '%{http_code}' "$BASE$RETRO_CAMINHO")"
contem "link revogado explica" 'Retrospectiva indisponível'
confere "link inventado não abre" 404 "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/retrospectiva/AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")"
confere "link estranho não abre" 404 "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/retrospectiva/x")"
confere "apaga gestor com partes" 200 "$(req admin DELETE "/api/v1/clientes/$ID_CLI/gestores?telefone=11988881111")"
confere "gestor sem telefone" 400 "$(req admin PUT /api/v1/clientes/$ID_CLI/gestores '{"nome":"Gestor E2E"}')"
confere "lista gestores" 200 "$(req admin GET /api/v1/clientes/$ID_CLI/gestores)"
contem "gestor na lista" '"nome":"Gestor E2E"'
confere "compilado do gestor" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/mensagens/gestor?dia=2026-10-01")"
contem "compilado com o texto" '"texto":"Bom dia'
confere "compilado com dia futuro" 400 "$(req admin GET "/api/v1/clientes/$ID_CLI/mensagens/gestor?dia=2999-01-01")"
confere "marca compilado enviado" 200 "$(req admin PUT /api/v1/clientes/$ID_CLI/mensagens/gestor/enviada '{"dia":"2026-10-01","telefone":"11988880000"}')"
confere "marca compilado de telefone que não é gestor" 404 "$(req admin PUT /api/v1/clientes/$ID_CLI/mensagens/gestor/enviada '{"dia":"2026-10-01","telefone":"11977770000"}')"
confere "compilado mostra enviado" 200 "$(req admin GET "/api/v1/clientes/$ID_CLI/mensagens/gestor?dia=2026-10-01")"
contem "gestor marcado" '"enviada":"20'
confere "leitor vê o compilado" 200 "$(req leitor GET "/api/v1/clientes/$ID_CLI/mensagens/gestor?dia=2026-10-01")"
contem "leitor sem o telefone do gestor" '"telefone":""'
confere "leitor não vê gestores" 403 "$(req leitor GET /api/v1/clientes/$ID_CLI/gestores)"
confere "leitor não cadastra gestor" 403 "$(req leitor PUT /api/v1/clientes/$ID_CLI/gestores '{"telefone":"11900000000"}')"
confere "apaga gestor" 200 "$(req admin DELETE "/api/v1/clientes/$ID_CLI/gestores?telefone=5511988880000")"

echo "== permissões do leitor"
confere "leitor vê clientes" 200 "$(req leitor GET /api/v1/clientes)"
confere "leitor vê registros" 200 "$(req leitor GET "/api/v1/clientes/$ID_CLI/registros?inicio=2026-10-01&fim=2026-10-02")"
confere "leitor não pede busca" 403 "$(req leitor POST /api/v1/clientes/$ID_CLI/coleta)"
confere "leitor não vê os condutores" 403 "$(req leitor GET /api/v1/clientes/$ID_CLI/condutores)"
confere "leitor não grava telefone" 403 "$(req leitor PUT /api/v1/clientes/$ID_CLI/mensagens/telefone '{"motorista":"X","telefone":"11900000000"}')"
confere "leitor não cadastra cliente" 403 "$(req leitor POST /api/v1/clientes '{"nome":"Invasor"}')"
confere "leitor não troca token" 403 "$(req leitor PUT /api/v1/clientes/$ID_CLI/token '{"token":"abc"}')"
confere "leitor vê o checklist de implantação" 200 "$(req leitor GET /api/v1/clientes/implantacao)"
confere "leitor vê o checklist de um cliente" 200 "$(req leitor GET /api/v1/clientes/$ID_CLI/implantacao)"
confere "leitor não confere token" 403 "$(req leitor POST /api/v1/clientes/verificar-token '{"token":"abc"}')"
confere "leitor não grava contrato" 403 "$(req leitor PUT /api/v1/clientes/$ID_CLI/premissas '{"qtd":3}')"
confere "leitor não lista usuários" 403 "$(req leitor GET /api/v1/usuarios)"
confere "leitor não cria usuário" 403 "$(req leitor POST /api/v1/usuarios '{"nome":"X","email":"x2.e2e@exemplo.com","papel":"admin"}')"
confere "leitor não vira admin" 403 "$(req leitor PUT /api/v1/usuarios/$ID_LEITOR '{"papel":"admin","ativo":true}')"
confere "leitor não gera convite" 403 "$(req leitor POST /api/v1/usuarios/$ID_COLAB/convite)"

echo "== painel e base do painel"
confere "painel sem login volta para a entrada" 302 "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/painel")"
confere "painel com login" 200 "$(req admin GET /painel)"
contem "painel com o ícone da Gobrax na aba" 'rel="icon"'
confere "painel clássico vai para o painel" 302 "$(req admin GET /painel/classico)"
confere "favicon.ico vai para o ícone" 301 "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/favicon.ico")"
confere "dados da API para o painel" 200 "$(req leitor GET /api/v1/painel/dados)"
contem "clientes nos dados do painel" "Cliente E2E"
confere "admin grava documento" 200 "$(req admin PUT /api/v1/base/tratativas/t1 '{"cliente":"Cliente E2E","etapa":"aberta"}')"
confere "leitor lê a base" 200 "$(req leitor GET /api/v1/base/tratativas)"
contem "documento gravado volta" '"etapa":"aberta"'
confere "leitor não grava na base" 403 "$(req leitor PUT /api/v1/base/tratativas/t2 '{"x":1}')"
confere "leitor não apaga da base" 403 "$(req leitor DELETE /api/v1/base/tratativas/t1)"
confere "coleção fora da lista" 400 "$(req admin PUT /api/v1/base/usuarios/x '{"x":1}')"
confere "documento que não é objeto" 400 "$(req admin PUT /api/v1/base/tratativas/t3 '[1,2]')"
confere "colaborador cria documento" 201 "$(req colab POST /api/v1/base/tratativas '{"cliente":"Cliente E2E"}')"
confere "colaborador apaga documento" 200 "$(req colab DELETE /api/v1/base/tratativas/t1)"

echo "== permissões do colaborador"
confere "colaborador não lista usuários" 403 "$(req colab GET /api/v1/usuarios)"
confere "colaborador não cadastra cliente" 403 "$(req colab POST /api/v1/clientes '{"nome":"Invasor"}')"
confere "colaborador não troca token" 403 "$(req colab PUT /api/v1/clientes/$ID_CLI/token '{"token":"abc"}')"
confere "colaborador não confere token" 403 "$(req colab POST /api/v1/clientes/verificar-token '{"token":"abc"}')"
confere "colaborador grava contrato e diesel" 200 "$(req colab PUT /api/v1/clientes/$ID_CLI/premissas '{"valor_equip":200,"qtd":3,"uf":"pr"}')"
confere "colaborador vê o checklist" 200 "$(req colab GET /api/v1/clientes/$ID_CLI/implantacao)"
contem "contrato do colaborador no checklist" 'R$ 200,00 por unidade'
confere "colaborador passa do perfil na busca (cliente inexistente)" 404 "$(req colab POST /api/v1/clientes/999999/coleta)"

echo "== senha errada e trava de tentativas"
confere "senha errada" 401 "$(req tmp POST /api/v1/auth/entrar '{"email":"trava.e2e@exemplo.com","senha":"errada123456"}' 203.0.113.1)"
contem "mensagem genérica" "e-mail ou senha incorretos"
confere "e-mail desconhecido dá a mesma resposta" 401 "$(req tmp POST /api/v1/auth/entrar '{"email":"ninguem.e2e@exemplo.com","senha":"errada123456"}' 203.0.113.1)"
contem "mesma mensagem" "e-mail ou senha incorretos"
for i in 1 2 3 4; do req tmp POST /api/v1/auth/entrar '{"email":"trava.e2e@exemplo.com","senha":"errada123456"}' "203.0.113.1$i" >/dev/null; done
confere "5 erros travam o e-mail, mesmo com a senha certa" 401 "$(req tmp POST /api/v1/auth/entrar '{"email":"trava.e2e@exemplo.com","senha":"'$SENHA'"}' 203.0.113.50)"
contem "mensagem da trava" "muitas tentativas"
for i in $(seq 1 20); do req tmp POST /api/v1/auth/entrar '{"email":"robo'$i'.e2e@exemplo.com","senha":"errada123456"}' 203.0.113.99 >/dev/null; done
confere "20 erros travam o IP" 401 "$(req tmp POST /api/v1/auth/entrar '{"email":"colab.e2e@exemplo.com","senha":"'$SENHA'"}' 203.0.113.99)"
confere "outra pessoa, de outro IP, entra normalmente" 200 "$(req colab2 POST /api/v1/auth/entrar '{"email":"colab.e2e@exemplo.com","senha":"'$SENHA'"}' 203.0.113.100)"

echo "== sair e sessão"
COOKIE_VELHO=$(cookie colab2)
confere "sair" 200 "$(req colab2 POST /api/v1/auth/sair)"
confere "depois de sair, sem acesso" 401 "$(req colab2 GET /api/v1/auth/eu)"
confere "o cookie antigo não vale mais" 401 "$(curl -s -o /dev/null -w '%{http_code}' -b "rg_sessao=$COOKIE_VELHO" "$BASE/api/v1/auth/eu")"

if [ -n "${SQL_CMD:-}" ]; then
  confere "colaborador entra de novo" 200 "$(req colab3 POST /api/v1/auth/entrar '{"email":"colab.e2e@exemplo.com","senha":"'$SENHA'"}' 203.0.113.101)"
  $SQL_CMD "UPDATE sessoes SET expira_em = now() - interval '1 minute' WHERE usuario_id = $ID_COLAB" >/dev/null
  confere "sessão vencida não entra" 401 "$(req colab3 GET /api/v1/auth/eu)"
fi

echo "== troca de perfil e desativação (admin)"
confere "leitor logado antes da troca" 200 "$(req leitor GET /api/v1/auth/eu)"
confere "admin promove leitor a colaborador" 200 "$(req admin PUT /api/v1/usuarios/$ID_LEITOR '{"papel":"colaborador","ativo":true}')"
confere "a sessão antiga do leitor caiu" 401 "$(req leitor GET /api/v1/auth/eu)"
confere "admin desativa colaborador" 200 "$(req admin PUT /api/v1/usuarios/$ID_COLAB '{"papel":"colaborador","ativo":false}')"
confere "desativado não entra" 403 "$(req tmp POST /api/v1/auth/entrar '{"email":"colab.e2e@exemplo.com","senha":"'$SENHA'"}' 203.0.113.102)"
confere "não gera convite para desativado" 403 "$(req admin POST /api/v1/usuarios/$ID_COLAB/convite)"
ID_ADMIN=$(req admin GET /api/v1/auth/eu >/dev/null; campo id)
confere "único admin não deixa de ser admin" 409 "$(req admin PUT /api/v1/usuarios/$ID_ADMIN '{"papel":"leitor","ativo":true}')"
confere "único admin não se desativa" 409 "$(req admin PUT /api/v1/usuarios/$ID_ADMIN '{"papel":"admin","ativo":false}')"
confere "usuário inexistente" 404 "$(req admin PUT /api/v1/usuarios/999999 '{"papel":"leitor","ativo":true}')"

echo "== esqueci minha senha (código por e-mail)"
confere "pedido para e-mail desconhecido responde igual" 200 "$(req tmp POST /api/v1/auth/codigo '{"email":"ninguem.e2e@exemplo.com"}' 203.0.113.120)"
contem "mensagem neutra" "Se este e-mail estiver cadastrado"
confere "código errado" 400 "$(req tmp POST /api/v1/auth/codigo/confirmar '{"email":"leitor.e2e@exemplo.com","codigo":"000000","senha":"'$SENHA'X1"}' 203.0.113.121)"
if [ -n "${LOGS_CMD:-}" ]; then
  confere "leitor entra (sessão que deve cair)" 200 "$(req leitor2 POST /api/v1/auth/entrar '{"email":"leitor.e2e@exemplo.com","senha":"'$SENHA'"}' 203.0.113.122)"
  confere "leitor pede código" 200 "$(req tmp POST /api/v1/auth/codigo '{"email":"leitor.e2e@exemplo.com"}' 203.0.113.123)"
  confere "segundo pedido antes de 1 minuto" 429 "$(req tmp POST /api/v1/auth/codigo '{"email":"leitor.e2e@exemplo.com"}' 203.0.113.123)"
  sleep 1
  CODIGO=$($LOGS_CMD 2>/dev/null | grep "para leitor.e2e@exemplo.com: Seu código de acesso" | tail -1 | sed -n 's/.*acesso: \([0-9]\{6\}\).*/\1/p')
  confere "código achado no log de teste" 6 "${#CODIGO}"
  NOVA='NovaSenhaE2e987'
  confere "código certo grava a senha nova" 200 "$(req leitor3 POST /api/v1/auth/codigo/confirmar '{"email":"leitor.e2e@exemplo.com","codigo":"'"$CODIGO"'","senha":"'$NOVA'"}' 203.0.113.124)"
  confere "já entra logado" 200 "$(req leitor3 GET /api/v1/auth/eu)"
  confere "a sessão aberta com a senha velha caiu" 401 "$(req leitor2 GET /api/v1/auth/eu)"
  confere "código não vale duas vezes" 400 "$(req tmp POST /api/v1/auth/codigo/confirmar '{"email":"leitor.e2e@exemplo.com","codigo":"'"$CODIGO"'","senha":"OutraSenha1234"}' 203.0.113.125)"
  confere "senha velha não entra" 401 "$(req tmp POST /api/v1/auth/entrar '{"email":"leitor.e2e@exemplo.com","senha":"'$SENHA'"}' 203.0.113.126)"
  confere "senha nova entra" 200 "$(req tmp POST /api/v1/auth/entrar '{"email":"leitor.e2e@exemplo.com","senha":"'$NOVA'"}' 203.0.113.127)"
  contem "perfil novo (colaborador)" '"papel":"colaborador"'
fi

rm -rf "$TMP"
echo
echo "$((total - falhas)) de $total verificações passaram"
[ "$falhas" -eq 0 ]
