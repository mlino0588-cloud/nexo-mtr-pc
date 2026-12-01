package wol

import (
	"bytes"
	"testing"
)

func TestPacket(t *testing.T) {
	b, e := Packet("02:00:00:00:00:01")
	if e != nil || len(b) != 102 {
		t.Fatal("invalid packet")
	}
	if !bytes.Equal(b[:6], bytes.Repeat([]byte{255}, 6)) {
		t.Fatal("invalid header")
	}
	for i := 6; i < 102; i += 6 {
		if !bytes.Equal(b[i:i+6], []byte{2, 0, 0, 0, 0, 1}) {
			t.Fatal("MAC repeat wrong")
		}
	}
	if _, e = Packet("private-invalid"); e == nil {
		t.Fatal("accepted malformed MAC")
	}
}
