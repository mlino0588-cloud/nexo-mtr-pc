param(
  [string]$ConfigPath = "$env:APPDATA\NexoMTR\config.json",
  [switch]$FreshInstall,
  [switch]$SelfTest,
  [switch]$VisibleSelfTest
)

Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Security
$ErrorActionPreference = 'Stop'

$Server = 'https://nexo-mtr-mobile.vercel.app'
$root = Split-Path $ConfigPath
$exe = Join-Path $PSScriptRoot 'nexo-mtr.exe'
$launcher = Join-Path $PSScriptRoot 'start.vbs'
$logoPath = Join-Path $PSScriptRoot 'nexo-flower.jpg'
$iconPath = Join-Path $PSScriptRoot 'nexo-flower.ico'
$script:appList = New-Object System.Collections.ArrayList
$script:agentToken = ''
$nl = [Environment]::NewLine

if($FreshInstall -and (Test-Path $ConfigPath)) {
  try {
    $previous = Get-Content -Raw $ConfigPath | ConvertFrom-Json
    if($previous.uiVersion -ne 2) {
      $backup = Join-Path $root 'config-anterior.json'
      Move-Item -Force $ConfigPath $backup
    }
  } catch {
    $backup = Join-Path $root 'config-anterior.json'
    Move-Item -Force $ConfigPath $backup
  }
}

function Color($r,$g,$b) { return [Drawing.Color]::FromArgb($r,$g,$b) }
function ProtectToken($value) {
  $bytes = [Text.Encoding]::UTF8.GetBytes($value)
  $protected = [Security.Cryptography.ProtectedData]::Protect($bytes,$null,[Security.Cryptography.DataProtectionScope]::CurrentUser)
  return 'dpapi:' + [Convert]::ToBase64String($protected)
}
function UnprotectToken($value) {
  if(-not $value.StartsWith('dpapi:')) { return $value }
  $protected = [Convert]::FromBase64String($value.Substring(6))
  return [Text.Encoding]::UTF8.GetString([Security.Cryptography.ProtectedData]::Unprotect($protected,$null,[Security.Cryptography.DataProtectionScope]::CurrentUser))
}
function PreparePrivateFolder {
  New-Item -ItemType Directory -Force -Path $root | Out-Null
  $acl = New-Object Security.AccessControl.DirectorySecurity
  $acl.SetAccessRuleProtection($true,$false)
  $who = [Security.Principal.WindowsIdentity]::GetCurrent().Name
  $rule = New-Object Security.AccessControl.FileSystemAccessRule($who,'FullControl','ContainerInherit,ObjectInherit','None','Allow')
  $acl.AddAccessRule($rule)
  Set-Acl -Path $root -AclObject $acl
}
function SaveConfig {
  if($script:agentToken.Length -lt 32) { throw 'Conecte este PC ao celular primeiro.' }
  PreparePrivateFolder
  $config = @{
    uiVersion = 2
    server = $Server
    token = ProtectToken $script:agentToken
    allowShutdown = $shutdown.Checked
    allowScreenshot = $screen.Checked
    apps = @($script:appList.ToArray())
  }
  [IO.File]::WriteAllText($ConfigPath,($config | ConvertTo-Json -Depth 5),(New-Object Text.UTF8Encoding($false)))
  $run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
  New-ItemProperty -Path $run -Name 'Nexo MTR' -Value ('wscript.exe "' + $launcher + '"') -PropertyType String -Force | Out-Null
}
function StartAgent {
  Get-Process -Name 'nexo-mtr' -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe } | Stop-Process
  Start-Process -FilePath 'wscript.exe' -ArgumentList ('"' + $launcher + '"')
}
function RefreshApps {
  $appGrid.Items.Clear()
  foreach($item in $script:appList) { [void]$appGrid.Items.Add($item.name + '  |  ' + $item.path) }
}
function LoadConfig($config) {
  $script:agentToken = UnprotectToken $config.token
  $shutdown.Checked = [bool]$config.allowShutdown
  $screen.Checked = [bool]$config.allowScreenshot
  $script:appList.Clear()
  foreach($item in $config.apps) { [void]$script:appList.Add($item) }
  RefreshApps
}

