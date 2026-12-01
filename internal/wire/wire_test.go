package wire

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

func TestRoundtrip(t *testing.T) {
	f := 12.0
	temp, power, total := 61.0, 92.5, 8.0*1024*1024*1024
	p := Payload{Metrics: Metrics{At: 1700000000, Uptime: 100, Total: 16000000, Used: 8000000, CPU: &f, GPUTemp: &temp, GPUPower: &power, VRAMTotal: &total, Hardware: "Test CPU", Apps: []App{{ID: "test", Name: "App"}}}, Events: []Event{{ID: "e", At: 42, Kind: "test"}}}
	b, e := Encode(Report, p)
	if e != nil {
		t.Fatal(e)
	}
	if binary.BigEndian.Uint64(b[9:]) != 1700000000 {
		t.Fatal("not binary metrics")
	}
	var out Payload
	if e = Decode(bytes.NewReader(b), Report, &out); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(p, out) {
		t.Fatalf("mismatch %#v", out)
	}
}
func TestInvalidFrames(t *testing.T) {
	good, _ := Encode(Command, Cmd{ID: "1", Action: "shutdown"})
	bad := append([]byte(nil), good...)
	bad[3] = 8
	huge := append([]byte(nil), good...)
	binary.BigEndian.PutUint32(huge[5:], Max+1)
	for _, b := range [][]byte{bad, huge, good[:8], append(good, 0)} {
		var c Cmd
		if Decode(bytes.NewReader(b), Command, &c) == nil {
			t.Fatal("invalid frame accepted")
		}
	}
}
func FuzzDecode(f *testing.F) {
	b, _ := Encode(Command, Cmd{Action: "refresh"})
	f.Add(b)
	f.Fuzz(func(t *testing.T, b []byte) { var c Cmd; Decode(bytes.NewReader(b), Command, &c) })
}
