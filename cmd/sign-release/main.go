// Maintainer utility. Keep generated private/update.key offline and out of Git.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	generate := flag.Bool("keygen", false, "generate offline signing key")
	keyPath := flag.String("key", "private/update.key", "private key path")
	archive := flag.String("archive", "update.zip", "release archive")
	version := flag.Int("version", 2, "increasing release integer")
	out := flag.String("out", "release", "output folder")
	flag.Parse()
	if e := os.MkdirAll(*out, 0700); e != nil {
		panic(e)
	}
	if *generate {
		if _, e := os.Stat(*keyPath); e == nil {
			panic("key already exists; refusing overwrite")
		}
		pub, priv, e := ed25519.GenerateKey(rand.Reader)
		if e != nil {
			panic(e)
		}
		if e = os.MkdirAll(filepath.Dir(*keyPath), 0700); e != nil {
			panic(e)
		}
		if e = os.WriteFile(*keyPath, []byte(base64.StdEncoding.EncodeToString(priv)), 0600); e != nil {
			panic(e)
		}
		if e = os.WriteFile(filepath.Join(*out, "update.pub"), []byte(base64.StdEncoding.EncodeToString(pub)), 0644); e != nil {
			panic(e)
		}
		fmt.Println("Signing key created privately. Distribute only update.pub with the first trusted installation.")
		return
	}
	keyText, e := os.ReadFile(*keyPath)
	if e != nil {
		panic(e)
	}
	key, e := base64.StdEncoding.DecodeString(strings.TrimSpace(string(keyText)))
	if e != nil || len(key) != 64 {
		panic("invalid signing key")
	}
	b, e := os.ReadFile(*archive)
	if e != nil {
		panic(e)
	}
	hash := sha256.Sum256(b)
	m, e := json.Marshal(struct {
		Version int    `json:"version"`
		SHA256  string `json:"sha256"`
	}{*version, hex.EncodeToString(hash[:])})
	if e != nil {
		panic(e)
	}
	for name, data := range map[string][]byte{"update.json": m, "update.sig": []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(key, m))), "update.zip": b} {
		if e = os.WriteFile(filepath.Join(*out, name), data, 0644); e != nil {
			panic(e)
		}
	}
	fmt.Println("Signed release prepared. Never publish the private key.")
}
