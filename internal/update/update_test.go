package update

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestSignatureAndDowngrade(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	data := []byte("archive")
	h := sha256.Sum256(data)
	m, _ := json.Marshal(Manifest{Version: 2, SHA256: hex.EncodeToString(h[:])})
	sig := ed25519.Sign(priv, m)
	if _, e := Verify(m, sig, pub, data, 1); e != nil {
		t.Fatal(e)
	}
	if _, e := Verify(m, sig, pub, data, 2); e == nil {
		t.Fatal("downgrade")
	}
	if _, e := Verify(m, sig, pub, []byte("tamper"), 1); e == nil {
		t.Fatal("tamper")
	}
	sig[0] ^= 1
	if _, e := Verify(m, sig, pub, data, 1); e == nil {
		t.Fatal("signature")
	}
}
func TestZipTraversal(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("../outside.exe")
	w.Write([]byte("bad"))
	z.Close()
	if Stage(b.Bytes(), t.TempDir()) == nil {
		t.Fatal("traversal accepted")
	}
}
