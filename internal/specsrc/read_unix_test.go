//go:build !windows

package specsrc

import (
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadFileRefusesFIFO(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pipe.md")
	require.NoError(t, syscall.Mkfifo(p, 0o600))
	// Reading a FIFO with no writer would block forever.
	_, err := ReadFile(p)
	require.Error(t, err)
}
