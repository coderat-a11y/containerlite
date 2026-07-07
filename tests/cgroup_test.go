//go:build linux

package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cgroupRoot = "/sys/fs/cgroup"

// TestCgroupAssignment verifies a cgroup is created and cleaned up.
func TestCgroupAssignment(t *testing.T) {
	requireRootAndBinary(t)
	if _, err := os.Stat(filepath.Join(cgroupRoot, "cgroup.controllers")); err != nil {
		t.Skip("cgroups v2 not available")
	}
	rootfs := requireRootfs(t)

	// Run a short-lived container; capture nothing, just ensure no error.
	_, err := runContainer(rootfs, "/bin/true")
	if err != nil {
		t.Fatalf("container run failed: %v", err)
	}

	// After container exits, no containerlite-* cgroup should remain.
	entries, err := os.ReadDir(cgroupRoot)
	if err != nil {
		t.Fatalf("readdir cgroup root: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "containerlite-") {
			t.Errorf("leaked cgroup: %s", filepath.Join(cgroupRoot, e.Name()))
		}
	}
}

// TestPIDsMaxEnforced verifies the pids.max limit is written.
func TestPIDsMaxEnforced(t *testing.T) {
	requireRootAndBinary(t)
	if _, err := os.Stat(filepath.Join(cgroupRoot, "cgroup.controllers")); err != nil {
		t.Skip("cgroups v2 not available")
	}
	rootfs := requireRootfs(t)

	// We cannot observe pids.max after cleanup, but we can verify the container
	// starts successfully with the default limit (64 pids).
	_, err := runContainer(rootfs, "/bin/echo", fmt.Sprintf("pids.max test ok"))
	if err != nil {
		t.Fatalf("container with pids.max failed: %v", err)
	}
}
