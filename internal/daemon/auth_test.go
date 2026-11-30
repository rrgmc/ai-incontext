package daemon

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ai-incontext/internal/protocol"
)

// noAuth, as a header key for h.do, sends the request without the access key.
const noAuth = "X-Test-No-Auth"

func TestAccessKey(t *testing.T) {
	h := newHarness(t)
	cwd, specPath := writeSpec(t)
	b := h.bridge("ws_A", cwd)
	b.req(protocol.TypeSpecShow, &protocol.SpecShow{RootAbs: specPath})
	b.req(protocol.TypeAsk, askBody(cwd, specPath, "qs_1"))
	none := map[string]string{noAuth: ""}

	// Without the key: no page, no state, no answers.
	resp := h.do(http.MethodGet, "/", nil, none)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "access key")
	for _, p := range []string{"/w/ws_A", "/w/ws_A/events", "/events", "/w/ws_A/doc?path=spec.md"} {
		resp = h.do(http.MethodGet, p, nil, none)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, p)
	}
	resp = h.do(http.MethodPost, "/w/ws_A/qs/qs_1/answer", url.Values{"sel.q1": {"Reset"}}, none)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	resp = h.do(http.MethodPost, "/w/ws_A/presence", url.Values{"active": {"1"}},
		map[string]string{noAuth: "", "Cookie": h.d.AuthCookie().Name + "=" + NewToken()})
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "a wrong key")

	// The page's own assets need no key.
	resp = h.do(http.MethodGet, "/static/app.css", nil, none)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// A wrong key in the URL is refused; the right one becomes a cookie and
	// leaves the URL.
	resp = h.do(http.MethodGet, "/w/ws_A?t="+NewToken(), nil, none)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(h.d.EntryURL("/w/ws_A"))
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusSeeOther, resp.StatusCode)
	assert.Equal(t, "/w/ws_A", resp.Header.Get("Location"))
	var got *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == h.d.AuthCookie().Name {
			got = c
		}
	}
	require.NotNil(t, got)
	assert.Equal(t, h.d.Token(), got.Value)
	assert.True(t, got.HttpOnly)
	assert.Equal(t, http.SameSiteStrictMode, got.SameSite)

	// With the key, all works.
	resp = h.do(http.MethodGet, "/w/ws_A", nil, nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSecurityHeaders(t *testing.T) {
	h := newHarness(t)
	for _, hdr := range []map[string]string{nil, {noAuth: ""}} {
		resp := h.do(http.MethodGet, "/", nil, hdr)
		assert.Equal(t, "DENY", resp.Header.Get("X-Frame-Options"))
		csp := resp.Header.Get("Content-Security-Policy")
		assert.Contains(t, csp, "frame-ancestors 'none'")
		assert.Contains(t, csp, "img-src 'self' data:")
		assert.Contains(t, csp, "script-src 'self';")
	}
}

func TestRemoteAddressRefused(t *testing.T) {
	h := newHarness(t)
	req := httptest.NewRequest(http.MethodGet, h.http.URL+"/", nil)
	req.Host = h.host
	req.RemoteAddr = "192.0.2.7:51000"
	req.AddCookie(h.d.AuthCookie())
	rec := httptest.NewRecorder()
	h.d.Handler().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	req.RemoteAddr = "[::1]:51000"
	rec = httptest.NewRecorder()
	h.d.Handler().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestListenHTTPLoopbackOnly(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:0", ":0", "192.0.2.7:0", "example.com:0"} {
		_, err := ListenHTTP(addr)
		assert.Error(t, err, addr)
	}
	ln, err := ListenHTTP("127.0.0.1:0")
	require.NoError(t, err)
	_ = ln.Close()
}

func TestLoadToken(t *testing.T) {
	p := filepath.Join(t.TempDir(), "d.sock.token")
	a, err := LoadToken(p)
	require.NoError(t, err)
	assert.True(t, validToken(a))
	b, err := LoadToken(p)
	require.NoError(t, err)
	assert.Equal(t, a, b, "the key survives a restart")
	if runtime.GOOS != "windows" {
		st, err := os.Stat(p)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), st.Mode().Perm())
		// A key others could read is replaced.
		require.NoError(t, os.Chmod(p, 0o644))
		c, err := LoadToken(p)
		require.NoError(t, err)
		assert.NotEqual(t, a, c)
	}
	require.NoError(t, os.WriteFile(p, []byte("short"), 0o600))
	d, err := LoadToken(p)
	require.NoError(t, err)
	assert.True(t, validToken(d), "a malformed key is replaced")
}
