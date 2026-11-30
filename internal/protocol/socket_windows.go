//go:build windows

package protocol

// CheckSocket is a no-op on Windows: the socket lives in a per-user folder
// (the user cache or temp folder), which other users cannot open.
func CheckSocket(string) error { return nil }

// CheckSocketDir is a no-op on Windows, for the same reason.
func CheckSocketDir(string) error { return nil }
