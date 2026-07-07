//go:build linux

package container

import (
	"os"
	"os/signal"

	"golang.org/x/sys/unix"
)

// CleanupFunc is a function to call during cleanup.
type CleanupFunc func() error

// HandleSignals registers a handler for SIGINT/SIGTERM that runs cleanFns and exits.
func HandleSignals(cleanFns ...CleanupFunc) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, unix.SIGINT, unix.SIGTERM)
	go func() {
		<-ch
		RunCleanup(cleanFns...)
		os.Exit(1)
	}()
}

// RunCleanup executes all cleanup functions, ignoring errors (best-effort).
func RunCleanup(fns ...CleanupFunc) {
	for i := len(fns) - 1; i >= 0; i-- {
		_ = fns[i]()
	}
}
