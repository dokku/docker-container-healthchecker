//go:build !linux

package privsep

import (
	"fmt"
	"os"
)

// Supported reports whether the process can be split on this platform
func Supported() bool {
	return false
}

// Supervise is not available on this platform
func Supervise(args []string, u *User) int {
	fmt.Fprintln(os.Stderr, "running as another user is not supported on this platform")
	return 1
}
