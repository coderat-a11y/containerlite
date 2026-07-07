//go:build linux

package container

import (
	"github.com/containerlite/internal/util"
	"golang.org/x/sys/unix"
)

// MountProc mounts procfs at /proc inside the container.
func MountProc() error {
	if err := unix.Mount("proc", "/proc", "proc", 0, ""); err != nil {
		return util.Wrap(err, "mount proc")
	}
	return nil
}

// UnmountProc lazily unmounts /proc.
func UnmountProc() error {
	if err := unix.Unmount("/proc", unix.MNT_DETACH); err != nil {
		return util.Wrap(err, "unmount proc")
	}
	return nil
}
