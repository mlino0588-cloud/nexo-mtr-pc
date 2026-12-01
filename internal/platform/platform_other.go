//go:build !windows

package platform

import (
	"errors"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/wire"
	"os/exec"
	"time"
)

func Hidden(*exec.Cmd)           {}
func Shutdown(bool) error        { return errors.New("Windows only") }
func Setup(string, string) error { return errors.New("Windows only") }
func Alert(s string)             {}
func Hardware() string           { return "Non-Windows test platform" }
func Basic() wire.Metrics        { return wire.Metrics{At: time.Now().Unix()} }

type Counters struct{}

func NewCounters() *Counters         { return &Counters{} }
func (*Counters) Read(*wire.Metrics) {}
func (*Counters) Close()             {}
func ClosePID(int) error             { return errors.New("Windows only") }
func ValidExe(string) bool           { return false }
func WatchSession(func(string))      {}
func NetworkUp() bool                { return true }
func Info() string                   { return "Test platform" }

func Lock() (func(), error)              { return func() {}, nil }
func Unprotect(s string) (string, error) { return s, nil }
func SystemEvents() []wire.Event         { return nil }
func Screenshot() ([]byte, error)        { return nil, errors.New("Windows only") }
