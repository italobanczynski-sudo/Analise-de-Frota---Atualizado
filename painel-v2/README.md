# Painel novo · GO360 (Gobrax)

Painel com a identidade visual Gobrax, num único HTML (JS puro, sem framework). Só lê e mostra: não tem formulário de preenchimento.

## Onde roda e de onde vêm os dados

| Onde | Dados |
|---|---|
| Servidor, em `/painel` (com login) | Os reais: o que o servidor busca de hora em hora na API Gobrax |
| Arquivo aberto direto | Simulados (selo **DADOS SIMULADOS** no topo) |

O painel descobre sozinho em qual dos dois está: se `/api/v1/auth/eu` responde, está na plataforma.

No servidor, ele lê:

| Rota | Para quê |
|---|---|
| `/api/v1/painel/dados` | Dia a dia de cada veículo (último ano), motoristas vinculados, odômetro e premiação |
| `/api/v1/clientes/:id/ao-vivo` | Posição agora e rastro de hoje (mapa e trajeto do dia), atualizado a cada 2 minutos |
| `/api/v1/clientes/:id/mensagens/enviadas` | Evolução da nota depois das mensagens marcadas como enviadas |
| `/api/v1/clientes/:id/condutores` | Telefone do condutor para o botão WhatsApp (só CS e administrador) |
| `/api/v1/clientes/:id/mensagens?dia=` | Mensagens do dia com o texto que o robô envia; `PUT`/`DELETE .../mensagens/enviada` marca e desmarca |
| `PUT /api/v1/clientes/:id/mensagens/telefone` | Cadastra ou apaga o telefone do condutor (só CS e administrador) |
| `PUT /api/v1/clientes/:id/condutores/desligado` | Desliga (ou reativa) o condutor: sai das telas de motoristas, da fila de mensagens e do robô (só CS e administrador) |
| `/api/v1/clientes/:id/retrospectiva?periodo=` | Números do período fechado (mês, trimestre, semestre ou ano) para a tela Retrospectiva |
| `/api/v1/clientes/:id/retrospectiva/links` | Gerar, listar e revogar o link da retrospectiva para o cliente |
| `/mapa/:z/:x/:y` | Mapa-base do OpenStreetMap, servido pelo próprio servidor |

É o único painel: o clássico (`index.html`) saiu em 26/11/2026 e `/painel/classico` redireciona para `/painel`. A fila de Mensagens do dia (marcar e desmarcar enviada) e o cadastro de telefones dos condutores ficam em Motoristas › Mensagens e Motoristas › Telefones. Em Telefones, **Importar planilha** recebe as colunas Nome e Telefone coladas do Excel (ou um .csv), confere cada nome com os condutores do cliente e salva de uma vez. **Desligar** (em cada condutor) tira o motorista das telas de motoristas, da fila de mensagens e do robô do WhatsApp; a seção recolhida **Desligados**, no fim da lista, mostra quem foi desligado e permite reativar.

## Retrospectiva

A tela **Retrospectiva** (menu Análise) mostra um período fechado da frota em telas animadas: **Mensal**, **Trimestral**, **Semestral** ou **Anual** (as setas andam um período; cada tipo guarda o seu). É sempre comparado com o período anterior do mesmo tamanho, e os textos da tela animada falam em "trimestre", "semestre" ou "ano". As telas, no estilo "Wrapped", mostram km, nota média, Faixa Verde, diesel economizado, motor ligado parado, faixas da Nota Gobrax, pódio, destaques, maior evolução, evolução da nota e o ponto de atenção. A tela animada é `src/retrospectiva.html`, que o build embute como texto (`RETRO_TPL`). O painel troca o bloco entre `/*RETRO_DATA_START*/` e `/*RETRO_DATA_END*/` pelos números do servidor e mostra num iframe (`srcdoc`, `sandbox="allow-scripts"`).

- Telas novas: **Desde o início do projeto** (litros de diesel a menos, economia em reais, km/L, nota e produtividade contra a linha de base da tela Estudo do projeto), **Todos os indicadores Gobrax** (consumo, Faixa Verde e os percentuais, contra o período anterior) e **Mensagens enviadas e Nota Gobrax** (as análises do dia enviadas aos condutores no período e a nota de quem recebeu). Projeto e mensagens são calculados pelo painel e guardados no link, porque a página pública não lê o painel.
- **O que mandar ao cliente**: caixas para escolher as telas (a abertura e o encerramento sempre vão). A escolha vale para a prévia, o arquivo baixado e o link; tela sem dado aparece com o motivo de ficar de fora.
- A plataforma não tem meta por grupo de bonificação nem rota. Por isso as telas comparam com o período anterior, a de rotas fica de fora, e a tela sem dado não aparece.
- A meta de motor ligado parado e o diesel vêm das Regras.
- **Link para o cliente** (colaborador e admin): escolha a validade (7, 30 ou 90 dias) e se mostra os nomes dos condutores, e clique em **Gerar link**. O cliente abre `/retrospectiva/<token>` no celular, sem login, e vê só aquela retrospectiva. O link aparece só na hora (Copiar ou WhatsApp); depois, a lista mostra validade e acessos e permite **Revogar**. Sem nomes, os condutores viram "Condutor 1", "Condutor 2"..., para mandar para fora da empresa.
- **Baixar arquivo** gera o HTML pronto, que abre em qualquer navegador e pode ser mandado ao gestor da própria empresa. Ele contém só números e nomes abreviados ("Marcos T."), sem condutores desligados.
- Dentro do painel, a tela avisa por `postMessage` quantas telas montou (`data-telas` no iframe).

