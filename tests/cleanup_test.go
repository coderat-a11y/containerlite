//go:build linux

package tests

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoZombies verifies no zombie processes remain after container exit.
func TestNoZombies(t *testing.T) {
	requireRootAndBinary(t)
	rootfs := requireRootfs(t)

	_, err := runContainer(rootfs, "/bin/true")
	if err != nil {
		t.Fatalf("container run failed: %v", err)
	}

	// Check /proc for zombie processes owned by our PID.
	entries, _ := os.ReadDir("/proc")
	for _, e := range entries {
		statusPath := filepath.Join("/proc", e.Name(), "status")
		data, err := os.ReadFile(statusPath)
		if err != nil {
			continue
		}
		if strings.Contains(string(data), "State:\tZ") {
			t.Errorf("zombie process found: /proc/%s/status", e.Name())
		}
	}
}

// TestNoLeakedMounts verifies /proc/mounts does not contain leftover container mounts.
func TestNoLeakedMounts(t *testing.T) {
	requireRootAndBinary(t)
	rootfs := requireRootfs(t)

	absRootfs, err := filepath.Abs(rootfs)
	if err != nil {
		t.Fatalf("abs rootfs: %v", err)
	}

	_, err = runContainer(rootfs, "/bin/true")
	if err != nil {
		t.Fatalf("container run failed: %v", err)
	}

	mounts, err := os.ReadFile("/proc/mounts")
	if err != nil {
		t.Fatalf("read /proc/mounts: %v", err)
	}
	if strings.Contains(string(mounts), absRootfs) {
		t.Errorf("rootfs still appears in /proc/mounts after container exit")
	}
}

// helpers shared across test files ----------------------------------------

func containerBinary() string {
	if b := os.Getenv("CONTAINERLITE_BINARY"); b != "" {
		return b
	}
	return "./containerlite"
}

func requireRootfs(t *testing.T) string {
	t.Helper()
	rootfs := os.Getenv("CONTAINERLITE_ROOTFS")
	if rootfs == "" {
		rootfs = "./rootfs"
	}
	if _, err := os.Stat(rootfs); err != nil {
		t.Skipf("rootfs %q not found (set CONTAINERLITE_ROOTFS): %v", rootfs, err)
	}
	return rootfs
}

func runContainer(rootfs string, command string, args ...string) (string, error) {
	cmdArgs := append([]string{"run", rootfs, command}, args...)
	cmd := exec.Command(containerBinary(), cmdArgs...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	if err != nil {
		return buf.String(), fmt.Errorf("%w\noutput:\n%s", err, buf.String())
	}
	return buf.String(), nil
}
