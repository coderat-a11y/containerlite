//go:build linux

package container

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/containerlite/internal/cgroup"
	"github.com/containerlite/internal/util"
)

// Config holds all parameters for a container run.
type Config struct {
	RootFS   string
	Command  string
	Args     []string
	Hostname string
	PIDsMax  int64
}

// Validate checks that all pre-conditions for running a container are met.
func (c *Config) Validate() error {
	if c.RootFS == "" {
		return fmt.Errorf("rootfs path is required")
	}
	info, err := os.Stat(c.RootFS)
	if err != nil {
		return util.Wrapf(err, "rootfs %q", c.RootFS)
	}
	if !info.IsDir() {
		return fmt.Errorf("rootfs %q is not a directory", c.RootFS)
	}
	if c.Command == "" {
		return fmt.Errorf("command is required")
	}
	if err := cgroup.CheckV2(); err != nil {
		return util.Wrap(err, "cgroups v2 required")
	}
	return nil
}

// Run creates and runs the container described by cfg.
func Run(cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	hostname := cfg.Hostname
	if hostname == "" {
		hostname = "container"
	}

	// Build child command: re-exec self with "child" sub-command so the
	// child process runs inside the new namespaces.
	child := exec.Command("/proc/self/exe", append([]string{"child",
		cfg.RootFS, cfg.Command}, cfg.Args...)...)
	child.Stdin = os.Stdin
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr
	child.Env = []string{
		"TERM=xterm",
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"CONTAINERLITE_HOSTNAME=" + hostname,
	}
	SetupSysProcAttr(child)

	if err := child.Start(); err != nil {
		return util.Wrap(err, "start child")
	}

	pid := child.Process.Pid

	// Setup cgroup after child starts (PID is now known).
	cg, err := cgroup.New(pid, cfg.PIDsMax)
	if err != nil {
		_ = child.Process.Kill()
		return util.Wrap(err, "setup cgroup")
	}

	cleanFns := []CleanupFunc{
		func() error { return cg.Cleanup() },
	}
	HandleSignals(cleanFns...)

	waitErr := child.Wait()
	RunCleanup(cleanFns...)
	return waitErr
}

// Child is the entrypoint for the re-exec'd child process running inside namespaces.
// argv: [rootfs, command, args...]
func Child(argv []string) error {
	if len(argv) < 2 {
		return fmt.Errorf("child: usage: child ROOTFS COMMAND [ARGS...]")
	}
	rootfs := argv[0]
	command := argv[1]
	args := argv[2:]

	hostname := os.Getenv("CONTAINERLITE_HOSTNAME")
	if hostname == "" {
		hostname = "container"
	}

	if err := SetHostname(hostname); err != nil {
		return util.Wrap(err, "set hostname")
	}

	if err := PivotRoot(rootfs); err != nil {
		return util.Wrap(err, "pivot_root")
	}

	if err := MountProc(); err != nil {
		return util.Wrap(err, "mount proc")
	}

	cmd := exec.Command(command, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return util.Wrap(err, "run command")
	}
	return nil
}