## Topo

No canto esquerdo, a saudação com o nome de quem entrou (`nome` de `/api/v1/auth/eu`), pelo horário de Brasília: Bom dia (05:00–11:59), Boa tarde (12:00–17:59), Boa noite. Sem login, só a saudação. Em telas estreitas, só o primeiro nome. A busca (atalho `/`) fica no grupo da direita.

## Montar

```
python painel-v2/build.py      # gera painel-v2/dist/analise-de-frota.html
node testes/painel-v2/rodar.js # varre todas as telas nos dois modos num Chrome sem janela
```

O `dist/` vai para o Git: o Dockerfile copia esse arquivo para dentro do servidor (`api/web/painel/novo.html`). O CI falha se alguém mexer em `src/` e esquecer de remontar.

`node testes/painel-v2/rodar.js --fotos <pasta>` tira capturas das telas principais no modo plataforma (`SO=retro` só uma tela). `--servir 8088` deixa só o servidor de teste no ar para abrir `/painel` no navegador. O iframe da Retrospectiva não monta no tempo virtual do Chrome sem janela, então a varredura confere a tela animada sozinha, com os dados completos e com o mínimo.

## Estrutura

- `src/data.js`    adaptador `Gobrax.api` (servidor ou simulação), agregações e regras de negócio
- `src/ui.js`      formatadores, gráfico de linha, medidores, overlays, estado
- `src/charts.js`  radar, dispersão, barras, calendário, catálogo de indicadores
- `src/maps.js`    mapa Leaflet, agrupamento de veículos, trajeto do dia
- `src/views_a.js` Visão geral, Saúde do cliente, Estudo
- `src/views_b.js` Frota e Motoristas
- `src/views_d.js` gráficos dos Motoristas, Mensagens, Plano de ação
- `src/views_c.js` Regras e integração
- `src/views_e.js` Retrospectiva mensal, trimestral, semestral ou anual e o link para o cliente (a tela animada é `src/retrospectiva.html`)
- `src/app.js`     rotas, ações, conta, sino de notificações
- `src/style.css`  Design System Gobrax
- `vendor/`        Leaflet 1.9.4 embutido

## Regras de cálculo que valem para todas as telas

- Comparar com **Mês anterior** = os mesmos dias um mês antes: 01/12 a 05/12 contra 01/11 a 05/11; 01/03 a 31/03 contra 01/02 a 28/02 (ou 29/02). O dia de hoje entra no período como sempre. **Período anterior** = a mesma quantidade de dias logo antes.
- Motorista desligado não aparece em nenhuma lista, ranking, gráfico por motorista, premiação, mensagens ou busca. Os totais da frota e de cada veículo continuam com o que ele rodou. O painel sabe quem é desligado pela lista de condutores (CS e administrador) e pelo que o servidor mandar em `/painel/dados` (`desligados` do cliente ou `desligado` em cada motorista); funciona com ou sem o servidor já ter tirado os desligados.

- Cada linha de Motoristas é um motorista (vínculos da API, `motoristas` de `/painel/dados`), com o dado só do tempo em que ele estava vinculado a cada veículo; quem só revezou um veículo também aparece. Cliente sem motorista vinculado na API (e o modo simulado) continua com uma linha por veículo. A linha de base da economia é a mesma da frota.
- Na Frota, cada veículo mostra o motorista que mais o dirigiu no período.
- Nota Gobrax: a performance diária da API não traz nota (o servidor grava vazio). O painel usa a nota do mês de cada motorista na premiação Gobrax (v2/driversOverview) em cada dia em que ele dirigiu o veículo. Por isso a nota muda de mês em mês, não de dia em dia.
- Dia sem litros ou sem km fica fora do consumo. Indicador que a API não trouxe (nota, faixa verde, motor ocioso) fica fora da média daquele indicador; não vira zero.
- Registro com consumo fora de 1 a 7 km/l ou mais de 1.200 km no dia fica fora das médias (aba Frota › Qualidade do dado).
- Nota e premiação: quando a API traz a premiação oficial do mês (v2/driversOverview), a tela mostra ela; nos outros meses, uma estimativa pela regra da tela Regras e integração.
- Estudo do projeto: o início é o primeiro dia com dado dentro do último ano guardado no servidor. Unidades = veículos com dado; valor por unidade = premissa da tela Regras.
