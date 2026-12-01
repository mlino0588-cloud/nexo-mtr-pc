// Package update verifies signed update packages before any executable is replaced.
package update

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type Manifest struct {
	Version int    `json:"version"`
	SHA256  string `json:"sha256"`
}

func Verify(manifest, signature, key, archive []byte, current int) (Manifest, error) {
	var m Manifest
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, manifest, signature) {
		return m, errors.New("invalid update signature")
	}
	if e := json.Unmarshal(manifest, &m); e != nil {
		return m, e
	}
	if m.Version <= current {
		return m, errors.New("update version must increase")
	}
	h := sha256.Sum256(archive)
	if hex.EncodeToString(h[:]) != m.SHA256 {
		return m, errors.New("archive checksum mismatch")
	}
	return m, nil
}

var allowed = map[string]bool{"nexo-mtr.exe": true, "setup.ps1": true, "Configurar.cmd": true, "Iniciar.cmd": true}

func Stage(archive []byte, dir string) error {
	z, e := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if e != nil {
		return e
	}
	seen := map[string]bool{}
	var total uint64
	for _, f := range z.File {
		total += f.UncompressedSize64
		if !allowed[f.Name] || seen[f.Name] || f.Mode()&os.ModeSymlink != 0 || total > 32<<20 {
			return errors.New("unsafe update contents")
		}
		seen[f.Name] = true
	}
	if !seen["nexo-mtr.exe"] || !seen["setup.ps1"] {
		return errors.New("incomplete update")
	}
	for _, f := range z.File {
		r, e := f.Open()
		if e != nil {
			return e
		}
		b, e := io.ReadAll(io.LimitReader(r, 32<<20+1))
		r.Close()
		if e != nil {
			return e
		}
		if len(b) > 32<<20 {
			return errors.New("oversize entry")
		}
		if e = os.WriteFile(filepath.Join(dir, f.Name), b, 0600); e != nil {
			return e
		}
	}
	return nil
}
