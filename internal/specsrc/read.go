package specsrc

import (
	"io"
	"os"

	"github.com/rrgmc/ai-incontext/internal/protocol"
)

// MaxFileSize is the largest document or code file read. Larger files, and
// anything that is not a regular file (a FIFO or a device would block or
// never end), are refused.
const MaxFileSize = 8 << 20

// ReadFile reads a regular file of at most MaxFileSize bytes.
func ReadFile(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errf(protocol.CodeBadRequest, "%s is not a regular file", path)
	}
	if st.Size() > MaxFileSize {
		return nil, errf(protocol.CodeBadRequest, "%s is larger than %d MiB", path, MaxFileSize>>20)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxFileSize {
		return nil, errf(protocol.CodeBadRequest, "%s is larger than %d MiB", path, MaxFileSize>>20)
	}
	return data, nil
}
