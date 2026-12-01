#define MyAppName "Nexo MTR"
#define MyAppVersion "1.0.3"
#define MyAppPublisher "Nexo"
#define MyAppExeName "nexo-mtr.exe"

[Setup]
AppId={{8BE487E7-3C9E-49C7-A6E0-5D6A68F4FE88}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={localappdata}\Programs\Nexo MTR
DefaultGroupName=Nexo MTR
DisableProgramGroupPage=yes
OutputDir=..\dist
OutputBaseFilename=Nexo-MTR-Setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
UninstallDisplayIcon={app}\{#MyAppExeName}
SetupLogging=yes
CloseApplications=yes
RestartApplications=no

[Files]
Source: "..\bin\nexo-mtr.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\nexo-update.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\setup.ps1"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\nexo-flower.jpg"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\Configurar.cmd"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\Iniciar.cmd"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Nexo MTR"; Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -STA -WindowStyle Hidden -File ""{app}\setup.ps1"""; WorkingDir: "{app}"; IconFilename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\Nexo MTR"; Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -STA -WindowStyle Hidden -File ""{app}\setup.ps1"""; WorkingDir: "{app}"; IconFilename: "{app}\{#MyAppExeName}"

[Run]
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -STA -WindowStyle Hidden -File ""{app}\setup.ps1"" -FreshInstall"; WorkingDir: "{app}"; Description: "Abrir a tela para conectar o celular"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{cmd}"; Parameters: "/C taskkill /IM nexo-mtr.exe /F"; Flags: runhidden; RunOnceId: "StopNexoMTR"
