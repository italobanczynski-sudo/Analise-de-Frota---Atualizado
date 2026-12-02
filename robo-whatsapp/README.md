# Robô do WhatsApp

Todo dia às 08:00 manda a análise de ontem (Mensagens do dia) a cada motorista **com telefone cadastrado** e marca como enviada na plataforma. Roda neste computador, com o WhatsApp Web aberto por baixo, sem janela.

> **Risco:** automatizar o WhatsApp Web é contra os Termos do WhatsApp e o número pode ser bloqueado. Use um número só para o robô, nunca o pessoal nem o da empresa. As pausas aleatórias entre mensagens (25–60 s) diminuem o risco, não o eliminam.

## Instalar (uma vez)

1. Na plataforma, em **Configurações › Usuários**, crie um usuário para o robô com papel **Colaborador** e crie a senha pelo convite.
2. Nesta pasta: `npm install`.
3. Copie `.env.example` para `.env` e preencha `ROBO_EMAIL` e `ROBO_SENHA`. O `.env` não vai para o Git.
4. `npm run parear`: abre o Chrome (não precisa ser o navegador do dia a dia) com o QR Code. No celular do número do robô: **WhatsApp › Dispositivos conectados › Conectar um dispositivo**. A sessão fica em `%LOCALAPPDATA%\robo-whatsapp-gobrax` (pasta sem espaços no caminho: com espaços o WhatsApp Web falha).
5. `npm run teste`: mostra quem receberia a mensagem hoje, sem enviar nada.
6. `powershell -ExecutionPolicy Bypass -File agendar.ps1`: agenda no Windows para todo dia às 08:00. Se o computador estiver desligado nesse horário, roda quando ligar.

## No dia a dia

- Só recebe quem tem telefone em **Mensagens do dia** (campo em cada motorista). Quem já foi marcado como enviado não recebe de novo.
- Se às 08:00 os dados de ontem ainda não chegaram, o robô confere de novo a cada 20 min até 12:00.
- O que aconteceu fica em `logs/AAAA-MM-DD.log` (telefones mascarados).
- O computador precisa estar ligado e com internet. Se o WhatsApp desconectar o aparelho (ex.: celular sem abrir o WhatsApp por 14 dias), rode `npm run parear` de novo.
- Para enviar agora, sem esperar o horário: `npm run enviar`. Para tirar o agendamento: `Unregister-ScheduledTask -TaskName "Robo WhatsApp Gobrax" -Confirm:$false`.

## Resumo do gestor (compilado da frota)

Depois das mensagens dos condutores de cada cliente, o robô manda ao **gestor da frota** uma mensagem diferente: o resumo da frota inteira no dia (nota de premiação, produtividade, condutores avaliados, média geral da frota, indicadores e os 5 condutores que mais precisam de atenção).

- Cadastre o gestor no painel na tela **Gestores** (menu lateral; pode haver mais de um por cliente) e marque o que ele recebe: nota, produtividade, condutores, média, cada indicador, evolução e os 5 condutores que mais precisam de atenção.
- Marque também **quando** ele recebe (pode ser mais de um): **diário** (todo dia, resumo de ontem — o padrão), **semanal** (toda segunda, a semana anterior de segunda a domingo, comparada com a semana antes dela) e **mensal** (dia 1º, o mês anterior comparado com o mês antes dele).
- Cada resumo vai uma vez por período; o envio fica marcado na plataforma, então rodar de novo não repete.
- Se nenhum veículo rodou no dia, o gestor não recebe nada. `npm run teste` mostra a quais gestores mandaria.
- O texto pode ser conferido e mandado à mão em **Motoristas › Mensagens › Resumo do gestor**.
- Para mandar agora o resumo de ontem só aos gestores de um cliente (ou a um gestor pelo nome), fora das 08:00:

```
node robo.mjs teste-gestor "Xtsul" "Lucas"   # só mostra a quem mandaria
node robo.mjs gestor       "Xtsul" "Lucas"   # envia e marca (quem já recebeu não repete)
```

## Comunicado com imagem para os condutores de um cliente

Manda uma imagem (com legenda opcional) a todos os condutores **com telefone** de um cliente, menos os **desligados**. Não mexe nas Mensagens do dia.

```
node robo.mjs teste-comunicado "Caju" comunicados/imagem.png      # só mostra quem receberia
node robo.mjs comunicado "Caju" comunicados/imagem.png ["legenda"]  # envia
```

- O nome do cliente pode ser só um pedaço dele, desde que case com um cliente só.
- Quem já recebeu fica em `logs/comunicado-<imagem>-<cliente>.json` (só nomes): rodar de novo continua de onde parou, sem mandar duas vezes.
- Mesmas pausas e mesmo limite por rodada (`MAX_POR_DIA`) do envio diário. As imagens ficam em `comunicados/`.

### Comunicado programado (sem acessar o computador do robô)

Coloque a imagem em `comunicados/` e uma linha em `comunicados/programados.json`:

```json
[{ "cliente": "Caju", "imagem": "caju-whatsapp-01-12-2026.png", "a_partir": "2026-12-01", "legenda": "" }]
```

Na rodada diária (08:00), a partir do dia marcado, o robô manda o comunicado antes das Mensagens do dia. Quem já recebeu fica em `logs/`, então as rodadas seguintes não repetem. Precisa que o computador do robô esteja com o código atualizado (`git pull`).
