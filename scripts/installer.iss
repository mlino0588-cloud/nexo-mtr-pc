#define MyAppName "Nexo MTR"
#define MyAppVersion "1.1.0"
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
Source: "..\bin\nexo-flower.ico"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\tray.ps1"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\stop.ps1"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\open-ui.vbs"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\start.vbs"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Nexo MTR"; Filename: "{sys}\wscript.exe"; Parameters: """{app}\open-ui.vbs"""; WorkingDir: "{app}"; IconFilename: "{app}\nexo-flower.ico"
Name: "{autodesktop}\Nexo MTR"; Filename: "{sys}\wscript.exe"; Parameters: """{app}\open-ui.vbs"""; WorkingDir: "{app}"; IconFilename: "{app}\nexo-flower.ico"

[Run]
Filename: "{sys}\wscript.exe"; Parameters: """{app}\open-ui.vbs"" fresh"; WorkingDir: "{app}"; Description: "Abrir o Nexo MTR"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -File ""{app}\stop.ps1"""; Flags: runhidden; RunOnceId: "StopNexoMTR"
