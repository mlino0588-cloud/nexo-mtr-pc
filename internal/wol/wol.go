package wol

import (
	"errors"
	"net"
	"time"
)

func Packet(mac string) ([]byte, error) {
	m, e := net.ParseMAC(mac)
	if e != nil || len(m) != 6 {
		return nil, errors.New("invalid ethernet MAC")
	}
	b := make([]byte, 102)
	for i := 0; i < 6; i++ {
		b[i] = 255
	}
	for i := 6; i < len(b); i += 6 {
		copy(b[i:], m)
	}
	return b, nil
}
func Send(mac, addr string) error {
	b, e := Packet(mac)
	if e != nil {
		return e
	}
	a, e := net.ResolveUDPAddr("udp4", addr)
	if e != nil {
		return e
	}
	c, e := net.DialUDP("udp4", nil, a)
	if e != nil {
		return e
	}
	defer c.Close()
	c.SetWriteDeadline(time.Now().Add(time.Second))
	_, e = c.Write(b)
	return e
}
