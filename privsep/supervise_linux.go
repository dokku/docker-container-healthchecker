//go:build linux

package privsep

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"

	"docker-container-healthchecker/appjson"
)

// Supported reports whether the process can be split on this platform
func Supported() bool {
	return true
}

// checkDockerAccess returns an error when the user cannot reach a unix docker socket
func checkDockerAccess(dockerHost string, u *User) error {
	path, isUnix := DockerSocketPath(dockerHost)
	if !isUnix {
		return nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("unable to check access to the docker socket at %s: %w", path, err)
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("unable to check access to the docker socket at %s", path)
	}

	if !SocketAccessible(info.Mode(), stat.Uid, stat.Gid, u) {
		return fmt.Errorf("user %s cannot access the docker socket at %s; add the user to the socket's group (gid %d)", u.Username, path, stat.Gid)
	}

	return nil
}

// Supervise re-executes the binary with args as the given user and answers
// its requests until it exits, returning its exit code
func Supervise(args []string, u *User) int {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := checkDockerAccess(os.Getenv("DOCKER_HOST"), u); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		return 1
	}

	executable, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to locate executable: %s\n", err)
		return 1
	}

	requestReader, requestWriter, err := os.Pipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to create pipe: %s\n", err)
		return 1
	}
	defer requestReader.Close()

	responseReader, responseWriter, err := os.Pipe()
	if err != nil {
		requestWriter.Close()
		fmt.Fprintf(os.Stderr, "unable to create pipe: %s\n", err)
		return 1
	}
	defer responseWriter.Close()

	cmd := exec.Command(executable, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = ChildEnv(os.Environ(), u)
	cmd.ExtraFiles = []*os.File{requestWriter, responseReader}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Credential: &syscall.Credential{
			Uid:    u.Uid,
			Gid:    u.Gid,
			Groups: u.Groups,
		},
		Pdeathsig: syscall.SIGKILL,
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)

	if err := cmd.Start(); err != nil {
		requestWriter.Close()
		responseReader.Close()
		fmt.Fprintf(os.Stderr, "unable to start process as %s: %s\n", u.Username, err)
		return 1
	}

	requestWriter.Close()
	responseReader.Close()

	go func() {
		for sig := range signals {
			_ = cmd.Process.Signal(sig)
		}
	}()

	go func() {
		_ = Serve(requestReader, responseWriter, DockerContainerResolver, appjson.RunNetstat)
	}()

	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if code := exitErr.ExitCode(); code >= 0 {
				return code
			}
			return 1
		}

		fmt.Fprintf(os.Stderr, "error waiting for process: %s\n", err)
		return 1
	}

	return 0
}
