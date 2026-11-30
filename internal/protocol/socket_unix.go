//go:build !windows

package protocol

import (
	"fmt"
	"os"
	"syscall"
)

// CheckSocket refuses a socket file owned by another user. A missing file
// passes: dialing it fails on its own.
func CheckSocket(path string) error {
	st, err := os.Lstat(path)
	if err != nil {
		return nil
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); ok && int(sys.Uid) != os.Getuid() {
		return fmt.Errorf("%s belongs to another user (uid %d); refusing to use it", path, sys.Uid)
	}
	return nil
}

// CheckSocketDir refuses a socket folder another user could control: a
// symlink, one owned by another user (other than root), or one others may
// write to without the sticky bit. A folder made in advance by someone else,
// such as the fallback in the temp directory, is caught here.
func CheckSocketDir(dir string) error {
	st, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
		return fmt.Errorf("socket folder %s is not a plain folder", dir)
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); ok && int(sys.Uid) != os.Getuid() && sys.Uid != 0 {
		return fmt.Errorf("socket folder %s belongs to another user (uid %d)", dir, sys.Uid)
	}
	if st.Mode().Perm()&0o022 != 0 && st.Mode()&os.ModeSticky == 0 {
		return fmt.Errorf("socket folder %s can be written by other users", dir)
	}
	return nil
}
