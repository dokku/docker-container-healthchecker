package privsep

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	container_types "github.com/moby/moby/api/types/container"

	"docker-container-healthchecker/appjson"
)

func envFrom(values map[string]string) func(string) string {
	return func(name string) string {
		return values[name]
	}
}

func lookupFixed(u *User, err error) UserLookup {
	return func(uid string) (*User, error) {
		return u, err
	}
}

func TestInvokingUser(t *testing.T) {
	deploy := &User{Uid: 1000, Gid: 1000, Groups: []uint32{1000, 999}, Username: "deploy", HomeDir: "/home/deploy"}

	tests := []struct {
		name     string
		euid     int
		env      map[string]string
		lookup   UserLookup
		wantUser *User
		wantErr  bool
	}{
		{
			name:   "not running as root",
			euid:   1000,
			env:    map[string]string{"SUDO_UID": "1000"},
			lookup: lookupFixed(deploy, nil),
		},
		{
			name:   "root without sudo",
			euid:   0,
			env:    map[string]string{},
			lookup: lookupFixed(deploy, nil),
		},
		{
			name:   "root through sudo by root",
			euid:   0,
			env:    map[string]string{"SUDO_UID": "0"},
			lookup: lookupFixed(deploy, nil),
		},
		{
			name:     "root through sudo by another user",
			euid:     0,
			env:      map[string]string{"SUDO_UID": "1000"},
			lookup:   lookupFixed(deploy, nil),
			wantUser: deploy,
		},
		{
			name:    "invalid sudo uid",
			euid:    0,
			env:     map[string]string{"SUDO_UID": "deploy"},
			lookup:  lookupFixed(deploy, nil),
			wantErr: true,
		},
		{
			name:    "unknown sudo uid",
			euid:    0,
			env:     map[string]string{"SUDO_UID": "4242"},
			lookup:  lookupFixed(nil, errors.New("unknown user")),
			wantErr: true,
		},
		{
			name:   "sudo uid resolving to root",
			euid:   0,
			env:    map[string]string{"SUDO_UID": "4242"},
			lookup: lookupFixed(&User{Uid: 0, Username: "toor"}, nil),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := InvokingUser(tt.euid, envFrom(tt.env), tt.lookup)
			if (err != nil) != tt.wantErr {
				t.Fatalf("InvokingUser() error = %v, wantErr %v", err, tt.wantErr)
			}

			if u != tt.wantUser {
				t.Errorf("InvokingUser() = %v, want %v", u, tt.wantUser)
			}
		})
	}
}

func TestChildEnv(t *testing.T) {
	u := &User{Username: "deploy", HomeDir: "/home/deploy"}
	environ := []string{
		"HOME=/root",
		"USER=root",
		"LOGNAME=root",
		"PATH=/usr/bin:/bin",
		"DOCKER_HOST=unix:///var/run/docker.sock",
		HelperFDsEnv + "=5,6",
	}

	got := ChildEnv(environ, u)
	want := map[string]string{
		"HOME":        "/home/deploy",
		"USER":        "deploy",
		"LOGNAME":     "deploy",
		"PATH":        "/usr/bin:/bin",
		"DOCKER_HOST": "unix:///var/run/docker.sock",
		HelperFDsEnv:  "3,4",
	}

	seen := map[string]int{}
	for _, entry := range got {
		name, value, _ := strings.Cut(entry, "=")
		seen[name]++
		if expected, ok := want[name]; ok && value != expected {
			t.Errorf("ChildEnv() %s = %q, want %q", name, value, expected)
		}
	}

	for name := range want {
		if seen[name] != 1 {
			t.Errorf("ChildEnv() has %d entries for %s, want 1", seen[name], name)
		}
	}
}

func TestRequestTimeout(t *testing.T) {
	tests := []struct {
		seconds int
		want    time.Duration
	}{
		{seconds: 0, want: defaultTimeout},
		{seconds: -1, want: defaultTimeout},
		{seconds: 10, want: 10 * time.Second},
		{seconds: 3600, want: maxTimeout},
	}

	for _, tt := range tests {
		if got := requestTimeout(tt.seconds); got != tt.want {
			t.Errorf("requestTimeout(%d) = %s, want %s", tt.seconds, got, tt.want)
		}
	}
}

func startServer(t *testing.T, resolve ContainerResolver, netstat NamespaceNetstat) *Client {
	t.Helper()

	requestReader, requestWriter := io.Pipe()
	responseReader, responseWriter := io.Pipe()

	done := make(chan error, 1)
	go func() {
		done <- Serve(requestReader, responseWriter, resolve, netstat)
		responseWriter.Close()
	}()

	t.Cleanup(func() {
		requestWriter.Close()
		if err := <-done; err != nil {
			t.Errorf("Serve() error = %v", err)
		}
	})

	return NewClient(responseReader, requestWriter)
}

func TestClientNetstat(t *testing.T) {
	var resolvedID string
	var ranPID int

	resolve := func(ctx context.Context, containerID string) (int, error) {
		resolvedID = containerID
		if containerID == "missing" {
			return 0, errors.New("no such container")
		}
		return 4321, nil
	}

	netstat := func(ctx context.Context, pid int) (appjson.NetstatResult, error) {
		ranPID = pid
		return appjson.NetstatResult{Stdout: "tcp 0 0 0.0.0.0:5000 0.0.0.0:* LISTEN 1/python", ExitCode: 0}, nil
	}

	client := startServer(t, resolve, netstat)

	result, err := client.Netstat(context.Background(), container_types.InspectResponse{ID: "abc123"})
	if err != nil {
		t.Fatalf("Netstat() error = %v", err)
	}

	if resolvedID != "abc123" {
		t.Errorf("resolved container id = %q, want %q", resolvedID, "abc123")
	}

	if ranPID != 4321 {
		t.Errorf("netstat pid = %d, want %d", ranPID, 4321)
	}

	if !strings.Contains(result.Stdout, "0.0.0.0:5000") {
		t.Errorf("Netstat() stdout = %q, want it to contain the listening address", result.Stdout)
	}

	if _, err := client.Netstat(context.Background(), container_types.InspectResponse{ID: "missing"}); err == nil || err.Error() != "no such container" {
		t.Errorf("Netstat() error = %v, want %q", err, "no such container")
	}

	if _, err := client.Netstat(context.Background(), container_types.InspectResponse{}); err == nil || err.Error() != "missing container id" {
		t.Errorf("Netstat() error = %v, want %q", err, "missing container id")
	}
}

func TestClientNetstatSendsTimeout(t *testing.T) {
	var deadline time.Time
	resolve := func(ctx context.Context, containerID string) (int, error) {
		deadline, _ = ctx.Deadline()
		return 1, nil
	}

	netstat := func(ctx context.Context, pid int) (appjson.NetstatResult, error) {
		return appjson.NetstatResult{}, nil
	}

	client := startServer(t, resolve, netstat)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := client.Netstat(ctx, container_types.InspectResponse{ID: "abc123"}); err != nil {
		t.Fatalf("Netstat() error = %v", err)
	}

	remaining := time.Until(deadline)
	if remaining < 9*time.Second || remaining > 12*time.Second {
		t.Errorf("server deadline in %s, want about 10s", remaining)
	}
}
