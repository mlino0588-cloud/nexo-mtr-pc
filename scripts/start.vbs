Option Explicit
Dim shell, fso, base, agent, tray
Set shell = CreateObject("WScript.Shell")
Set fso = CreateObject("Scripting.FileSystemObject")
base = fso.GetParentFolderName(WScript.ScriptFullName)
agent = """" & base & "\nexo-mtr.exe"""
tray = "powershell.exe -NoProfile -STA -ExecutionPolicy Bypass -File """ & base & "\tray.ps1"""
shell.Run agent, 0, False
shell.Run tray, 0, False
