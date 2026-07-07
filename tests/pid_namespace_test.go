//go:build linux

package tests

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestPIDIsolation verifies that a process inside the container sees PID 1.
// It runs /bin/sh -c 'echo $$' inside the container and expects "1".
func TestPIDIsolation(t *testing.T) {
	requireRootAndBinary(t)
	rootfs := requireRootfs(t)

	out, err := runContainer(rootfs, "/bin/sh", "-c", "echo $$")
	if err != nil {
		t.Fatalf("container run failed: %v", err)
	}

	got := strings.TrimSpace(out)
	if got != "1" {
		t.Errorf("expected PID 1 inside container, got %q", got)
	}
}

// TestUTSIsolation verifies the hostname is set to "container" inside the namespace.
func TestUTSIsolation(t *testing.T) {
	requireRootAndBinary(t)
	rootfs := requireRootfs(t)

	out, err := runContainer(rootfs, "/bin/hostname")
	if err != nil {
		t.Fatalf("container run failed: %v", err)
	}

	got := strings.TrimSpace(out)
	if got != "container" {
		t.Errorf("expected hostname 'container', got %q", got)
	}
}

// helpers ----------------------------------------------------------------

func requireRootAndBinary(t *testing.T) {
	t.Helper()
	if os.Getuid() != 0 {
		t.Skip("test requires root")
	}
	if _, err := exec.LookPath(containerBinary()); err != nil {
		t.Skipf("containerlite binary not found: %v", err)
	}
}
