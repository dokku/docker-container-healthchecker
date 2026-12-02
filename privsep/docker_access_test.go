package privsep

import (
	"io/fs"
	"testing"
)

func fileMode(mode uint32) fs.FileMode {
	return fs.FileMode(mode) | fs.ModeSocket
}

func TestDockerSocketPath(t *testing.T) {
	tests := []struct {
		dockerHost string
		wantPath   string
		wantUnix   bool
	}{
		{dockerHost: "", wantPath: "/var/run/docker.sock", wantUnix: true},
		{dockerHost: "unix:///run/user/1000/docker.sock", wantPath: "/run/user/1000/docker.sock", wantUnix: true},
		{dockerHost: "tcp://127.0.0.1:2375", wantPath: "", wantUnix: false},
		{dockerHost: "ssh://deploy@example.com", wantPath: "", wantUnix: false},
	}

	for _, tt := range tests {
		path, isUnix := DockerSocketPath(tt.dockerHost)
		if path != tt.wantPath || isUnix != tt.wantUnix {
			t.Errorf("DockerSocketPath(%q) = (%q, %v), want (%q, %v)", tt.dockerHost, path, isUnix, tt.wantPath, tt.wantUnix)
		}
	}
}

func TestSocketAccessible(t *testing.T) {
	deploy := &User{Uid: 1000, Gid: 1000, Groups: []uint32{1000, 994}, Username: "deploy"}

	tests := []struct {
		name     string
		mode     uint32
		ownerUID uint32
		ownerGID uint32
		want     bool
	}{
		{name: "docker group member", mode: 0o660, ownerUID: 0, ownerGID: 994, want: true},
		{name: "root group only", mode: 0o660, ownerUID: 0, ownerGID: 0, want: false},
		{name: "owner", mode: 0o600, ownerUID: 1000, ownerGID: 0, want: true},
		{name: "owner without write", mode: 0o466, ownerUID: 1000, ownerGID: 0, want: false},
		{name: "primary group", mode: 0o660, ownerUID: 0, ownerGID: 1000, want: true},
		{name: "group read only", mode: 0o640, ownerUID: 0, ownerGID: 994, want: false},
		{name: "world accessible", mode: 0o666, ownerUID: 0, ownerGID: 0, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SocketAccessible(fileMode(tt.mode), tt.ownerUID, tt.ownerGID, deploy)
			if got != tt.want {
				t.Errorf("SocketAccessible() = %v, want %v", got, tt.want)
			}
		})
	}
}
