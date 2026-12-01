param([string]$ConfigPath = "$env:APPDATA\NexoMTR\config.json")

Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Security
$ErrorActionPreference = 'Stop'

$Server = 'https://nexo-mtr-mobile.vercel.app'
$root = Split-Path $ConfigPath
$exe = Join-Path $PSScriptRoot 'nexo-mtr.exe'
$script:appList = New-Object System.Collections.ArrayList
$script:agentToken = ''

$form = New-Object Windows.Forms.Form
$form.Text = 'Nexo MTR - Conectar e configurar'
$form.Size = New-Object Drawing.Size(660,700)
$form.StartPosition = 'CenterScreen'
$form.BackColor = [Drawing.Color]::FromArgb(16,16,16)
$form.ForeColor = [Drawing.Color]::White
$form.Font = New-Object Drawing.Font('Segoe UI',10)
$form.MaximizeBox = $false

$tabs = New-Object Windows.Forms.TabControl
$tabs.Dock = 'Fill'
$form.Controls.Add($tabs)

function Page($name) {
  $page = New-Object Windows.Forms.TabPage
  $page.Text = $name
  $page.BackColor = $form.BackColor
  $page.ForeColor = $form.ForeColor
  $tabs.TabPages.Add($page)
  return $page
}

function LabelAt($parent,$text,$x,$y,$width=560,$height=42) {
  $label = New-Object Windows.Forms.Label
  $label.Text = $text
  $label.Location = New-Object Drawing.Point($x,$y)
  $label.Size = New-Object Drawing.Size($width,$height)
  $parent.Controls.Add($label)
  return $label
}

function ButtonAt($parent,$text,$x,$y,$width,$action) {
  $button = New-Object Windows.Forms.Button
  $button.Text = $text
  $button.Location = New-Object Drawing.Point($x,$y)
  $button.Size = New-Object Drawing.Size($width,38)
  $button.ForeColor = [Drawing.Color]::Black
  $button.Add_Click($action)
  $parent.Controls.Add($button)
  return $button
}

$connection = Page 'CONECTAR CELULAR'
$apps = Page 'APLICATIVOS'
$diagnostics = Page 'DIAGNOSTICO / WoL'

LabelAt $connection 'NEXO MTR  /  CONECTAR ESTE PC' 22 22 | Out-Null
LabelAt $connection 'No celular, entre na sua conta e abra Ajustes > Conectar meu PC.' 22 65 | Out-Null
LabelAt $connection 'COLE OU DIGITE AQUI O CODIGO DE 10 CARACTERES:' 22 125 | Out-Null

$code = New-Object Windows.Forms.TextBox
$code.Location = New-Object Drawing.Point(22,165)
$code.Size = New-Object Drawing.Size(560,46)
$code.Font = New-Object Drawing.Font('Consolas',18,[Drawing.FontStyle]::Bold)
$code.CharacterCasing = 'Upper'
$code.MaxLength = 14
$code.TextAlign = 'Center'
$connection.Controls.Add($code)

$shutdown = New-Object Windows.Forms.CheckBox
$shutdown.Text = 'Permitir desligamento remoto com 45 s para cancelar'
$shutdown.Location = New-Object Drawing.Point(22,245)
$shutdown.Width = 560
$shutdown.Checked = $true
$connection.Controls.Add($shutdown)

$screen = New-Object Windows.Forms.CheckBox
$screen.Text = 'Permitir print pontual da tela (opcional)'
$screen.Location = New-Object Drawing.Point(22,280)
$screen.Width = 560
$connection.Controls.Add($screen)

$status = New-Object Windows.Forms.Label
$status.Location = New-Object Drawing.Point(22,405)
$status.Size = New-Object Drawing.Size(560,95)
$status.ForeColor = [Drawing.Color]::FromArgb(215,215,215)
$connection.Controls.Add($status)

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
  if($script:agentToken.Length -lt 32) { throw 'Conecte o PC usando o codigo do celular primeiro.' }
  PreparePrivateFolder
  $config = @{
    server = $Server
    token = ProtectToken $script:agentToken
    allowShutdown = $shutdown.Checked
    allowScreenshot = $screen.Checked
    apps = @($script:appList.ToArray())
  }
  [IO.File]::WriteAllText($ConfigPath,($config | ConvertTo-Json -Depth 5),(New-Object Text.UTF8Encoding($false)))
  $run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
  New-ItemProperty -Path $run -Name 'Nexo MTR' -Value ('"' + $exe + '" --config "' + $ConfigPath + '"') -PropertyType String -Force | Out-Null
}

function StartAgent {
  Get-Process -Name 'nexo-mtr' -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe } | Stop-Process
  Start-Process -FilePath $exe -ArgumentList ('--config "' + $ConfigPath + '"')
}

function RefreshApps {
  $grid.Items.Clear()
  foreach($app in $script:appList) { [void]$grid.Items.Add($app.name + ' | ' + $app.path) }
}

function LoadConfig($config) {
  $script:agentToken = UnprotectToken $config.token
  $shutdown.Checked = [bool]$config.allowShutdown
  $screen.Checked = [bool]$config.allowScreenshot
  $script:appList.Clear()
  foreach($app in $config.apps) { [void]$script:appList.Add($app) }
  RefreshApps
}

