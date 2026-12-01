//go:build windows

package platform

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"syscall"
	"unsafe"
)

// Capture primary display directly into a small DIB. No full-resolution screenshot or subprocess.
func Screenshot() ([]byte, error) {
	g := syscall.NewLazyDLL("gdi32.dll")
	dc, _, _ := user.NewProc("GetDC").Call(0)
	if dc == 0 {
		return nil, errors.New("desktop unavailable")
	}
	defer user.NewProc("ReleaseDC").Call(0, dc)
	sw, _, _ := user.NewProc("GetSystemMetrics").Call(0)
	sh, _, _ := user.NewProc("GetSystemMetrics").Call(1)
	if sw == 0 || sh == 0 || sw > 32768 || sh > 32768 {
		return nil, errors.New("invalid screen dimensions")
	}
	w, h := int(sw), int(sh)
	if w > 1280 {
		h = h * 1280 / w
		w = 1280
	}
	if h > 720 {
		w = w * 720 / h
		h = 720
	}
	if w < 1 || h < 1 {
		return nil, errors.New("invalid dimensions")
	}
	mem, _, _ := g.NewProc("CreateCompatibleDC").Call(dc)
	if mem == 0 {
		return nil, errors.New("cannot create capture DC")
	}
	defer g.NewProc("DeleteDC").Call(mem)
	type header struct {
		Size                   uint32
		Width, Height          int32
		Planes, Bits           uint16
		Compression, SizeImage uint32
		XPels, YPels           int32
		Colors, Important      uint32
	}
	info := header{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	var pixels uintptr
	bitmap, _, _ := g.NewProc("CreateDIBSection").Call(mem, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bitmap == 0 || pixels == 0 {
		return nil, errors.New("cannot allocate capture")
	}
	defer g.NewProc("DeleteObject").Call(bitmap)
	old, _, _ := g.NewProc("SelectObject").Call(mem, bitmap)
	defer g.NewProc("SelectObject").Call(mem, old)
	g.NewProc("SetStretchBltMode").Call(mem, 4)
	ok, _, _ := g.NewProc("StretchBlt").Call(mem, 0, 0, uintptr(w), uintptr(h), dc, 0, 0, sw, sh, 0x00CC0020)
	if ok == 0 {
		return nil, errors.New("capture failed; unlock the Windows session")
	}
	g.NewProc("GdiFlush").Call()
	raw := unsafe.Slice((*byte)(unsafe.Pointer(pixels)), w*h*4)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(raw); i += 4 {
		img.Pix[i] = raw[i+2]
		img.Pix[i+1] = raw[i+1]
		img.Pix[i+2] = raw[i]
		img.Pix[i+3] = 255
	}
	var out bytes.Buffer
	if e := jpeg.Encode(&out, img, &jpeg.Options{Quality: 65}); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
