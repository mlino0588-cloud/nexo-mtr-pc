param([string]$ConfigPath = "$env:APPDATA\NexoMTR\config.json")
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Security
$ErrorActionPreference = 'Stop'
$root = Split-Path $ConfigPath
$exe = Join-Path $PSScriptRoot 'nexo-mtr.exe'
$form = New-Object Windows.Forms.Form
$form.Text = 'Nexo MTR - Configurar'
$form.Size = New-Object Drawing.Size(660,650)
$form.StartPosition = 'CenterScreen'
$form.BackColor = [Drawing.Color]::FromArgb(16,16,16)
$form.ForeColor = [Drawing.Color]::White
$form.Font = New-Object Drawing.Font('Segoe UI',10)
$tabs = New-Object Windows.Forms.TabControl
$tabs.Dock = 'Fill'; $form.Controls.Add($tabs)
function Page($name){$p=New-Object Windows.Forms.TabPage;$p.Text=$name;$p.BackColor=$form.BackColor;$p.ForeColor=$form.ForeColor;$tabs.TabPages.Add($p);return $p}
$connection=Page 'Conexao';$apps=Page 'Aplicativos';$diag=Page 'Diagnostico / WoL'
function LabelAt($parent,$text,$x,$y,$width=560){$l=New-Object Windows.Forms.Label;$l.Text=$text;$l.Location=New-Object Drawing.Point($x,$y);$l.Size=New-Object Drawing.Size($width,42);$parent.Controls.Add($l)}
function InputAt($parent,$x,$y,$width=560){$t=New-Object Windows.Forms.TextBox;$t.Location=New-Object Drawing.Point($x,$y);$t.Width=$width;$parent.Controls.Add($t);return $t}
function ButtonAt($parent,$text,$x,$y,$action){$b=New-Object Windows.Forms.Button;$b.Text=$text;$b.Location=New-Object Drawing.Point($x,$y);$b.Size=New-Object Drawing.Size(180,36);$b.ForeColor=[Drawing.Color]::Black;$b.Add_Click($action);$parent.Controls.Add($b)}
LabelAt $connection 'NEXO MTR  /  Seu PC. Na sua mao.' 22 22
LabelAt $connection 'Importe o arquivo privado baixado em Ajustes > Conectar meu PC.' 22 65
LabelAt $connection 'Servidor HTTPS (ou http://localhost:8787 para teste local)' 22 155
$url=InputAt $connection 22 193
LabelAt $connection 'Chave exclusiva do agente (nao publique)' 22 237
$token=InputAt $connection 22 273;$token.UseSystemPasswordChar=$true
$shutdown=New-Object Windows.Forms.CheckBox;$shutdown.Text='Permitir desligamento remoto com 45 s para cancelar';$shutdown.Location=New-Object Drawing.Point(22,322);$shutdown.Width=560;$connection.Controls.Add($shutdown)
$startup=New-Object Windows.Forms.CheckBox;$startup.Text='Iniciar ao entrar no Windows (usuario atual)';$startup.Location=New-Object Drawing.Point(22,355);$startup.Width=560;$connection.Controls.Add($startup)
$screen=New-Object Windows.Forms.CheckBox;$screen.Text='Permitir print pontual da tela (opcional)';$screen.Location=New-Object Drawing.Point(22,380);$screen.Width=560;$connection.Controls.Add($screen)
$status=New-Object Windows.Forms.Label;$status.Location=New-Object Drawing.Point(22,495);$status.Size=New-Object Drawing.Size(560,65);$connection.Controls.Add($status)
$script:appList=New-Object System.Collections.ArrayList
$grid=New-Object Windows.Forms.ListBox;$grid.Location=New-Object Drawing.Point(22,80);$grid.Size=New-Object Drawing.Size(560,330);$apps.Controls.Add($grid)
LabelAt $apps 'Autorize apenas aplicativos que voce conhece. Sem comandos de shell.' 22 22
function RefreshApps{$grid.Items.Clear();foreach($a in $script:appList){[void]$grid.Items.Add($a.name+' | '+$a.path)}}
function LoadConfig($c){$url.Text=$c.server;$t=$c.token;if($t.StartsWith('dpapi:')){$t=[Text.Encoding]::UTF8.GetString([Security.Cryptography.ProtectedData]::Unprotect([Convert]::FromBase64String($t.Substring(6)),$null,[Security.Cryptography.DataProtectionScope]::CurrentUser))};$token.Text=$t;$shutdown.Checked=[bool]$c.allowShutdown;$screen.Checked=[bool]$c.allowScreenshot;$script:appList.Clear();foreach($a in $c.apps){[void]$script:appList.Add($a)};RefreshApps}
ButtonAt $connection 'Importar conexao' 22 107 {try{$picker=New-Object Windows.Forms.OpenFileDialog;$picker.Filter='Configuracao JSON|*.json';if($picker.ShowDialog() -eq 'OK'){$c=Get-Content -Raw $picker.FileName|ConvertFrom-Json;if($c.config){$c=$c.config};LoadConfig $c;$status.Text='Importado. Clique em Salvar e reinicie o agente.'}}catch{[Windows.Forms.MessageBox]::Show($_.Exception.Message,'Nexo MTR')}}
ButtonAt $apps 'Adicionar app' 22 430 {if($script:appList.Count -ge 24){return};$f=New-Object Windows.Forms.OpenFileDialog;$f.Filter='Aplicativos Windows|*.exe';if($f.ShowDialog() -eq 'OK'){$a=[pscustomobject]@{id=[guid]::NewGuid().ToString('N');name=[IO.Path]::GetFileNameWithoutExtension($f.FileName);path=$f.FileName};[void]$script:appList.Add($a);RefreshApps}}
ButtonAt $apps 'Remover selecionado' 215 430 {if($grid.SelectedIndex -ge 0){$script:appList.RemoveAt($grid.SelectedIndex);RefreshApps}}
LabelAt $apps 'Fechar envia WM_CLOSE somente ao processo iniciado pelo Nexo. Apps que abrem outro processo podem exigir fechamento manual.' 22 485
function SaveConfig{
 $u=[uri]$url.Text
 if($u.Scheme -ne 'https' -and -not($u.Scheme -eq 'http' -and $u.Host -in @('localhost','127.0.0.1'))){throw 'Use HTTPS fora de localhost.'}
 if($token.Text.Length -lt 32){throw 'Importe uma chave valida.'}
 New-Item -ItemType Directory -Force -Path $root|Out-Null
 $acl=New-Object Security.AccessControl.DirectorySecurity
 $acl.SetAccessRuleProtection($true,$false)
 $who=[Security.Principal.WindowsIdentity]::GetCurrent().Name
 $rule=New-Object Security.AccessControl.FileSystemAccessRule($who,'FullControl','ContainerInherit,ObjectInherit','None','Allow')
 $acl.AddAccessRule($rule);Set-Acl -Path $root -AclObject $acl
 $config=@{server=$url.Text.TrimEnd('/');token=('dpapi:'+ [Convert]::ToBase64String([Security.Cryptography.ProtectedData]::Protect([Text.Encoding]::UTF8.GetBytes($token.Text),$null,[Security.Cryptography.DataProtectionScope]::CurrentUser)));allowShutdown=$shutdown.Checked;allowScreenshot=$screen.Checked;apps=@($script:appList.ToArray())}
 [IO.File]::WriteAllText($ConfigPath,($config|ConvertTo-Json -Depth 5),(New-Object Text.UTF8Encoding($false)))
 $run='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
 if($startup.Checked){New-ItemProperty -Path $run -Name 'Nexo MTR' -Value ('"'+$exe+'" --config "'+$ConfigPath+'"') -PropertyType String -Force|Out-Null}else{Remove-ItemProperty -Path $run -Name 'Nexo MTR' -ErrorAction SilentlyContinue}
 $status.Text='Salvo. Pare e inicie o agente para aplicar. Fechar esta tela nao para o agente.'
}
ButtonAt $connection 'Salvar' 22 410 {try{SaveConfig}catch{[Windows.Forms.MessageBox]::Show($_.Exception.Message,'Nexo MTR')}}
ButtonAt $connection 'Iniciar agente' 215 410 {try{SaveConfig;Start-Process -FilePath $exe -ArgumentList ('--config "'+$ConfigPath+'"');$status.Text='Agente iniciado. Confira o contato no painel.'}catch{[Windows.Forms.MessageBox]::Show($_.Exception.Message,'Nexo MTR')}}
ButtonAt $connection 'Parar agente' 408 410 {Get-Process -Name 'nexo-mtr' -ErrorAction SilentlyContinue|Where-Object {$_.Path -eq $exe}|Stop-Process;$status.Text='Agente parado. O ultimo contato ficara visivel no painel.'}
$report=New-Object Windows.Forms.TextBox;$report.Multiline=$true;$report.ReadOnly=$true;$report.ScrollBars='Vertical';$report.Location=New-Object Drawing.Point(22,70);$report.Size=New-Object Drawing.Size(560,430);$diag.Controls.Add($report)
$checklist=@'
CHECKLIST OPCIONAL - o restante funciona sem WoL

