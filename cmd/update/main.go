package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/platform"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/update"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func fetch(u string, max int64) ([]byte, error) {
	p, e := url.Parse(u)
	if e != nil || p.Scheme != "https" || p.User != nil {
		return nil, errors.New("HTTPS update URL required")
	}
	c := &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 5 {
			return errors.New("unsafe redirect")
		}
		return nil
	}}
	r, e := c.Get(u)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, errors.New("download failed")
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, max+1))
	if int64(len(b)) > max {
		return nil, errors.New("download too large")
	}
	return b, e
}
func run() error {
	base := flag.String("url", "", "HTTPS directory containing update.json, update.sig, update.zip")
	dir := flag.String("dir", ".", "installed portable folder")
	flag.Parse()
	release, e := platform.Lock()
	if e != nil {
		return e
	}
	defer release()
	if *base == "" {
		return errors.New("use --url https://.../release after stopping the agent")
	}
	keyText, e := os.ReadFile(filepath.Join(*dir, "update.pub"))
	if e != nil {
		return errors.New("trusted update.pub missing; configure your release signing key first")
	}
	key, e := base64.StdEncoding.DecodeString(strings.TrimSpace(string(keyText)))
	if e != nil {
		return e
	}
	current := 1
	v, e := os.ReadFile(filepath.Join(*dir, "version.json"))
	if e == nil {
		var x struct {
			Version int `json:"version"`
		}
		if e = json.Unmarshal(v, &x); e != nil {
			return e
		}
		current = x.Version
	}
	manifest, e := fetch(strings.TrimRight(*base, "/")+"/update.json", 4096)
	if e != nil {
		return e
	}
	sigText, e := fetch(strings.TrimRight(*base, "/")+"/update.sig", 1024)
	if e != nil {
		return e
	}
	sig, e := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigText)))
	if e != nil {
		return e
	}
	archive, e := fetch(strings.TrimRight(*base, "/")+"/update.zip", 32<<20)
	if e != nil {
		return e
	}
	m, e := update.Verify(manifest, sig, key, archive, current)
	if e != nil {
		return e
	}
	stage, e := os.MkdirTemp(*dir, ".update-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(stage)
	if e = update.Stage(archive, stage); e != nil {
		return e
	}
	entries, e := os.ReadDir(stage)
	if e != nil {
		return e
	}
	backup, e := os.MkdirTemp(*dir, "backup-")
	if e != nil {
		return e
	}
	installed := []string{}
	rollback := func() {
		for _, name := range installed {
			os.Remove(filepath.Join(*dir, name))
			os.Rename(filepath.Join(backup, name), filepath.Join(*dir, name))
		}
	}
	for _, f := range entries {
		dst := filepath.Join(*dir, f.Name())
		if _, e = os.Stat(dst); e == nil {
			if e = os.Rename(dst, filepath.Join(backup, f.Name())); e != nil {
				rollback()
				return errors.New("close the agent and setup window, then retry")
			}
		}
		installed = append(installed, f.Name())
		if e = os.Rename(filepath.Join(stage, f.Name()), dst); e != nil {
			rollback()
			return e
		}
	}
	v, _ = json.Marshal(map[string]int{"version": m.Version})
	if e = os.WriteFile(filepath.Join(*dir, "version.json"), v, 0600); e != nil {
		rollback()
		return e
	}
	fmt.Println("Updated. Backup retained; private configuration preserved.")
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
