//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func utf16(value string) *uint16 {
	result, _ := syscall.UTF16PtrFromString(value)
	return result
}

func alert(message string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	user32.NewProc("MessageBoxW").Call(
		0,
		uintptr(unsafe.Pointer(utf16(message))),
		uintptr(unsafe.Pointer(utf16("Nexo MTR"))),
		0x10,
	)
}

func main() {
	executable, err := os.Executable()
	if err != nil {
		alert("Nao foi possivel localizar a instalacao do Nexo MTR.")
		return
	}

	powerShell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if os.Getenv("SystemRoot") == "" {
		powerShell = "powershell.exe"
	}
	arguments := []string{
		"-NoLogo",
		"-NoProfile",
		"-STA",
		"-ExecutionPolicy", "Bypass",
		"-File", filepath.Join(filepath.Dir(executable), "setup.ps1"),
	}

	selfTest := false
	for _, argument := range os.Args[1:] {
		switch strings.ToLower(argument) {
		case "fresh", "--fresh":
			arguments = append(arguments, "-FreshInstall")
		case "--self-test":
			arguments = append(arguments, "-SelfTest")
			selfTest = true
		}
	}

	command := exec.Command(powerShell, arguments...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := command.Run(); err != nil {
		if selfTest {
			os.Exit(1)
		}
		alert("A tela do Nexo MTR nao conseguiu abrir. Reinstale o aplicativo e tente novamente.")
	}
}
