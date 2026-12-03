# Robô do WhatsApp

Todo dia às 08:00 manda a análise de ontem (Mensagens do dia) a cada motorista **com telefone cadastrado** e marca como enviada na plataforma. Roda neste computador, com o WhatsApp Web aberto por baixo, sem janela.

> **Risco:** automatizar o WhatsApp Web é contra os Termos do WhatsApp e o número pode ser bloqueado. Use um número só para o robô, nunca o pessoal nem o da empresa. As pausas aleatórias entre mensagens (25–60 s) diminuem o risco, não o eliminam.

## Instalar (uma vez)

1. Na plataforma, em **Configurações › Usuários**, crie um usuário para o robô com papel **Colaborador** e crie a senha pelo convite.
2. Nesta pasta: `npm install`.
3. Copie `.env.example` para `.env` e preencha `ROBO_EMAIL` e `ROBO_SENHA`. O `.env` não vai para o Git.
4. `npm run parear`: abre o Chrome (não precisa ser o navegador do dia a dia) com o QR Code. No celular do número do robô: **WhatsApp › Dispositivos conectados › Conectar um dispositivo**. A sessão fica em `%LOCALAPPDATA%\robo-whatsapp-gobrax` (pasta sem espaços no caminho: com espaços o WhatsApp Web falha).
5. `npm run teste`: mostra quem receberia a mensagem hoje, sem enviar nada.
6. No PowerShell **como Administrador**, nesta pasta: `powershell -ExecutionPolicy Bypass -File agendar.ps1`. Agenda no Windows para todo dia às 08:00 de Brasília, mesmo sem ninguém logado. Se o computador estiver desligado nesse horário, roda quando ligar. Sem Administrador: `agendar.ps1 -SoComLogin` (só roda com o usuário logado).

## Rodar numa máquina virtual Windows (sem depender deste computador)

1. Na VM, instale o [Node.js](https://nodejs.org) (versão 20 ou mais nova), o Google Chrome e o Git. Depois, `git clone` do projeto.
2. Siga os passos 2 a 6 do "Instalar" **dentro da VM**, com o mesmo usuário do Windows que vai ficar agendado. O `.env` é criado na VM à mão, nunca copiado por chat ou e-mail. Se o Chrome estiver em outro caminho, ajuste `CHROME`.
3. O pareamento (`npm run parear`) abre o Chrome com o QR Code: faça pela Área de Trabalho Remota. O número do robô pode ficar conectado aqui e na VM ao mesmo tempo (aparelhos conectados).
4. Teste: `Start-ScheduledTask -TaskName "Robo WhatsApp Gobrax"` e acompanhe `logs\`. Pode fechar a Área de Trabalho Remota (de preferência com **Desconectar**). A tarefa continua.
5. A VM precisa estar **ligada** das 08:00 até o fim do envio (até 12:00 se os dados atrasarem): desligue o "auto-shutdown" da nuvem ou deixe-o para depois das 12:00.
6. Com a VM funcionando, **tire o agendamento deste computador** (`Unregister-ScheduledTask -TaskName "Robo WhatsApp Gobrax" -Confirm:$false`): dois robôs na mesma hora podem mandar a mesma mensagem duas vezes.
7. Ao atualizar o robô: `git pull` na VM.

## Rodar na AWS (o jeito atual: sem nenhum computador ligado)

O robô roda numa máquina Linux da AWS (EC2 `robo-whatsapp`, t3.small, us-east-2, perfil `gobrax` da AWS CLI) e manda as
mensagens todo dia às 08:00 de Brasília (timer `robo-whatsapp.timer` do systemd). O agendamento do Windows
(`Robo WhatsApp Gobrax`) fica **desligado** para não mandar em dobro.

- **Acesso:** só pelo Session Manager (sem porta aberta, sem chave SSH). Comandos com `aws ssm send-command`.
- **Código:** `s3://robo-whatsapp-<conta>-us-east-2/robo.tgz` (bucket privado). **Configuração (.env):** Parameter Store,
  `/robo-whatsapp/env` (SecureString). Na máquina, `CHROME=/usr/bin/google-chrome-stable` e `PERFIL_CHROME=/opt/robo-whatsapp/perfil`.
- **Atualizar o robô:** gere o `robo.tgz` (robo.mjs, regras.mjs, package*.json, comunicados), envie ao bucket e rode
  `sudo /usr/local/bin/robo-atualizar` na máquina. Mudou o .env? Atualize o parâmetro e rode o mesmo comando.
- **Instalação da máquina:** `aws/instalar.sh` (user data do EC2: Node 22, Chrome, fuso de Brasília, timer).
- **Parear de novo o WhatsApp** (se pedir QR Code): na máquina,
  `systemd-run --unit=robo-parear --uid=robo --setenv=HOME=/home/robo --setenv=QR_ARQUIVO=/tmp/qr.txt --working-directory=/opt/robo-whatsapp /usr/bin/node robo.mjs parear`;
  aqui, `bash aws/parear-qr.sh` e abra `aws/qr.html` no navegador (o QR atualiza sozinho). Com `QR_ARQUIVO`, o
  pareamento abre o Chrome sem janela e grava o código do QR nesse arquivo em vez de desenhar no terminal.
- **Ver o que aconteceu:** `journalctl -u robo-whatsapp` e `/opt/robo-whatsapp/logs/`.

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