$form = New-Object Windows.Forms.Form
$form.Text = 'Nexo MTR'
$form.Size = New-Object Drawing.Size(780,680)
$form.StartPosition = 'CenterScreen'
$form.BackColor = Color 9 9 11
$form.ForeColor = Color 245 245 245
$form.Font = New-Object Drawing.Font('Segoe UI',10)
$form.FormBorderStyle = 'FixedSingle'
$form.MaximizeBox = $false
$form.ShowInTaskbar = $true
if(Test-Path $iconPath) { $form.Icon = New-Object Drawing.Icon($iconPath) }

$header = New-Object Windows.Forms.Panel
$header.Location = New-Object Drawing.Point(0,0)
$header.Size = New-Object Drawing.Size(780,100)
$header.BackColor = Color 15 15 18
$form.Controls.Add($header)

if(Test-Path $logoPath) {
  $logo = New-Object Windows.Forms.PictureBox
  $logo.Location = New-Object Drawing.Point(26,18)
  $logo.Size = New-Object Drawing.Size(64,64)
  $logo.SizeMode = 'Zoom'
  $logo.Image = [Drawing.Image]::FromFile($logoPath)
  $header.Controls.Add($logo)
}

$title = New-Object Windows.Forms.Label
$title.Text = 'NEXO MTR'
$title.Location = New-Object Drawing.Point(108,22)
$title.Size = New-Object Drawing.Size(300,34)
$title.Font = New-Object Drawing.Font('Segoe UI Semibold',20)
$header.Controls.Add($title)

$subtitle = New-Object Windows.Forms.Label
$subtitle.Text = 'Seu PC. Na sua mao.'
$subtitle.Location = New-Object Drawing.Point(110,58)
$subtitle.Size = New-Object Drawing.Size(300,24)
$subtitle.ForeColor = Color 155 155 160
$header.Controls.Add($subtitle)

$globalStatus = New-Object Windows.Forms.Label
$globalStatus.Text = 'AGUARDANDO CONEXAO'
$globalStatus.Location = New-Object Drawing.Point(500,36)
$globalStatus.Size = New-Object Drawing.Size(230,28)
$globalStatus.TextAlign = 'MiddleRight'
$globalStatus.ForeColor = Color 170 170 175
$header.Controls.Add($globalStatus)

$tabs = New-Object Windows.Forms.TabControl
$tabs.Location = New-Object Drawing.Point(20,118)
$tabs.Size = New-Object Drawing.Size(730,500)
$tabs.Font = New-Object Drawing.Font('Segoe UI Semibold',10)
$form.Controls.Add($tabs)

function NewPage($name) {
  $page = New-Object Windows.Forms.TabPage
  $page.Text = $name
  $page.BackColor = Color 15 15 18
  $page.ForeColor = Color 245 245 245
  $page.Padding = New-Object Windows.Forms.Padding(20)
  $tabs.TabPages.Add($page)
  return $page
}
function AddLabel($parent,$text,$x,$y,$width=650,$height=32,$size=10,$color=$null) {
  $label = New-Object Windows.Forms.Label
  $label.Text = $text
  $label.Location = New-Object Drawing.Point($x,$y)
  $label.Size = New-Object Drawing.Size($width,$height)
  $label.Font = New-Object Drawing.Font('Segoe UI',$size)
  if($color) { $label.ForeColor = $color }
  $parent.Controls.Add($label)
  return $label
}
function AddButton($parent,$text,$x,$y,$width,$action) {
  $button = New-Object Windows.Forms.Button
  $button.Text = $text
  $button.Location = New-Object Drawing.Point($x,$y)
  $button.Size = New-Object Drawing.Size($width,42)
  $button.FlatStyle = 'Flat'
  $button.BackColor = Color 238 238 238
  $button.ForeColor = Color 15 15 15
  $button.Add_Click($action)
  $parent.Controls.Add($button)
  return $button
}

$connectPage = NewPage 'CONECTAR CELULAR'
$appsPage = NewPage 'APLICATIVOS'
$systemPage = NewPage 'SISTEMA'

AddLabel $connectPage 'Conecte este computador ao seu celular' 24 24 650 36 18 | Out-Null
AddLabel $connectPage 'No celular, entre na sua conta e abra Ajustes > Conectar meu PC.' 24 70 650 28 10 (Color 170 170 175) | Out-Null
AddLabel $connectPage 'CODIGO DE 10 CARACTERES' 24 124 650 24 9 (Color 180 180 185) | Out-Null

