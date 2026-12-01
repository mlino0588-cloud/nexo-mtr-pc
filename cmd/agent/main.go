package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/client"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/platform"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/wire"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

type app struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}
type config struct {
	Server          string `json:"server"`
	Token           string `json:"token"`
	AllowScreenshot bool   `json:"allowScreenshot"`
	AllowShutdown   bool   `json:"allowShutdown"`
	Apps            []app  `json:"apps"`
}
type journal struct {
	mu       sync.Mutex
	Events   []wire.Event     `json:"events"`
	Executed map[string]int64 `json:"executed,omitempty"`
	path     string
}

func (j *journal) save() error {
	b, e := json.Marshal(j)
	if e != nil {
		return e
	}
	if e = os.WriteFile(j.path+".tmp", b, 0600); e != nil {
		return e
	}
	return os.Rename(j.path+".tmp", j.path)
}
func uid() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func (j *journal) add(kind, detail string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Events = append(j.Events, wire.Event{ID: uid(), At: time.Now().Unix(), Kind: kind, Detail: detail})
	if len(j.Events) > 500 {
		j.Events = j.Events[len(j.Events)-500:]
	}
	j.save()
}
func (j *journal) snapshot() []wire.Event {
	j.mu.Lock()
	defer j.mu.Unlock()
	n := len(j.Events)
	if n > 64 {
		n = 64
	}
	return append([]wire.Event(nil), j.Events[:n]...)
}
func (j *journal) claim(id string, expires int64) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.Executed == nil {
		j.Executed = map[string]int64{}
	}
	for k, v := range j.Executed {
		if v < time.Now().Unix() {
			delete(j.Executed, k)
		}
	}
	if _, ok := j.Executed[id]; ok {
		return false
	}
	j.Executed[id] = expires
	if e := j.save(); e != nil {
		delete(j.Executed, id)
		return false
	}
	return true
}
func (j *journal) ack(events []wire.Event) {
	j.mu.Lock()
	defer j.mu.Unlock()
	ids := map[string]bool{}
	for _, e := range events {
		ids[e.ID] = true
	}
	out := j.Events[:0]
	for _, e := range j.Events {
		if !ids[e.ID] {
			out = append(out, e)
		}
	}
	j.Events = out
	j.save()
}

type apps struct {
	mu      sync.Mutex
	running map[string]*exec.Cmd
	list    []app
}