$connectButton = ButtonAt $connection 'CONECTAR ESTE PC' 22 330 270 {
  try {
    $normalized = ($code.Text.ToUpper() -replace '[^A-Z0-9]','')
    if($normalized.Length -ne 10) { throw 'Digite o codigo de 10 caracteres mostrado no celular.' }
    $connectButton.Enabled = $false
    $status.Text = 'Conectando com seguranca...'
    [Windows.Forms.Application]::DoEvents()
    $body = @{ code = $normalized } | ConvertTo-Json
    $result = Invoke-RestMethod -Uri ($Server + '/api/claim') -Method Post -Headers @{ 'X-MTR-Installer' = '1' } -ContentType 'application/json' -Body $body -TimeoutSec 30
    LoadConfig $result.config
    SaveConfig
    StartAgent
    $code.Clear()
    $status.Text = "Tudo pronto. O Nexo MTR esta conectado e vai iniciar sozinho com o Windows.`r`nVoce ja pode fechar esta janela e usar o celular."
  } catch {
    $message = $_.Exception.Message
    if($_.ErrorDetails.Message) {
      try { $message = ($_.ErrorDetails.Message | ConvertFrom-Json).error } catch {}
    }
    $status.Text = 'Nao foi possivel conectar: ' + $message
  } finally {
    $connectButton.Enabled = $true
  }
}

ButtonAt $connection 'Salvar permissoes' 312 330 270 {
  try {
    SaveConfig
    StartAgent
    $status.Text = 'Permissoes salvas. O agente foi reiniciado.'
  } catch {
    [Windows.Forms.MessageBox]::Show($_.Exception.Message,'Nexo MTR')
  }
} | Out-Null

LabelAt $apps 'Escolha os aplicativos .exe que poderao ser abertos pelo celular. Nao existe comando remoto de terminal.' 22 22 560 42 | Out-Null
$grid = New-Object Windows.Forms.ListBox
$grid.Location = New-Object Drawing.Point(22,80)
$grid.Size = New-Object Drawing.Size(560,330)
$apps.Controls.Add($grid)

ButtonAt $apps 'ADICIONAR APLICATIVO (.EXE)' 22 430 270 {
  if($script:appList.Count -ge 24) { return }
  $picker = New-Object Windows.Forms.OpenFileDialog
  $picker.Filter = 'Aplicativos Windows|*.exe'
  if($picker.ShowDialog() -eq 'OK') {
    $app = [pscustomobject]@{
      id = [guid]::NewGuid().ToString('N')
      name = [IO.Path]::GetFileNameWithoutExtension($picker.FileName)
      path = $picker.FileName
    }
    [void]$script:appList.Add($app)
    RefreshApps
  }
} | Out-Null

ButtonAt $apps 'REMOVER SELECIONADO' 312 430 270 {
  if($grid.SelectedIndex -ge 0) {
    $script:appList.RemoveAt($grid.SelectedIndex)
    RefreshApps
  }
} | Out-Null

ButtonAt $apps 'SALVAR LISTA DE APLICATIVOS' 22 480 560 {
  try {
    SaveConfig
    StartAgent
    [Windows.Forms.MessageBox]::Show('Aplicativos salvos.','Nexo MTR')
  } catch {
    [Windows.Forms.MessageBox]::Show($_.Exception.Message,'Nexo MTR')
  }
} | Out-Null

LabelAt $apps 'Fechar envia um pedido normal somente ao processo iniciado pelo Nexo. Trabalho nao salvo pode pedir confirmacao no PC.' 22 535 560 58 | Out-Null

$report = New-Object Windows.Forms.TextBox
$report.Multiline = $true
$report.ReadOnly = $true
$report.ScrollBars = 'Vertical'
$report.Location = New-Object Drawing.Point(22,70)
$report.Size = New-Object Drawing.Size(560,430)
$diagnostics.Controls.Add($report)

$checklist = @'
WAKE-ON-LAN E OPCIONAL

O restante do Nexo MTR funciona sem WoL. Para ligar o PC completamente desligado, voce precisa de um relay sempre ligado na mesma rede.

BIOS/UEFI: procure Wake on LAN, Power On By PCI-E ou PME. ErP pode cortar a energia da placa de rede.
Windows: Gerenciador de Dispositivos > Rede > Ethernet > Propriedades. Ative Wake on Magic Packet quando existir.
Nao abra UDP 7/9 diretamente na internet.

Uso de RAM desta janela e do PowerShell nao representa o agente em repouso. Feche a configuracao depois de concluir.
'@
$report.Text = $checklist

ButtonAt $diagnostics 'Verificar agora' 22 22 180 {
  try {
    $output = "`r`n`r`nESTADO ATUAL (somente leitura)`r`n"
    $output += (& powercfg /a | Out-String)
    $output += "`r`nAdaptadores autorizados a despertar:`r`n"
    $output += (& powercfg /devicequery wake_armed | Out-String)
    $output += "`r`nConfiguracao dos adaptadores:`r`n"
    $output += (Get-NetAdapterPowerManagement -ErrorAction SilentlyContinue | Format-List Name,WakeOnMagicPacket,WakeOnPattern | Out-String)
    $report.Text = $checklist + $output
  } catch {
    $report.Text = $checklist + "`r`nNao foi possivel ler: " + $_.Exception.Message
  }
} | Out-Null

if(Test-Path $ConfigPath) {
  try {
    LoadConfig (Get-Content -Raw $ConfigPath | ConvertFrom-Json)
    $status.Text = 'Este PC ja esta configurado. Gere outro codigo somente para reconectar.'
  } catch {
    $status.Text = 'A configuracao anterior esta invalida. Gere um novo codigo no celular.'
  }
}

$form.AcceptButton = $connectButton
$form.Add_Shown({
  $form.Activate()
  $tabs.SelectedTab = $connection
  $code.Focus()
})
[void]$form.ShowDialog()
