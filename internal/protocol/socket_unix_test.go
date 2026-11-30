//go:build !windows

package protocol

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckSocketDir(t *testing.T) {
	base := t.TempDir()
	ok := filepath.Join(base, "ok")
	require.NoError(t, os.Mkdir(ok, 0o700))
	assert.NoError(t, CheckSocketDir(ok))

	open := filepath.Join(base, "open")
	require.NoError(t, os.Mkdir(open, 0o700))
	require.NoError(t, os.Chmod(open, 0o777))
	assert.Error(t, CheckSocketDir(open), "writable by others")

	sticky := filepath.Join(base, "sticky")
	require.NoError(t, os.Mkdir(sticky, 0o700))
	require.NoError(t, os.Chmod(sticky, 0o777|os.ModeSticky))
	assert.NoError(t, CheckSocketDir(sticky), "like /tmp")

	link := filepath.Join(base, "link")
	require.NoError(t, os.Symlink(ok, link))
	assert.Error(t, CheckSocketDir(link), "a symlink")
}

func TestCheckSocket(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.sock")
	assert.NoError(t, CheckSocket(p), "a missing socket passes")
	require.NoError(t, os.WriteFile(p, nil, 0o600))
	assert.NoError(t, CheckSocket(p), "our own file")
	// A file owned by another user needs root to set up; CheckSocket's uid
	// comparison is covered by reading.
}
