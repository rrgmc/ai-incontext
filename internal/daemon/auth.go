package daemon

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The HTTP API needs a secret, the access key: without it any local process
// (another user, a sandbox, a container sharing the loopback) could read what
// the viewer shows and answer Claude's questions. The key travels once in the
// URL the daemon hands out (?t=…); the daemon then sets it as a cookie and
// redirects to the same URL without it.

// tokenParam is the query parameter that carries the access key.
const tokenParam = "t"

// tokenBytes is the access key's length before encoding.
const tokenBytes = 32

// cookieMaxAge keeps the cookie across browser restarts. The key lives in a
// file beside the socket, so it survives daemon restarts too.
const cookieMaxAge = 400 * 24 * 60 * 60

// NewToken returns a random access key.
func NewToken() string {
	b := make([]byte, tokenBytes)
	if _, err := rand.Read(b); err != nil {
		panic("ai-incontext: no random source: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func validToken(t string) bool {
	b, err := base64.RawURLEncoding.DecodeString(t)
	return err == nil && len(b) == tokenBytes
}

// TokenPath is the file that keeps the access key of the daemon on sock.
func TokenPath(sock string) string { return sock + ".token" }

// LoadToken reads the access key from path, or creates the file with a new
// key (mode 0600) when it is missing, malformed or readable by others.
func LoadToken(path string) (string, error) {
	if st, err := os.Stat(path); err == nil && st.Mode().IsRegular() &&
		(runtime.GOOS == "windows" || st.Mode().Perm()&0o077 == 0) {
		if b, err := os.ReadFile(path); err == nil {
			if t := strings.TrimSpace(string(b)); validToken(t) {
				return t, nil
			}
		}
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	t := NewToken()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil && runtime.GOOS != "windows" {
		_ = tmp.Close()
		return "", err
	}
	if _, err := tmp.WriteString(t + "\n"); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", fmt.Errorf("saving the access key: %w", err)
	}
	return t, nil
}

// SetToken replaces the access key; call it before serving HTTP.
func (d *Daemon) SetToken(t string) {
	d.mu.Lock()
	d.token = t
	d.mu.Unlock()
}

// Token returns the access key.
func (d *Daemon) Token() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.token
}

// EntryURL is the URL of path with the access key, for handing out: the
// first visit turns the key into a cookie. d.mu is not held.
func (d *Daemon) EntryURL(path string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.entryURL(path)
}

// entryURL is EntryURL with d.mu held.
func (d *Daemon) entryURL(path string) string {
	return d.BaseURL + path + "?" + tokenParam + "=" + d.token
}

// CookieName is the name of the access-key cookie for a port. Cookies are
// not separated by port, so the port is part of the name.
func CookieName(port string) string { return "ai-incontext-" + port }

// AuthCookie is the access-key cookie for the daemon's own address, for tests
// and clients that skip the entry URL.
func (d *Daemon) AuthCookie() *http.Cookie {
	d.mu.Lock()
	base, token := d.BaseURL, d.token
	d.mu.Unlock()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(base, "http://"))
	return &http.Cookie{Name: CookieName(port), Value: token}
}

func sameToken(a, b string) bool {
	return a != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// isLoopbackHost reports whether host (no port) is a loopback address or
// "localhost".
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// authPage is shown for a page request without the access key.
const authPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>ai-incontext</title>
<link rel="stylesheet" href="/static/app.css"></head>
<body><main class="empty"><h1>ai-incontext needs its access key</h1>
<p>Open the link Claude gives you, or run <code>ai-incontext serve</code> in a
terminal: it prints the link to this viewer, with the key.</p></main></body></html>
`
