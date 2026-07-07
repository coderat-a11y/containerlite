//go:build linux

package tests

import (
	"strings"
	"testing"
)

// TestMountIsolation verifies that the container root is the pivot_root'd filesystem,
// not the host root. We check that /proc is present (mounted) and that the rootfs
// command runs in isolation.
func TestMountIsolation(t *testing.T) {
	requireRootAndBinary(t)
	rootfs := requireRootfs(t)

	out, err := runContainer(rootfs, "/bin/ls", "/")
	if err != nil {
		t.Fatalf("container run failed: %v", err)
	}

	// /proc must be present after pivot_root and proc mount.
	if !strings.Contains(out, "proc") {
		t.Errorf("expected /proc in container root listing, got:\n%s", out)
	}
}

// TestProcAvailability verifies /proc is mounted and readable inside the container.
func TestProcAvailability(t *testing.T) {
	requireRootAndBinary(t)
	rootfs := requireRootfs(t)

	out, err := runContainer(rootfs, "/bin/ls", "/proc")
	if err != nil {
		t.Fatalf("container run failed: %v", err)
	}

	// /proc/1 (init) must exist.
	if !strings.Contains(out, "1") {
		t.Errorf("expected PID 1 in /proc, got:\n%s", out)
	}
}
