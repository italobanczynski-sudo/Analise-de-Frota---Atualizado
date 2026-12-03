#!/bin/bash
# busca o QR Code do pareamento na máquina da AWS e atualiza qr.png + estado.txt (a página qr.html recarrega sozinha)
export AWS_PROFILE=gobrax AWS_REGION=us-east-2 MSYS_NO_PATHCONV=1 PYTHONIOENCODING=utf-8 PYTHONUTF8=1
# uso: bash aws/parear-qr.sh  (com o pareamento já iniciado na máquina; abra aws/qr.html no navegador)
I=${ROBO_INSTANCIA:-i-05e06b546014dffcb}
D="$(cd "$(dirname "$0")" && pwd)"
ult=""
for n in $(seq 1 60); do
  C=$(aws ssm send-command --instance-ids $I --document-name AWS-RunShellScript --parameters 'commands=["S=$(systemctl is-active robo-parear || true); J=$(journalctl -u robo-parear --no-pager -n 4 -o cat | tail -n 4 | tr \"\\n\" \" \" | cut -c1-300); echo \"ESTADO $S $J\"; if [ -s /tmp/qr.txt ]; then echo QR $(qrencode -t PNG -s 8 -m 2 -o - < /tmp/qr.txt | base64 -w0); fi"]' --query Command.CommandId --output text)
  sleep 4
  O=$(aws ssm get-command-invocation --command-id $C --instance-id $I --query StandardOutputContent --output text 2>/dev/null)
  E=$(echo "$O" | grep '^ESTADO' | cut -c8-)
  echo "$E" > "$D/estado.txt"
  Q=$(echo "$O" | grep '^QR ' | cut -c4-)
  if [ -n "$Q" ] && [ "$Q" != "$ult" ]; then echo "$Q" | base64 -d > "$D/qr.png"; ult="$Q"; echo "$(date +%H:%M:%S) QR novo"; fi
  if echo "$E" | grep -qiE "pareado|conectado|ready|pronto"; then echo "$(date +%H:%M:%S) PAREADO: $E"; exit 0; fi
  if echo "$E" | grep -qE "^(inactive|failed)"; then echo "$(date +%H:%M:%S) PAREAMENTO PAROU: $E"; exit 1; fi
  sleep 6
done
echo "tempo esgotado"
