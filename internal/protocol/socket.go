package protocol

import (
	"net"
	"time"
)

// DialSocket connects to the daemon socket at path after CheckSocket: a
// socket another user made (squatting the path before the daemon started)
// would see every question and could answer them.
func DialSocket(path string, timeout time.Duration) (net.Conn, error) {
	if err := CheckSocket(path); err != nil {
		return nil, err
	}
	return net.DialTimeout("unix", path, timeout)
}
