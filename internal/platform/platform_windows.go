//go:build windows

package platform

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/wire"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var user = syscall.NewLazyDLL("user32.dll")
var pdh = syscall.NewLazyDLL("pdh.dll")

func ptr(s string) *uint16 { v, _ := syscall.UTF16PtrFromString(s); return v }
func Hidden(c *exec.Cmd)   { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func Shutdown(cancel bool) error {
	args := []string{"/s", "/t", "0"}
	if cancel {
		args = []string{"/a"}
	}
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "shutdown.exe"), args...)
	Hidden(c)
	return c.Run()
}
func Setup(script, config string) error {
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-File", script, "-ConfigPath", config)
	Hidden(c)
	return c.Run()
}
func Alert(s string) {
	user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(ptr(s))), uintptr(unsafe.Pointer(ptr("Nexo MTR"))), 0x10)
}

type memStatus struct {
	Length, Load                                                                  uint32
	Total, Avail, TotalPage, AvailPage, TotalVirtual, AvailVirtual, AvailExtended uint64
}
type display struct {
	Size        uint32
	Name        [32]uint16
	Description [128]uint16
	Flags       uint32
	ID          [128]uint16
	Key         [128]uint16
}

func Hardware() string {
	v := registryText(`HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "ProcessorNameString")
	if v == "" {
		v = os.Getenv("PROCESSOR_IDENTIFIER")
	}
	board := registryText(`HARDWARE\DESCRIPTION\System\BIOS`, "BaseBoardProduct")
	if board != "" {
		v += " | Placa-mãe: " + board
	}
	for i := 0; i < 8; i++ {
		d := display{}
		d.Size = uint32(unsafe.Sizeof(d))
		ok, _, _ := user.NewProc("EnumDisplayDevicesW").Call(0, uintptr(i), uintptr(unsafe.Pointer(&d)), 0)
		if ok == 0 {
			break
		}
		if d.Flags&1 != 0 {
			v += " | " + syscall.UTF16ToString(d.Description[:])
		}
	}
	return v
}
func Basic() wire.Metrics {
	m := memStatus{}
	m.Length = uint32(unsafe.Sizeof(m))
	ok, _, _ := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m)))
	uptime, _, _ := kernel.NewProc("GetTickCount64").Call()
	v := wire.Metrics{At: time.Now().Unix(), Uptime: uint64(uptime) / 1000}
	if ok != 0 {
		v.Total = m.Total
		v.Used = m.Total - m.Avail
	}
	return v
}

type Counters struct {
	q, cpu, gpu, vram uintptr
	lastSensors        time.Time
	cpuTemp            *float64
	gpuTemp            *float64
	cpuPower           *float64
	gpuPower           *float64
	vramTotal          *float64
}

func NewCounters() *Counters {
	c := &Counters{}
	r, _, _ := pdh.NewProc("PdhOpenQueryW").Call(0, 0, uintptr(unsafe.Pointer(&c.q)))
	if r != 0 {
		return c
	}
	for _, v := range []struct {
		path   string
		handle *uintptr
	}{{`\Processor(_Total)\% Processor Time`, &c.cpu}, {`\GPU Engine(*)\Utilization Percentage`, &c.gpu}, {`\GPU Adapter Memory(*)\Dedicated Usage`, &c.vram}} {
		pdh.NewProc("PdhAddEnglishCounterW").Call(c.q, uintptr(unsafe.Pointer(ptr(v.path))), 0, uintptr(unsafe.Pointer(v.handle)))
	}
	pdh.NewProc("PdhCollectQueryData").Call(c.q)
	return c
}

type counterValue struct {
	Status, Pad uint32
	Value       float64
}
type counterItem struct {
	Name  uintptr
	Value counterValue
}

func values(h uintptr, groupEngines bool) []float64 {
	if h == 0 {
		return nil
	}
	var size, count uint32
	pdh.NewProc("PdhGetFormattedCounterArrayW").Call(h, 0x200|0x8000, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if size == 0 || size > 4*1024*1024 {
		return nil
	}
	buf := make([]byte, size)
	r, _, _ := pdh.NewProc("PdhGetFormattedCounterArrayW").Call(h, 0x200|0x8000, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 || uint64(count)*uint64(unsafe.Sizeof(counterItem{})) > uint64(len(buf)) {
		return nil
	}
	out := []float64{}
	groups := map[string]float64{}
	for i := uint32(0); i < count; i++ {
		item := (*counterItem)(unsafe.Pointer(&buf[uintptr(i)*unsafe.Sizeof(counterItem{})]))
		if item.Value.Status <= 1 {
			if groupEngines {
				name := ""
				if item.Name != 0 {
					u := (*[2048]uint16)(unsafe.Pointer(item.Name))
					for n := 0; n < 2048; n++ {
						if u[n] == 0 {
							name = syscall.UTF16ToString(u[:n])
							break
						}
					}
				}
				key := name
				if n := strings.Index(name, "_luid_"); n >= 0 {
					key = name[n:]
				}
				groups[key] += item.Value.Value
			} else {
				out = append(out, item.Value.Value)
			}
		}
	}
	if groupEngines {
		for _, v := range groups {
			out = append(out, v)
		}
	}
	return out
}
func bounded(value, low, high float64) *float64 {
	if value < low || value > high {
		return nil
	}
	v := value
	return &v
}
func commandOutput(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	Hidden(cmd)
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}
func parseFirst(value string) *float64 {
	line := strings.Split(strings.ReplaceAll(value, "\r", ""), "\n")[0]
	n, err := strconv.ParseFloat(strings.TrimSpace(line), 64)
	if err != nil {
		return nil
	}
	return &n
}
func readSensors() (cpuTemp, gpuTemp, cpuPower, gpuPower, vramTotal *float64) {
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cpuScript := "$v=Get-CimInstance -Namespace root/wmi -ClassName MSAcpi_ThermalZoneTemperature -ErrorAction SilentlyContinue | Select-Object -First 1 -ExpandProperty CurrentTemperature;if($v){($v/10)-273.15}"
	if value := parseFirst(commandOutput(powershell, "-NoProfile", "-NonInteractive", "-Command", cpuScript)); value != nil {
		cpuTemp = bounded(*value, 5, 125)
	}
	nvidia := commandOutput("nvidia-smi", "--query-gpu=temperature.gpu,power.draw,memory.total", "--format=csv,noheader,nounits")
	if nvidia != "" {
		firstLine := strings.Split(strings.ReplaceAll(nvidia, "\r", ""), "\n")[0]
		parts := strings.Split(firstLine, ",")
		if len(parts) >= 3 {
			if value, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64); err == nil {
				gpuTemp = bounded(value, 5, 125)
			}
			if value, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64); err == nil {
				gpuPower = bounded(value, 0, 2000)
			}
			if value, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64); err == nil && value > 0 {
				bytes := value * 1024 * 1024
				vramTotal = &bytes
			}
		}
	}
	return
}
func (c *Counters) Read(m *wire.Metrics) {
	if c.q != 0 {
		pdh.NewProc("PdhCollectQueryData").Call(c.q)
		var cv counterValue
		r, _, _ := pdh.NewProc("PdhGetFormattedCounterValue").Call(c.cpu, 0x200, 0, uintptr(unsafe.Pointer(&cv)))
		if r == 0 && cv.Status <= 1 {
			v := cv.Value
			m.CPU = &v
		}
		if a := values(c.gpu, true); len(a) > 0 {
			v := 0.0
			for _, x := range a {
				if x > v {
					v = x
				}
			}
			if v > 100 {
				v = 100
			}
			m.GPU = &v
		}
		if a := values(c.vram, false); len(a) > 0 {
			v := 0.0
			for _, x := range a {
				v += x
			}
			m.VRAM = &v
		}
	}
	if c.lastSensors.IsZero() || time.Since(c.lastSensors) >= time.Minute {
		c.cpuTemp, c.gpuTemp, c.cpuPower, c.gpuPower, c.vramTotal = readSensors()
		c.lastSensors = time.Now()
	}
	m.CPUTemp, m.GPUTemp = c.cpuTemp, c.gpuTemp
	m.CPUPower, m.GPUPower = c.cpuPower, c.gpuPower
	m.VRAMTotal = c.vramTotal
}
func (c *Counters) Close() {
	if c.q != 0 {
		pdh.NewProc("PdhCloseQuery").Call(c.q)
	}
}

// Close only windows owned by the process launched by this agent. Never force-kill.
func ClosePID(pid int) error {
	count := 0
	cb := syscall.NewCallback(func(hwnd, extra uintptr) uintptr {
		var owner uint32
		user.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&owner)))
		if owner == uint32(pid) {
			ok, _, _ := user.NewProc("PostMessageW").Call(hwnd, 0x10, 0, 0)
			if ok != 0 {
				count++
			}
		}
		return 1
	})
	user.NewProc("EnumWindows").Call(cb, 0)
	if count == 0 {
		return errors.New("nenhuma janela do processo; feche manualmente se o app delegou a outro processo")
	}
	return nil
}
func ValidExe(p string) bool { return filepath.IsAbs(p) && strings.EqualFold(filepath.Ext(p), ".exe") }

// Invisible top-level window receives normal session-end broadcasts; not a service.
func WatchSession(onEnd func(string)) {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		type wc struct {
			Style                              uint32
			Proc                               uintptr
			Cls, Wnd                           int32
			Instance, Icon, Cursor, Background uintptr
			Menu, Name                         *uint16
		}
		name := ptr("NexoMTRSession")
		inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
		proc := syscall.NewCallback(func(h uintptr, msg uint32, w, l uintptr) uintptr {
			if msg == 0x11 {
				return 1
			}
			if msg == 0x16 && w != 0 {
				kind := "shutdown_or_restart"
				if l&0x80000000 != 0 {
					kind = "logoff"
				}
				onEnd(kind)
				return 0
			}
			r, _, _ := user.NewProc("DefWindowProcW").Call(h, uintptr(msg), w, l)
			return r
		})
		cl := wc{Proc: proc, Instance: inst, Name: name}
		r, _, _ := user.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&cl)))
		if r == 0 {
			return
		}
		h, _, _ := user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0, 0, 0, 0, inst, 0)
		if h == 0 {
			return
		}
		type message struct {
			H       uintptr
			Message uint32
			W, L    uintptr
			Time    uint32
			X, Y    int32
			Private uint32
		}
		var m message
		for {
			r, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
			user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
}
func NetworkUp() bool {
	var flags uint32
	r, _, _ := syscall.NewLazyDLL("wininet.dll").NewProc("InternetGetConnectedState").Call(uintptr(unsafe.Pointer(&flags)), 0)
	return r != 0
}
func Info() string { return fmt.Sprintf("Windows %s", runtime.GOARCH) }

func Lock() (func(), error) {
	h, _, e := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(ptr(`Local\NexoMTR_Agent`))))
	if h == 0 {
		return nil, e
	}
	if e == syscall.Errno(183) {
		kernel.NewProc("CloseHandle").Call(h)
		return nil, errors.New("o agente Nexo MTR já está rodando")
	}
	return func() { kernel.NewProc("CloseHandle").Call(h) }, nil
}

type blob struct {
	Size uint32
	Data *byte
}

func Unprotect(s string) (string, error) {
	if !strings.HasPrefix(s, "dpapi:") {
		return s, nil
	}
	b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, "dpapi:"))
	if e != nil || len(b) == 0 {
		return "", errors.New("invalid protected token")
	}
	in := blob{Size: uint32(len(b)), Data: &b[0]}
	var out blob
	r, _, e := syscall.NewLazyDLL("crypt32.dll").NewProc("CryptUnprotectData").Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return "", e
	}
	defer kernel.NewProc("LocalFree").Call(uintptr(unsafe.Pointer(out.Data)))
	return string(unsafe.Slice(out.Data, int(out.Size))), nil
}
func registryText(path, name string) string {
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, ptr(path), 0, syscall.KEY_READ, &key) != nil {
		return ""
	}
	defer syscall.RegCloseKey(key)
	var kind, size uint32
	syscall.RegQueryValueEx(key, ptr(name), nil, &kind, nil, &size)
	if size == 0 || size > 8192 {
		return ""
	}
	b := make([]uint16, (size+1)/2)
	if syscall.RegQueryValueEx(key, ptr(name), nil, &kind, (*byte)(unsafe.Pointer(&b[0])), &size) != nil {
		return ""
	}
	return syscall.UTF16ToString(b)
}
