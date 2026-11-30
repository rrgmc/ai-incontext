package specsrc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ai-incontext/internal/protocol"
)

func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	require.NoError(t, os.WriteFile(p, []byte("# A\n"), 0o644))
	b, err := ReadFile(p)
	require.NoError(t, err)
	assert.Equal(t, "# A\n", string(b))

	_, err = ReadFile(dir)
	require.Error(t, err, "a folder")
	assert.Equal(t, protocol.CodeBadRequest, Code(err))

	big := filepath.Join(dir, "big.md")
	f, err := os.Create(big)
	require.NoError(t, err)
	require.NoError(t, f.Truncate(MaxFileSize+1))
	require.NoError(t, f.Close())
	_, err = ReadFile(big)
	require.Error(t, err, "a file over the limit")
	assert.Contains(t, err.Error(), "larger than")

	_, err = ReadFile(filepath.Join(dir, "missing.md"))
	assert.ErrorIs(t, err, os.ErrNotExist)
}
