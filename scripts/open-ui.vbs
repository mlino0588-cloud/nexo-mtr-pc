Option Explicit
Dim shell, fso, base, fresh, command
Set shell = CreateObject("WScript.Shell")
Set fso = CreateObject("Scripting.FileSystemObject")
base = fso.GetParentFolderName(WScript.ScriptFullName)
fresh = ""
If WScript.Arguments.Count > 0 Then fresh = " -FreshInstall"
command = "powershell.exe -NoProfile -STA -ExecutionPolicy Bypass -File """ & base & "\setup.ps1""" & fresh
shell.Run command, 0, False
