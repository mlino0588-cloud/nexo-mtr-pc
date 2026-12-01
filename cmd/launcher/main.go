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

var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var user32 = syscall.NewLazyDLL("user32.dll")

func utf16(value string) *uint16 {
	result, _ := syscall.UTF16PtrFromString(value)
	return result
}

func alert(message string) {
	user32.NewProc("MessageBoxW").Call(
		0,
		uintptr(unsafe.Pointer(utf16(message))),
		uintptr(unsafe.Pointer(utf16("Nexo MTR"))),
		0x10,
	)
}

func focusExistingWindow() {
	window, _, _ := user32.NewProc("FindWindowW").Call(
		0,
		uintptr(unsafe.Pointer(utf16("Nexo MTR"))),
	)
	if window != 0 {
		user32.NewProc("ShowWindow").Call(window, 9)
		user32.NewProc("SetForegroundWindow").Call(window)
	}
}

func main() {
	mutex, _, mutexErr := kernel32.NewProc("CreateMutexW").Call(
		0,
		0,
		uintptr(unsafe.Pointer(utf16("Local\\NexoMTR_GraphicalApp"))),
	)
	if mutex == 0 {
		alert("Nao foi possivel iniciar o Nexo MTR.")
		return
	}
	if mutexErr == syscall.Errno(183) {
		focusExistingWindow()
		kernel32.NewProc("CloseHandle").Call(mutex)
		return
	}
	defer kernel32.NewProc("CloseHandle").Call(mutex)

	executable, err := os.Executable()
	if err != nil {
		alert("Nao foi possivel localizar a instalacao do Nexo MTR.")
		return
	}
	directory := filepath.Dir(executable)
	powerShell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if os.Getenv("SystemRoot") == "" {
		powerShell = "powershell.exe"
	}
	arguments := []string{
		"-NoLogo",
		"-NoProfile",
		"-STA",
		"-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass",
		"-File", filepath.Join(directory, "setup.ps1"),
	}

	selfTest := false
	visibleSelfTest := false
	for _, argument := range os.Args[1:] {
		switch strings.ToLower(argument) {
		case "fresh", "--fresh":
			arguments = append(arguments, "-FreshInstall")
		case "--self-test":
			arguments = append(arguments, "-SelfTest")
			selfTest = true
		case "--visible-self-test":
			arguments = append(arguments, "-VisibleSelfTest")
			visibleSelfTest = true
		}
	}

	if !selfTest && !visibleSelfTest {
		tray := exec.Command(
			powerShell,
			"-NoLogo",
			"-NoProfile",
			"-STA",
			"-ExecutionPolicy", "Bypass",
			"-File", filepath.Join(directory, "tray.ps1"),
		)
		tray.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = tray.Start()
	}

	command := exec.Command(powerShell, arguments...)
	if err := command.Run(); err != nil {
		if selfTest || visibleSelfTest {
			os.Exit(1)
		}
		alert("A tela do Nexo MTR nao conseguiu abrir. Reinstale o aplicativo e tente novamente.")
	}
}
