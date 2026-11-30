package tools

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestViewerURL(t *testing.T) {
	for _, u := range []string{
		"http://127.0.0.1:7878/w/ws_A?t=abc",
		"http://localhost:7879/",
		"http://[::1]:7878/",
	} {
		assert.True(t, ViewerURL(u), u)
	}
	for _, u := range []string{
		"",
		`C:\Windows\System32\calc.exe`,
		"file:///etc/passwd",
		"https://127.0.0.1:7878/",
		"http://example.com/",
		"http://127.0.0.1.example.com/",
		"http://user@127.0.0.1:7878/",
		"vscode://file/x",
		"javascript:alert(1)",
	} {
		assert.False(t, ViewerURL(u), u)
	}
}
