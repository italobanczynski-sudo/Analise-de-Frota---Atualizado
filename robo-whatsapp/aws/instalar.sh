#!/bin/bash
# Robô do WhatsApp Gobrax: instala Node, Chrome e o robô, e agenda o envio das 08:00 (Brasília)
set -euxo pipefail
exec > /var/log/robo-instalacao.log 2>&1
export DEBIAN_FRONTEND=noninteractive
REGIAO=us-east-2
BUCKET=__BUCKET__   # trocado pelo nome do bucket na hora de criar a máquina

timedatectl set-timezone America/Sao_Paulo
apt-get update
apt-get install -y ca-certificates curl gnupg unzip qrencode fonts-noto-color-emoji fonts-liberation

# AWS CLI (para buscar o código e a configuração)
if ! command -v aws >/dev/null; then
  curl -fsSL https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip -o /tmp/awscli.zip
  unzip -q /tmp/awscli.zip -d /tmp && /tmp/aws/install
fi

# Node 22
curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
apt-get install -y nodejs

# Google Chrome (o WhatsApp Web roda nele, sem janela)
curl -fsSL https://dl.google.com/linux/linux_signing_key.pub | gpg --dearmor -o /usr/share/keyrings/google-chrome.gpg
echo "deb [arch=amd64 signed-by=/usr/share/keyrings/google-chrome.gpg] https://dl.google.com/linux/chrome/deb/ stable main" > /etc/apt/sources.list.d/google-chrome.list
apt-get update && apt-get install -y google-chrome-stable

# usuário próprio do robô
id robo >/dev/null 2>&1 || useradd -m -s /bin/bash robo
mkdir -p /opt/robo-whatsapp && chown robo:robo /opt/robo-whatsapp

# atualizar: baixa o código do bucket e a configuração (.env) do Parameter Store
cat > /usr/local/bin/robo-atualizar <<EOF
#!/bin/bash
set -euo pipefail
cd /opt/robo-whatsapp
aws s3 cp s3://$BUCKET/robo.tgz /tmp/robo.tgz --region $REGIAO --only-show-errors
tar -xzf /tmp/robo.tgz -C /opt/robo-whatsapp
umask 077
aws ssm get-parameter --name /robo-whatsapp/env --with-decryption --region $REGIAO --query Parameter.Value --output text > .env
mkdir -p logs perfil
chown -R robo:robo /opt/robo-whatsapp
sudo -u robo -H bash -c 'cd /opt/robo-whatsapp && PUPPETEER_SKIP_DOWNLOAD=1 npm ci --omit=dev --no-audit --no-fund'
echo "robô atualizado"
EOF
chmod 755 /usr/local/bin/robo-atualizar
/usr/local/bin/robo-atualizar

# envio diário às 08:00 de Brasília (o robô espera os dados até o LIMITE_HORA e termina sozinho)
cat > /etc/systemd/system/robo-whatsapp.service <<'EOF'
[Unit]
Description=Robô do WhatsApp Gobrax (mensagens do dia)
Wants=network-online.target
After=network-online.target

[Service]
Type=simple
User=robo
WorkingDirectory=/opt/robo-whatsapp
ExecStart=/usr/bin/node robo.mjs
TimeoutStartSec=0
RuntimeMaxSec=8h
EOF
cat > /etc/systemd/system/robo-whatsapp.timer <<'EOF'
[Unit]
Description=Robô do WhatsApp Gobrax às 08:00 (Brasília)

[Timer]
OnCalendar=*-*-* 08:00:00 America/Sao_Paulo
Persistent=false

[Install]
WantedBy=timers.target
EOF
systemctl daemon-reload
systemctl enable --now robo-whatsapp.timer
echo "instalação concluída"
