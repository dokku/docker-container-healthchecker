package privsep

import (
	"os"
	"strings"
)

// DefaultDockerHost is the docker api address used when DOCKER_HOST is unset
const DefaultDockerHost = "unix:///var/run/docker.sock"

// DockerSocketPath returns the unix socket path for a DOCKER_HOST value, and
// false when the docker api is not reached through a unix socket
func DockerSocketPath(dockerHost string) (string, bool) {
	if dockerHost == "" {
		dockerHost = DefaultDockerHost
	}

	path, ok := strings.CutPrefix(dockerHost, "unix://")
	if !ok {
		return "", false
	}

	return path, true
}

// SocketAccessible reports whether a user can read and write a socket with the
// given mode and ownership
func SocketAccessible(mode os.FileMode, ownerUID uint32, ownerGID uint32, u *User) bool {
	perm := mode.Perm()
	if u.Uid == ownerUID {
		return perm&0o600 == 0o600
	}

	if u.Gid == ownerGID {
		return perm&0o060 == 0o060
	}

	for _, group := range u.Groups {
		if group == ownerGID {
			return perm&0o060 == 0o060
		}
	}

	return perm&0o006 == 0o006
}
