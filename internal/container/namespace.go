//go:build linux

package container

import (
	"os"
	"os/exec"
	"strconv"

	"golang.org/x/sys/unix"
)

// NamespaceFlags are the clone flags for PID, mount, and UTS namespaces.
const NamespaceFlags = unix.CLONE_NEWNS | unix.CLONE_NEWPID | unix.CLONE_NEWUTS | unix.CLONE_NEWIPC

// SetupSysProcAttr configures SysProcAttr with namespace flags.
func SetupSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &unix.SysProcAttr{
		Cloneflags: NamespaceFlags,
	}
}

// SetHostname sets the UTS hostname inside the namespace.
func SetHostname(hostname string) error {
	return unix.Sethostname([]byte(hostname))
}

// WriteIDMapping writes a uid/gid mapping file for user namespaces (unused here,
// kept for completeness).
func WriteIDMapping(pid int, mapFile string, mapping string) error {
	path := "/proc/" + strconv.Itoa(pid) + "/" + mapFile
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(mapping)
	return err
}