$code = New-Object Windows.Forms.TextBox
$code.Location = New-Object Drawing.Point(24,152)
$code.Size = New-Object Drawing.Size(650,50)
$code.Font = New-Object Drawing.Font('Consolas',20,[Drawing.FontStyle]::Bold)
$code.CharacterCasing = 'Upper'
$code.MaxLength = 14
$code.TextAlign = 'Center'
$connectPage.Controls.Add($code)

$shutdown = New-Object Windows.Forms.CheckBox
$shutdown.Text = 'Permitir desligamento remoto com 45 segundos para cancelar'
$shutdown.Location = New-Object Drawing.Point(24,230)
$shutdown.Size = New-Object Drawing.Size(650,28)
$shutdown.Checked = $true
$connectPage.Controls.Add($shutdown)

$screen = New-Object Windows.Forms.CheckBox
$screen.Text = 'Permitir captura pontual da tela'
$screen.Location = New-Object Drawing.Point(24,265)
$screen.Size = New-Object Drawing.Size(650,28)
$connectPage.Controls.Add($screen)

$connectStatus = AddLabel $connectPage 'Digite o codigo mostrado no celular.' 24 365 650 60 10 (Color 190 190 195)
$connectButton = AddButton $connectPage 'CONECTAR ESTE PC' 24 315 315 {
  try {
    $normalized = ($code.Text.ToUpper() -replace '[^A-Z0-9]','')
    if($normalized.Length -ne 10) { throw 'Digite o codigo de 10 caracteres mostrado no celular.' }
    $connectButton.Enabled = $false
    $connectStatus.Text = 'Conectando com seguranca...'
    [Windows.Forms.Application]::DoEvents()
    $body = @{ code = $normalized } | ConvertTo-Json
    $result = Invoke-RestMethod -Uri ($Server + '/api/claim') -Method Post -Headers @{ 'X-MTR-Installer' = '1' } -ContentType 'application/json' -Body $body -TimeoutSec 30
    LoadConfig $result.config
    SaveConfig
    StartAgent
    $code.Clear()
    $globalStatus.Text = 'CONECTADO'
    $globalStatus.ForeColor = Color 120 220 160
    $connectStatus.Text = 'Tudo pronto. O Nexo MTR vai iniciar sozinho com o Windows.'
  } catch {
    $message = $_.Exception.Message
    if($_.ErrorDetails.Message) {
      try { $message = ($_.ErrorDetails.Message | ConvertFrom-Json).error } catch {}
    }
    $connectStatus.Text = 'Nao foi possivel conectar: ' + $message
  } finally {
    $connectButton.Enabled = $true
  }
}
AddButton $connectPage 'SALVAR PERMISSOES' 359 315 315 {
  try {
    SaveConfig
    StartAgent
    $connectStatus.Text = 'Permissoes salvas.'
  } catch { $connectStatus.Text = $_.Exception.Message }
} | Out-Null

AddLabel $appsPage 'Aplicativos autorizados' 24 24 650 36 18 | Out-Null
AddLabel $appsPage 'Adicione somente arquivos .exe que voce conhece. Eles aparecerao no celular.' 24 68 650 28 10 (Color 170 170 175) | Out-Null
$appGrid = New-Object Windows.Forms.ListBox
$appGrid.Location = New-Object Drawing.Point(24,110)
$appGrid.Size = New-Object Drawing.Size(650,230)
$appGrid.BackColor = Color 24 24 28
$appGrid.ForeColor = Color 245 245 245
$appGrid.BorderStyle = 'FixedSingle'
$appsPage.Controls.Add($appGrid)

AddButton $appsPage 'ADICIONAR APLICATIVO' 24 360 205 {
  if($script:appList.Count -ge 24) { return }
  $picker = New-Object Windows.Forms.OpenFileDialog
  $picker.Filter = 'Aplicativos Windows (*.exe)|*.exe'
  if($picker.ShowDialog() -eq 'OK') {
    $item = [pscustomobject]@{
      id = [guid]::NewGuid().ToString('N')
      name = [IO.Path]::GetFileNameWithoutExtension($picker.FileName)
      path = $picker.FileName
    }
    [void]$script:appList.Add($item)
    RefreshApps
  }
} | Out-Null
AddButton $appsPage 'REMOVER' 245 360 150 {
  if($appGrid.SelectedIndex -ge 0) {
    $script:appList.RemoveAt($appGrid.SelectedIndex)
    RefreshApps
  }
} | Out-Null
AddButton $appsPage 'SALVAR LISTA' 411 360 263 {
  try {
    SaveConfig
    StartAgent
    [Windows.Forms.MessageBox]::Show('Lista salva. Os aplicativos aparecerao no celular.','Nexo MTR')
  } catch { [Windows.Forms.MessageBox]::Show($_.Exception.Message,'Nexo MTR') }
} | Out-Null

