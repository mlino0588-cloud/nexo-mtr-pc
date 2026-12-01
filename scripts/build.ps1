$ErrorActionPreference='Stop'
New-Item bin -ItemType Directory -Force|Out-Null
$env:GOOS='windows';$env:GOARCH='amd64';$env:CGO_ENABLED='0'
go build -trimpath -ldflags '-s -w -H=windowsgui' -o bin/nexo-mtr.exe ./cmd/agent
if($LASTEXITCODE -ne 0){throw 'Build failed'}
go build -trimpath -ldflags '-s -w' -o bin/nexo-update.exe ./cmd/update
if($LASTEXITCODE -ne 0){throw 'Updater build failed'}
Copy-Item scripts/setup.ps1,scripts/Configurar.cmd,scripts/Iniciar.cmd,assets/nexo-flower.jpg bin/
Write-Host 'Versao portatil em bin/. Configuracao privada fica em %APPDATA%\NexoMTR.'
