// Package wire implements a bounded, versioned binary envelope.
package wire

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
)

const Max = 128 * 1024
const (
	Report  byte = 1
	Command byte = 2
)

type Event struct {
	ID     string `json:"id"`
	At     int64  `json:"at"`
	Kind   string `json:"kind"`
	Detail string `json:"detail,omitempty"`
}
type App struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Running bool   `json:"running"`
}
type Metrics struct {
	At       int64    `json:"at"`
	Uptime   uint64   `json:"uptime"`
	Total    uint64   `json:"total"`
	Used     uint64   `json:"used"`
	CPU      *float64 `json:"cpu"`
	GPU      *float64 `json:"gpu"`
	VRAM     *float64 `json:"vram"`
	CPUTemp   *float64 `json:"cpuTemp,omitempty"`
	GPUTemp   *float64 `json:"gpuTemp,omitempty"`
	CPUPower  *float64 `json:"cpuPower,omitempty"`
	GPUPower  *float64 `json:"gpuPower,omitempty"`
	VRAMTotal *float64 `json:"vramTotal,omitempty"`
	Hardware string   `json:"hardware"`
	Apps     []App    `json:"apps"`
}
type Result struct {
	ID     string `json:"id"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}
type Payload struct {
	Metrics Metrics `json:"metrics"`
	Events  []Event `json:"events,omitempty"`
	Result  *Result `json:"result,omitempty"`
}
type Cmd struct {
	ID      string `json:"id"`
	Action  string `json:"action"`
	App     string `json:"app,omitempty"`
	Expires int64  `json:"expires"`
}

// Report payload: 56 bytes of fixed-width metrics + length-delimited JSON metadata.
// All numbers are big endian. A NaN float means unsupported/unavailable.
type reportMeta struct {
	Hardware  string   `json:"hardware"`
	Apps      []App    `json:"apps"`
	CPUTemp   *float64 `json:"cpuTemp,omitempty"`
	GPUTemp   *float64 `json:"gpuTemp,omitempty"`
	CPUPower  *float64 `json:"cpuPower,omitempty"`
	GPUPower  *float64 `json:"gpuPower,omitempty"`
	VRAMTotal *float64 `json:"vramTotal,omitempty"`
	Events    []Event  `json:"events,omitempty"`
	Result    *Result  `json:"result,omitempty"`
}

func Encode(kind byte, v any) ([]byte, error) {
	var b []byte
	var e error
	if kind == Report {
		p, ok := v.(Payload)
		if !ok {
			return nil, errors.New("report requires Payload")
		}
		m := p.Metrics
		b = make([]byte, 56)
		for i, x := range []uint64{uint64(m.At), m.Uptime, m.Total, m.Used} {
			binary.BigEndian.PutUint64(b[i*8:], x)
		}
		for i, x := range []*float64{m.CPU, m.GPU, m.VRAM} {
			v := math.NaN()
			if x != nil {
				v = *x
			}
			binary.BigEndian.PutUint64(b[32+i*8:], math.Float64bits(v))
		}
		meta, err := json.Marshal(reportMeta{
			Hardware: m.Hardware, Apps: m.Apps,
			CPUTemp: m.CPUTemp, GPUTemp: m.GPUTemp,
			CPUPower: m.CPUPower, GPUPower: m.GPUPower,
			VRAMTotal: m.VRAMTotal,
			Events: p.Events, Result: p.Result,
		})
		e = err
		b = append(b, meta...)
	} else {
		b, e = json.Marshal(v)
	}
	if e != nil {
		return nil, e
	}
	if len(b) > Max {
		return nil, errors.New("frame too large")
	}
	h := []byte{'N', 'M', 'T', 1, kind, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(h[5:], uint32(len(b)))
	return append(h, b...), nil
}
func Decode(r io.Reader, kind byte, v any) error {
	var h [9]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return e
	}
	if !bytes.Equal(h[:4], []byte{'N', 'M', 'T', 1}) || h[4] != kind {
		return errors.New("invalid version/type")
	}
	n := binary.BigEndian.Uint32(h[5:])
	if n > Max {
		return errors.New("frame too large")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		return e
	}
	var tail [1]byte
	if n, e := r.Read(tail[:]); n != 0 || e != io.EOF {
		return errors.New("trailing bytes")
	}
	if kind != Report {
		return json.Unmarshal(b, v)
	}
	p, ok := v.(*Payload)
	if !ok || len(b) < 56 {
		return errors.New("invalid report")
	}
	var meta reportMeta
	if e := json.Unmarshal(b[56:], &meta); e != nil {
		return e
	}
	m := Metrics{
		At: int64(binary.BigEndian.Uint64(b)), Uptime: binary.BigEndian.Uint64(b[8:]),
		Total: binary.BigEndian.Uint64(b[16:]), Used: binary.BigEndian.Uint64(b[24:]),
		CPUTemp: meta.CPUTemp, GPUTemp: meta.GPUTemp,
		CPUPower: meta.CPUPower, GPUPower: meta.GPUPower,
		VRAMTotal: meta.VRAMTotal,
		Hardware: meta.Hardware, Apps: meta.Apps,
	}
	for i, x := range []**float64{&m.CPU, &m.GPU, &m.VRAM} {
		v := math.Float64frombits(binary.BigEndian.Uint64(b[32+i*8:]))
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			*x = &v
		}
	}
	*p = Payload{Metrics: m, Events: meta.Events, Result: meta.Result}
	return nil
}
