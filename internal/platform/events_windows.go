//go:build windows

package platform

import (
	"encoding/xml"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/wire"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

// Read real Windows boot/shutdown event timestamps at startup, including after offline shutdowns.
func SystemEvents() []wire.Event {
	dll := syscall.NewLazyDLL("wevtapi.dll")
	query := `*[System[(Provider[@Name='Microsoft-Windows-Kernel-General'] and (EventID=12 or EventID=13)) or (Provider[@Name='EventLog'] and EventID=6008)]]`
	h, _, _ := dll.NewProc("EvtQuery").Call(0, uintptr(unsafe.Pointer(ptr("System"))), uintptr(unsafe.Pointer(ptr(query))), 0x1|0x200)
	if h == 0 {
		return nil
	}
	defer dll.NewProc("EvtClose").Call(h)
	var handles [16]uintptr
	var count uint32
	ok, _, _ := dll.NewProc("EvtNext").Call(h, 16, uintptr(unsafe.Pointer(&handles[0])), 1000, 0, uintptr(unsafe.Pointer(&count)))
	if ok == 0 {
		return nil
	}
	out := []wire.Event{}
	for _, ev := range handles[:count] {
		var used, properties uint32
		dll.NewProc("EvtRender").Call(0, ev, 1, 0, 0, uintptr(unsafe.Pointer(&used)), uintptr(unsafe.Pointer(&properties)))
		if used > 0 && used < 128*1024 {
			buf := make([]uint16, (used+1)/2)
			r, _, _ := dll.NewProc("EvtRender").Call(0, ev, 1, uintptr(used), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&used)), uintptr(unsafe.Pointer(&properties)))
			if r != 0 {
				var x struct {
					System struct {
						EventID       int
						EventRecordID uint64
						TimeCreated   struct {
							SystemTime string `xml:",attr"`
						}
					}
				}
				if xml.Unmarshal([]byte(syscall.UTF16ToString(buf)), &x) == nil {
					t, e := time.Parse(time.RFC3339Nano, x.System.TimeCreated.SystemTime)
					if e == nil {
						kind := map[int]string{12: "windows_boot", 13: "windows_shutdown", 6008: "unexpected_shutdown_reported"}[x.System.EventID]
						out = append(out, wire.Event{ID: "winlog-" + strconv.FormatUint(x.System.EventRecordID, 10) + "-" + strconv.FormatInt(t.Unix(), 10), At: t.Unix(), Kind: kind, Detail: "Windows System event " + strconv.Itoa(x.System.EventID)})
					}
				}
			}
		}
		dll.NewProc("EvtClose").Call(ev)
	}
	return out
}
