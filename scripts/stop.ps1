$pidPath = Join-Path $env:APPDATA 'NexoMTR\tray.pid'
Get-Process -Name 'nexo-mtr' -ErrorAction SilentlyContinue | Stop-Process
if(Test-Path $pidPath) {
  $trayPid = [int](Get-Content -Raw $pidPath)
  Stop-Process -Id $trayPid -ErrorAction SilentlyContinue
  Remove-Item $pidPath -Force -ErrorAction SilentlyContinue
}
