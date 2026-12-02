// Package privsep splits the healthchecker into an unprivileged process that
// does all of the work and a root process that only lists the sockets of a
// container's network namespace on its behalf.
//
// When the healthchecker is started as root through sudo by another user, the
// root process re-executes the binary as that user and waits. The only thing
// it does for the child is resolve a container id to a process id through the
// docker api and run netstat in that process's network namespace.
package privsep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"strconv"
	"sync"
	"time"

	container_types "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"

	"docker-container-healthchecker/appjson"
)

// HelperFDsEnv is set in the environment of the unprivileged child process
const HelperFDsEnv = "DOCKER_CONTAINER_HEALTHCHECKER_HELPER_FDS"

const (
	defaultTimeout = 5 * time.Second
	maxTimeout     = 60 * time.Second
)

// Request asks the root process to list the sockets of a container
type Request struct {
	ContainerID    string `json:"container_id"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

// Response holds the result of a Request
type Response struct {
	Result appjson.NetstatResult `json:"result"`
	Error  string                `json:"error,omitempty"`
}

// User is the account the unprivileged child process runs as
type User struct {
	Uid      uint32
	Gid      uint32
	Groups   []uint32
	Username string
	HomeDir  string
}

// UserLookup returns the account for a numeric user id
type UserLookup func(uid string) (*User, error)

// InvokingUser returns the user that started the process through sudo, or nil
// when the process is not running as root on behalf of another user
func InvokingUser(euid int, getenv func(string) string, lookup UserLookup) (*User, error) {
	if euid != 0 {
		return nil, nil
	}

	sudoUID := getenv("SUDO_UID")
	if sudoUID == "" || sudoUID == "0" {
		return nil, nil
	}

	if _, err := strconv.ParseUint(sudoUID, 10, 32); err != nil {
		return nil, fmt.Errorf("invalid SUDO_UID %q", sudoUID)
	}

	u, err := lookup(sudoUID)
	if err != nil {
		return nil, fmt.Errorf("unable to look up user %s: %w", sudoUID, err)
	}

	if u.Uid == 0 {
		return nil, nil
	}

	return u, nil
}

// LookupUser returns the account for a numeric user id from the system user database
func LookupUser(uid string) (*User, error) {
	u, err := user.LookupId(uid)
	if err != nil {
		return nil, err
	}

	parsedUID, err := strconv.ParseUint(u.Uid, 10, 32)
	if err != nil {
		return nil, err
	}

	parsedGID, err := strconv.ParseUint(u.Gid, 10, 32)
	if err != nil {
		return nil, err
	}

	groupIDs, err := u.GroupIds()
	if err != nil {
		return nil, err
	}

	groups := []uint32{}
	for _, groupID := range groupIDs {
		parsed, err := strconv.ParseUint(groupID, 10, 32)
		if err != nil {
			return nil, err
		}
		groups = append(groups, uint32(parsed))
	}

	return &User{
		Uid:      uint32(parsedUID),
		Gid:      uint32(parsedGID),
		Groups:   groups,
		Username: u.Username,
		HomeDir:  u.HomeDir,
	}, nil
}

// ChildEnv returns the environment for the unprivileged child process
func ChildEnv(environ []string, u *User) []string {
	replaced := map[string]bool{
		"HOME":       true,
		"LOGNAME":    true,
		"USER":       true,
		HelperFDsEnv: true,
	}

	env := []string{}
	for _, entry := range environ {
		name := entry
		for i := 0; i < len(entry); i++ {
			if entry[i] == '=' {
				name = entry[:i]
				break
			}
		}

		if replaced[name] {
			continue
		}

		env = append(env, entry)
	}

	return append(env,
		"HOME="+u.HomeDir,
		"LOGNAME="+u.Username,
		"USER="+u.Username,
		HelperFDsEnv+"=3,4",
	)
}

// ContainerResolver returns the process id of a running container
type ContainerResolver func(ctx context.Context, containerID string) (int, error)

// NamespaceNetstat lists the sockets in the network namespace of a process id
type NamespaceNetstat func(ctx context.Context, pid int) (appjson.NetstatResult, error)

// DockerContainerResolver resolves a container through the docker api
func DockerContainerResolver(ctx context.Context, containerID string) (int, error) {
	cli, err := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return 0, err
	}
	defer cli.Close()

	inspect, err := cli.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
	if err != nil {
		return 0, err
	}

	if inspect.Container.State == nil || !inspect.Container.State.Running || inspect.Container.State.Pid <= 0 {
		return 0, errors.New("container state is not running")
	}

	return inspect.Container.State.Pid, nil
}

// Serve answers requests read from r until r is closed
func Serve(r io.Reader, w io.Writer, resolve ContainerResolver, netstat NamespaceNetstat) error {
	decoder := json.NewDecoder(r)
	encoder := json.NewEncoder(w)
	for {
		var request Request
		if err := decoder.Decode(&request); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}

		if err := encoder.Encode(handle(request, resolve, netstat)); err != nil {
			return err
		}
	}
}

func handle(request Request, resolve ContainerResolver, netstat NamespaceNetstat) Response {
	if request.ContainerID == "" {
		return Response{Error: "missing container id"}
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout(request.TimeoutSeconds))
	defer cancel()

	pid, err := resolve(ctx, request.ContainerID)
	if err != nil {
		return Response{Error: err.Error()}
	}

	result, err := netstat(ctx, pid)
	if err != nil {
		return Response{Error: err.Error()}
	}

	return Response{Result: result}
}

func requestTimeout(seconds int) time.Duration {
	if seconds <= 0 {
		return defaultTimeout
	}

	timeout := time.Duration(seconds) * time.Second
	if timeout > maxTimeout {
		return maxTimeout
	}

	return timeout
}

// Client sends requests to the root process, one at a time
type Client struct {
	mu      sync.Mutex
	encoder *json.Encoder
	decoder *json.Decoder
}

// NewClient returns a client that writes requests to w and reads responses from r
func NewClient(r io.Reader, w io.Writer) *Client {
	return &Client{
		encoder: json.NewEncoder(w),
		decoder: json.NewDecoder(r),
	}
}

// ClientFromEnv returns a client for the pipes passed down by the root process, if any
func ClientFromEnv() (*Client, bool) {
	if os.Getenv(HelperFDsEnv) != "3,4" {
		return nil, false
	}

	requests := os.NewFile(3, "healthchecker-requests")
	responses := os.NewFile(4, "healthchecker-responses")
	if requests == nil || responses == nil {
		return nil, false
	}

	return NewClient(responses, requests), true
}

// Netstat asks the root process to list the sockets of a container
func (c *Client) Netstat(ctx context.Context, container container_types.InspectResponse) (appjson.NetstatResult, error) {
	request := Request{ContainerID: container.ID}
	if deadline, ok := ctx.Deadline(); ok {
		request.TimeoutSeconds = int(time.Until(deadline).Seconds()) + 1
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.encoder.Encode(request); err != nil {
		return appjson.NetstatResult{}, fmt.Errorf("unable to send request: %w", err)
	}

	var response Response
	if err := c.decoder.Decode(&response); err != nil {
		return appjson.NetstatResult{}, fmt.Errorf("unable to read response: %w", err)
	}

	if response.Error != "" {
		return appjson.NetstatResult{}, errors.New(response.Error)
	}

	return response.Result, nil
}