AddLabel $systemPage 'Sistema' 24 24 650 36 18 | Out-Null
AddLabel $systemPage 'O agente funciona em segundo plano e inicia com o Windows depois da conexao.' 24 68 650 44 10 (Color 170 170 175) | Out-Null
$report = New-Object Windows.Forms.TextBox
$report.Multiline = $true
$report.ReadOnly = $true
$report.ScrollBars = 'Vertical'
$report.Location = New-Object Drawing.Point(24,125)
$report.Size = New-Object Drawing.Size(650,220)
$report.BackColor = Color 24 24 28
$report.ForeColor = Color 220 220 225
$report.Text = 'NEXO MTR' + $nl + $nl + 'Conexao: aguardando' + $nl + 'Inicializacao automatica: configurada depois do pareamento' + $nl + 'Limite do agente: 48 MB' + $nl + 'Wake-on-LAN: opcional e depende de um relay na rede do PC'
$systemPage.Controls.Add($report)
AddButton $systemPage 'VERIFICAR WINDOWS E WAKE-ON-LAN' 24 365 650 {
  try {
    $output = $nl + $nl + 'ESTADO ATUAL' + $nl
    $output += (& powercfg /a | Out-String)
    $output += $nl + 'Adaptadores autorizados a despertar:' + $nl
    $output += (& powercfg /devicequery wake_armed | Out-String)
    $report.Text += $output
  } catch { $report.Text += $nl + 'Nao foi possivel verificar: ' + $_.Exception.Message }
} | Out-Null

if(Test-Path $ConfigPath) {
  try {
    LoadConfig (Get-Content -Raw $ConfigPath | ConvertFrom-Json)
    $globalStatus.Text = 'CONECTADO'
    $globalStatus.ForeColor = Color 120 220 160
    $connectStatus.Text = 'Este PC ja esta conectado. Gere outro codigo somente para reconectar.'
    $report.Text = $report.Text -replace 'Conexao: aguardando','Conexao: configurada'
  } catch {
    $globalStatus.Text = 'PRECISA RECONECTAR'
    $connectStatus.Text = 'A configuracao anterior nao e valida. Gere um novo codigo no celular.'
  }
}

$form.AcceptButton = $connectButton
$form.Add_Shown({
  $form.WindowState = 'Normal'
  $form.ShowInTaskbar = $true
  $form.BringToFront()
  $form.Activate()
  $tabs.SelectedTab = $connectPage
  $code.Focus()
})
$form.Add_FormClosed({
  if($logo -and $logo.Image) { $logo.Image.Dispose() }
  if($form.Icon) { $form.Icon.Dispose() }
})
if($VisibleSelfTest) {
  $form.Show()
  [Windows.Forms.Application]::DoEvents()
  Start-Sleep -Milliseconds 350
  [Windows.Forms.Application]::DoEvents()
  if(-not $form.Visible) { throw 'UI visibility test: form is hidden' }
  if($form.Handle -eq [IntPtr]::Zero) { throw 'UI visibility test: window handle missing' }
  if(-not $form.ShowInTaskbar) { throw 'UI visibility test: taskbar icon disabled' }
  Write-Output 'Nexo MTR visible window self-test passed'
  $form.Close()
  $form.Dispose()
  exit 0
}
if($SelfTest) {
  if($tabs.TabPages.Count -ne 3) { throw 'UI self-test: expected 3 tabs' }
  if(-not (Test-Path $logoPath)) { throw 'UI self-test: logo missing' }
  if(-not (Test-Path $launcher)) { throw 'UI self-test: launcher missing' }
  if($connectButton.Text -ne 'CONECTAR ESTE PC') { throw 'UI self-test: connect button missing' }
  Write-Output 'Nexo MTR Windows UI self-test passed'
  $form.Dispose()
  exit 0
}
[void]$form.ShowDialog()
