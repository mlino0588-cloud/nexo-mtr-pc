param([switch]$SelfTest)

Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
$ErrorActionPreference = 'Stop'

$created = $false
$mutex = New-Object Threading.Mutex($true,'Local\NexoMTRTray',[ref]$created)
if(-not $created) { exit 0 }

$root = Join-Path $env:APPDATA 'NexoMTR'
$pidPath = Join-Path $root 'tray.pid'
$openUi = Join-Path $PSScriptRoot 'open-ui.vbs'
$iconPath = Join-Path $PSScriptRoot 'nexo-flower.ico'
New-Item -ItemType Directory -Force -Path $root | Out-Null
[IO.File]::WriteAllText($pidPath,[string]$PID)

$notify = New-Object Windows.Forms.NotifyIcon
$notify.Text = 'Nexo MTR'
if(Test-Path $iconPath) {
  $trayIcon = New-Object Drawing.Icon($iconPath)
} else {
  $trayIcon = [Drawing.SystemIcons]::Application
}
$notify.Icon = $trayIcon

$menu = New-Object Windows.Forms.ContextMenuStrip
$openItem = $menu.Items.Add('Abrir Nexo MTR')
$statusItem = $menu.Items.Add('Status')
$menu.Items.Add('-') | Out-Null
$exitItem = $menu.Items.Add('Sair')

$open = {
  Start-Process -FilePath 'wscript.exe' -ArgumentList ('"' + $openUi + '"')
}
$openItem.Add_Click($open)
$notify.Add_DoubleClick($open)
$statusItem.Add_Click({
  $agent = Get-Process -Name 'nexo-mtr' -ErrorAction SilentlyContinue
  $message = if($agent) { 'Nexo MTR esta ativo em segundo plano.' } else { 'Nexo MTR nao esta ativo. Abra o aplicativo para reconectar.' }
  [Windows.Forms.MessageBox]::Show($message,'Nexo MTR') | Out-Null
})
$exitItem.Add_Click({
  Get-Process -Name 'nexo-mtr' -ErrorAction SilentlyContinue | Stop-Process
  $notify.Visible = $false
  [Windows.Forms.Application]::Exit()
})

$notify.ContextMenuStrip = $menu
$notify.Visible = $false
if($SelfTest) {
  if($menu.Items.Count -ne 4) { throw 'Tray self-test: expected four menu items' }
  if($openItem.Text -ne 'Abrir Nexo MTR') { throw 'Tray self-test: open item missing' }
  if(-not (Test-Path $openUi)) { throw 'Tray self-test: UI launcher missing' }
  Write-Output 'Nexo MTR tray self-test passed'
  $notify.Dispose()
  if($trayIcon -ne [Drawing.SystemIcons]::Application) { $trayIcon.Dispose() }
  Remove-Item $pidPath -Force -ErrorAction SilentlyContinue
  $mutex.ReleaseMutex()
  $mutex.Dispose()
  exit 0
}
$notify.Visible = $true
try {
  [Windows.Forms.Application]::Run()
} finally {
  $notify.Visible = $false
  $notify.Dispose()
  if($trayIcon -ne [Drawing.SystemIcons]::Application) { $trayIcon.Dispose() }
  Remove-Item $pidPath -Force -ErrorAction SilentlyContinue
  $mutex.ReleaseMutex()
  $mutex.Dispose()
}
