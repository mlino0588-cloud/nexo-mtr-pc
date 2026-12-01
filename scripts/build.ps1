$ErrorActionPreference='Stop'
New-Item bin -ItemType Directory -Force|Out-Null
$env:GOOS='windows';$env:GOARCH='amd64';$env:CGO_ENABLED='0'
go build -trimpath -ldflags '-s -w -H=windowsgui' -o bin/nexo-mtr.exe ./cmd/agent
if($LASTEXITCODE -ne 0){throw 'Build failed'}
go build -trimpath -ldflags '-s -w -H=windowsgui' -o bin/Nexo-MTR-App.exe ./cmd/launcher
if($LASTEXITCODE -ne 0){throw 'Launcher build failed'}
go build -trimpath -ldflags '-s -w' -o bin/nexo-update.exe ./cmd/update
if($LASTEXITCODE -ne 0){throw 'Updater build failed'}
Copy-Item scripts/setup.ps1,scripts/tray.ps1,scripts/stop.ps1,scripts/start.vbs,assets/nexo-flower.jpg bin/
Add-Type -AssemblyName System.Drawing
$source = [Drawing.Image]::FromFile((Resolve-Path 'assets/nexo-flower.jpg'))
$canvas = New-Object Drawing.Bitmap 64,64
$graphics = [Drawing.Graphics]::FromImage($canvas)
$graphics.DrawImage($source,0,0,64,64)
$handle = $canvas.GetHicon()
$icon = [Drawing.Icon]::FromHandle($handle)
$stream = [IO.File]::Open('bin/nexo-flower.ico',[IO.FileMode]::Create)
try { $icon.Save($stream) } finally {
  $stream.Dispose()
  $graphics.Dispose()
  $canvas.Dispose()
  $source.Dispose()
}
Write-Host 'Versao portatil em bin/. Configuracao privada fica em %APPDATA%\NexoMTR.'