func (a *apps) status() []wire.App {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := []wire.App{}
	for _, x := range a.list {
		v = append(v, wire.App{ID: x.ID, Name: x.Name, Running: a.running[x.ID] != nil})
	}
	return v
}
func (a *apps) action(id, action string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	var target *app
	for i := range a.list {
		if a.list[i].ID == id {
			target = &a.list[i]
		}
	}
	if target == nil {
		return errors.New("app fora da lista permitida")
	}
	c := a.running[id]
	if action == "close" {
		if c == nil {
			return errors.New("app não iniciado por este agente")
		}
		return platform.ClosePID(c.Process.Pid)
	}
	if c != nil {
		return errors.New("app já iniciado")
	}
	c = exec.Command(target.Path)
	if e := c.Start(); e != nil {
		return e
	}
	a.running[id] = c
	go func() { c.Wait(); a.mu.Lock(); delete(a.running, id); a.mu.Unlock() }()
	return nil
}
func run() error {
	base, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	root := filepath.Join(base, "NexoMTR")
	cfgPath := flag.String("config", filepath.Join(root, "config.json"), "private config path")
	setup := flag.Bool("setup", false, "open configuration window")
	diag := flag.Bool("diagnostico", false, "open configuration and diagnostics")
	flag.Parse()
	if *setup || *diag {
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		return platform.Setup(filepath.Join(filepath.Dir(exe), "setup.ps1"), *cfgPath)
	}
	if runtime.GOOS != "windows" {
		return errors.New("agent requires Windows; server and relay support Linux")
	}
	b, e := os.ReadFile(*cfgPath)
	if e != nil {
		return errors.New("configure first: nexo-mtr.exe --setup")
	}
	var cfg config
	if e = json.Unmarshal(b, &cfg); e != nil {
		return e
	}
	if len(cfg.Apps) > 24 {
		return errors.New("máximo de 24 apps")
	}
	ids := map[string]bool{}
	for _, a := range cfg.Apps {
		if a.ID == "" || ids[a.ID] || !platform.ValidExe(a.Path) {
			return errors.New("invalid app ID or absolute .exe path")
		}
		ids[a.ID] = true
	}
	release, e := platform.Lock()
	if e != nil {
		return e
	}
	defer release()
	cfg.Token, e = platform.Unprotect(cfg.Token)
	if e != nil {
		return e
	}
	c, e := client.New(cfg.Server, cfg.Token)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(root, 0700); e != nil {
		return e
	}
	j := &journal{path: filepath.Join(root, "events.local.json")}
	if b, e = os.ReadFile(j.path); e == nil {
		if e = json.Unmarshal(b, j); e != nil {
			return e
		}
	}
	for _, ev := range platform.SystemEvents() {
		j.Events = append(j.Events, ev)
	}
	j.add("agent_started", platform.Info())
	m := platform.Basic()
	j.add("boot_estimate", fmt.Sprintf("%d; kernel uptime may include Fast Startup", time.Now().Unix()-int64(m.Uptime)))
	platform.WatchSession(func(kind string) {
		j.add(kind, "Windows session-end notification; delivered at next connection if unavailable")
	})
	a := &apps{list: cfg.Apps, running: map[string]*exec.Cmd{}}
	counter := platform.NewCounters()
	defer counter.Close()
	hw := platform.Hardware()
	connected := false
	network := platform.NetworkUp()
	j.add("network_observed", fmt.Sprint(network))
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	var result *wire.Result
	var shutdownTimer *time.Timer
	delay := 15 * time.Second
	for {
		m = platform.Basic()
		counter.Read(&m)
		m.Hardware = hw
		m.Apps = a.status()
		n := platform.NetworkUp()
		if n != network {
			network = n
			j.add("network_changed", fmt.Sprint(n))
		}
		events := j.snapshot()
		cmd, err := c.Poll("/agent", wire.Payload{Metrics: m, Events: events, Result: result})
		if err != nil {
			if connected {
				j.add("server_unreachable", "network/server/TLS failure; not proof of shutdown")
			}
			connected = false
			delay *= 2
			if delay > 120*time.Second {
				delay = 120 * time.Second
			}
		} else {
			j.ack(events)
			result = nil
			if !connected {
				j.add("server_connected", "")
			}
			connected = true
			delay = 15 * time.Second
			if cmd.ID != "" && cmd.Expires > time.Now().Unix() && cmd.Expires <= time.Now().Unix()+120 && j.claim(cmd.ID, cmd.Expires) {
				var e error
				detail := "Concluído"
				switch cmd.Action {
				case "shutdown":
					if !cfg.AllowShutdown {
						e = errors.New("desligamento desabilitado na configuração local")
					} else {
						if shutdownTimer != nil {
							shutdownTimer.Stop()
						}
						shutdownTimer = time.AfterFunc(45*time.Second, func() {
							j.add("shutdown_requested", "local timer reached; not proof of completion")
							if e := platform.Shutdown(false); e != nil {
								j.add("shutdown_failed", e.Error())
							}
						})
						detail = "Desligamento agendado em 45 s; cancele pelo painel"
						j.add("shutdown_scheduled", cmd.ID)
					}
				case "cancel_shutdown":
					if shutdownTimer != nil {
						shutdownTimer.Stop()
						shutdownTimer = nil
					}
					detail = "Agendamento do Nexo cancelado"
				case "screenshot":
					if !cfg.AllowScreenshot {
						e = errors.New("captura desabilitada na configuração local")
					} else {
						var b []byte
						b, e = platform.Screenshot()
						if e == nil {
							e = c.UploadScreen(b)
						}
						b = nil
						debug.FreeOSMemory()
						detail = "Captura enviada; disponível por 60 s"
					}
				case "refresh":
					detail = "Métricas atualizadas"
				case "open", "close":
					e = a.action(cmd.App, cmd.Action)
					if cmd.Action == "close" {
						detail = "Solicitação de fechar enviada; o app pode pedir para salvar"
					}
				default:
					e = errors.New("unsupported command")
				}
				if e != nil {
					detail = e.Error()
				}
				result = &wire.Result{ID: cmd.ID, OK: e == nil, Detail: detail}
			}
		}
		select {
		case <-stop:
			j.add("agent_stopped", "")
			return nil
		case <-time.After(delay):
		}
	}
}
func main() {
	debug.SetMemoryLimit(48 << 20)
	runtime.GOMAXPROCS(2)
	if e := run(); e != nil {
		platform.Alert(e.Error())
		os.Exit(1)
	}
}
