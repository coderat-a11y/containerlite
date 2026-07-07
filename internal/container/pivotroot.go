//go:build linux

package container

import (
	"os"
	"path/filepath"

	"github.com/containerlite/internal/util"
	"golang.org/x/sys/unix"
)

const oldRootDir = "/.old_root"

// PivotRoot switches the root filesystem to newRoot using pivot_root(2).
// Steps per man page and runc reference implementation:
//  1. Make mount propagation private so mounts don't leak.
//  2. Bind-mount newRoot onto itself (required by pivot_root).
//  3. Create <newRoot>/.old_root.
//  4. Call pivot_root.
//  5. chdir("/").
//  6. Unmount old root (lazy).
//  7. Remove old root dir.
func PivotRoot(newRoot string) error {
	// 1. Make the entire mount tree private.
	if err := unix.Mount("", "/", "", unix.MS_PRIVATE|unix.MS_REC, ""); err != nil {
		return util.Wrap(err, "make mounts private")
	}

	// 2. Bind-mount newRoot to itself.
	if err := unix.Mount(newRoot, newRoot, "", unix.MS_BIND|unix.MS_REC, ""); err != nil {
		return util.Wrap(err, "bind mount rootfs")
	}

	// 3. Create put_old directory inside the new root.
	putOld := filepath.Join(newRoot, oldRootDir)
	if err := os.MkdirAll(putOld, 0700); err != nil {
		return util.Wrap(err, "create old_root dir")
	}

	// 4. pivot_root(new_root, put_old).
	if err := unix.PivotRoot(newRoot, putOld); err != nil {
		return util.Wrap(err, "pivot_root")
	}

	// 5. chdir to new /.
	if err := unix.Chdir("/"); err != nil {
		return util.Wrap(err, "chdir /")
	}

	// 6. Unmount old root (lazy detach so busy mounts don't block).
	if err := unix.Unmount(oldRootDir, unix.MNT_DETACH); err != nil {
		return util.Wrap(err, "unmount old root")
	}

	// 7. Remove the now-empty old_root directory.
	if err := os.Remove(oldRootDir); err != nil {
		return util.Wrap(err, "remove old_root dir")
	}

	return nil
}
