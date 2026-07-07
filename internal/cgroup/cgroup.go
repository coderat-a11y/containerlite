//go:build linux

package cgroup

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/containerlite/internal/util"
)

const cgroupRoot = "/sys/fs/cgroup"

// Cgroup represents a cgroups v2 leaf for a single container.
type Cgroup struct {
	path string
}

// CheckV2 returns an error if cgroups v2 is not mounted at /sys/fs/cgroup.
func CheckV2() error {
	_, err := os.Stat(filepath.Join(cgroupRoot, "cgroup.controllers"))
	if err != nil {
		return fmt.Errorf("cgroups v2 not available at %s", cgroupRoot)
	}
	return nil
}

// New creates a new cgroup for the given pid and moves the process into it.
func New(pid int, pidsMax int64) (*Cgroup, error) {
	name := fmt.Sprintf("containerlite-%d", pid)
	path := filepath.Join(cgroupRoot, name)

	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, util.Wrap(err, "create cgroup dir")
	}

	cg := &Cgroup{path: path}

	if err := cg.addProcess(pid); err != nil {
		_ = cg.Cleanup()
		return nil, util.Wrap(err, "add process to cgroup")
	}

	if pidsMax > 0 {
		if err := SetPIDsMax(cg, pidsMax); err != nil {
			_ = cg.Cleanup()
			return nil, util.Wrap(err, "set pids.max")
		}
	}

	return cg, nil
}

// Path returns the cgroup filesystem path.
func (c *Cgroup) Path() string { return c.path }

// addProcess writes pid to cgroup.procs.
func (c *Cgroup) addProcess(pid int) error {
	procsFile := filepath.Join(c.path, "cgroup.procs")
	return writeFile(procsFile, strconv.Itoa(pid))
}

// Cleanup removes the cgroup directory (all processes must have exited first).
func (c *Cgroup) Cleanup() error {
	if err := os.Remove(c.path); err != nil && !os.IsNotExist(err) {
		return util.Wrap(err, "remove cgroup dir")
	}
	return nil
}

// writeFile writes content to path, creating if needed.
func writeFile(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprint(f, content)
	return err
}

// ReadFile reads a cgroup file relative to the cgroup path.
func (c *Cgroup) ReadFile(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(c.path, name))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteFile writes value to a cgroup file relative to the cgroup path.
func (c *Cgroup) WriteFile(name, value string) error {
	return writeFile(filepath.Join(c.path, name), value)
}