BIOS: estado desconhecido; confirme manualmente no manual da placa.
Pesquisar: "[modelo da placa] Wake on LAN BIOS", "Power On By PCI-E", "ErP S5".
Ative Wake-on-LAN / PME / PCI-E Wake quando suportado.
ErP pode cortar energia da placa de rede: consulte o fabricante antes de alterar.

Windows: Gerenciador de Dispositivos > Rede > Ethernet > Propriedades.
Procure Wake on Magic Packet e permissoes para despertar.
Pesquisar: "[adaptador] Wake on Magic Packet Windows 11".
Teste suspensao primeiro. Desligamento S5 depende de BIOS e placa.
Inicializacao Rapida pode impedir o WoL em alguns PCs.

Internet: precisa de relay sempre ligado na MESMA rede local.
Nunca abra UDP 9 na internet. Nao ha agente ativo no PC desligado.

Apps/prints: requer sessao do usuario. O agente inicia no login, nao antes.
Uso de RAM desta janela e do PowerShell nao representa o agente em repouso.
'@
$report.Text=$checklist
ButtonAt $diag 'Verificar agora' 22 22 {try{$out="`r`n`r`nESTADO ATUAL (somente leitura)`r`n";$out+=(& powercfg /a|Out-String);$out+="`r`nAdaptadores autorizados a despertar:`r`n";$out+=(& powercfg /devicequery wake_armed|Out-String);$out+="`r`nConfiguracao dos adaptadores:`r`n";$out+=(Get-NetAdapterPowerManagement -ErrorAction SilentlyContinue|Format-List Name,WakeOnMagicPacket,WakeOnPattern|Out-String);$report.Text=$checklist+$out}catch{$report.Text=$checklist+"`r`nNao foi possivel ler: "+$_.Exception.Message}}
if(Test-Path $ConfigPath){try{LoadConfig (Get-Content -Raw $ConfigPath|ConvertFrom-Json)}catch{$status.Text='Configuracao invalida. Importe novamente.'}}
$startup.Checked=$null -ne (Get-ItemProperty -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' -Name 'Nexo MTR' -ErrorAction SilentlyContinue)
[void]$form.ShowDialog()
