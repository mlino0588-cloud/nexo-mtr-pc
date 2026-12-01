package client

import (
	"bytes"
	"errors"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/wire"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	URL, Token string
	HTTP       *http.Client
}

func New(raw, token string) (*Client, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("invalid server URL")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")) {
		return nil, errors.New("HTTPS required outside localhost")
	}
	if len(token) < 32 {
		return nil, errors.New("token must contain at least 32 characters")
	}
	return &Client{raw, token, &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect rejected") }}}, nil
}
func (c *Client) Poll(path string, p wire.Payload) (wire.Cmd, error) {
	var out wire.Cmd
	b, e := wire.Encode(wire.Report, p)
	if e != nil {
		return out, e
	}
	r, e := http.NewRequest("POST", c.URL+path, bytes.NewReader(b))
	if e != nil {
		return out, e
	}
	r.Header.Set("Authorization", "Bearer "+c.Token)
	r.Header.Set("Content-Type", "application/octet-stream")
	res, e := c.HTTP.Do(r)
	if e != nil {
		return out, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return out, errors.New("server rejected request")
	}
	return out, wire.Decode(res.Body, wire.Command, &out)
}
func (c *Client) UploadScreen(b []byte) error {
	if len(b) > 1024*1024 {
		return errors.New("screen too large")
	}
	r, e := http.NewRequest("POST", c.URL+"/screen", bytes.NewReader(b))
	if e != nil {
		return e
	}
	r.Header.Set("Authorization", "Bearer "+c.Token)
	r.Header.Set("Content-Type", "image/jpeg")
	res, e := c.HTTP.Do(r)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errors.New("screen upload rejected")
	}
	return nil
}
