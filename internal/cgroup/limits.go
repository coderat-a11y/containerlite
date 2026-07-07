//go:build linux

package cgroup

import (
	"fmt"
)

// SetPIDsMax writes to pids.max; use -1 for unlimited ("max").
func SetPIDsMax(cg *Cgroup, max int64) error {
	val := "max"
	if max >= 0 {
		val = fmt.Sprintf("%d", max)
	}
	return cg.WriteFile("pids.max", val)
}

// SetMemoryMax writes to memory.max in bytes; use -1 for unlimited.
func SetMemoryMax(cg *Cgroup, bytes int64) error {
	val := "max"
	if bytes >= 0 {
		val = fmt.Sprintf("%d", bytes)
	}
	return cg.WriteFile("memory.max", val)
}
