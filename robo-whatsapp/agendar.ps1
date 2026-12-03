# Agenda o robô no Agendador de Tarefas do Windows: todo dia às 08:00 de Brasília (ou assim que o computador ligar, se estava desligado).
# Serve para este computador ou para uma máquina virtual: a hora é convertida para o fuso da máquina (VM na nuvem costuma vir em UTC)
# e a tarefa roda mesmo sem ninguém logado (dá para fechar a Área de Trabalho Remota). Para isso, rode como Administrador.
# Uso, no PowerShell desta pasta:  powershell -ExecutionPolicy Bypass -File agendar.ps1
#   -SoComLogin: o jeito antigo, só roda com o usuário logado (não precisa de Administrador)
# Para tirar o agendamento:         Unregister-ScheduledTask -TaskName "Robo WhatsApp Gobrax" -Confirm:$false
# O pareamento (npm run parear) precisa ser feito com o MESMO usuário do Windows: a sessão do WhatsApp fica no perfil dele.
param([string]$Hora = '08:00', [switch]$SoComLogin)

$pasta = $PSScriptRoot
$node = (Get-Command node -ErrorAction Stop).Source

# 08:00 de Brasília no fuso desta máquina
$fusoBR = [TimeZoneInfo]::FindSystemTimeZoneById('E. South America Standard Time')
$horaBR = [datetime]::ParseExact($Hora, 'HH:mm', [Globalization.CultureInfo]::InvariantCulture)
$horaLocal = [TimeZoneInfo]::ConvertTime($horaBR, $fusoBR, [TimeZoneInfo]::Local)

$acao = New-ScheduledTaskAction -Execute $node -Argument "`"$pasta\robo.mjs`"" -WorkingDirectory $pasta
$quando = New-ScheduledTaskTrigger -Daily -At $horaLocal
$ajustes = New-ScheduledTaskSettingsSet -StartWhenAvailable -WakeToRun -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Hours 5) -MultipleInstances IgnoreNew
$usuario = "$env:USERDOMAIN\$env:USERNAME"
if ($SoComLogin) {
  $quem = New-ScheduledTaskPrincipal -UserId $usuario -LogonType Interactive
} else {
  $admin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
  if (-not $admin) { throw 'Para rodar sem ninguém logado, abra o PowerShell como Administrador (ou use -SoComLogin).' }
  $quem = New-ScheduledTaskPrincipal -UserId $usuario -LogonType S4U   # roda sem login, com o perfil deste usuário
}
Register-ScheduledTask -TaskName 'Robo WhatsApp Gobrax' -Action $acao -Trigger $quando -Settings $ajustes -Principal $quem `
  -Description 'Manda as Mensagens do dia aos motoristas e o resumo aos gestores pelo WhatsApp Web (robo-whatsapp/robo.mjs)' -Force | Out-Null
$modo = if ($SoComLogin) { 'so com o usuario logado' } else { 'mesmo sem ninguem logado' }
Write-Host "Agendado: todo dia as $Hora de Brasilia ($($horaLocal.ToString('HH:mm')) no fuso desta maquina), $modo. Log em $pasta\logs."
Write-Host 'Para testar agora: Start-ScheduledTask -TaskName "Robo WhatsApp Gobrax" e acompanhe o log.'
