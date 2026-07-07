//go:build linux

package benchmark

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Result holds metrics for one container run.
type Result struct {
	RunNumber  int
	LatencyMs  float64
	RSSKiB     int64
	ProcCount  int
}

// Run executes containerlite n times and returns results.
func Run(binary, rootfs, command string, n int) ([]Result, error) {
	results := make([]Result, 0, n)
	for i := 1; i <= n; i++ {
		r, err := runOnce(binary, rootfs, command, i)
		if err != nil {
			return results, fmt.Errorf("run %d: %w", i, err)
		}
		results = append(results, r)
	}
	return results, nil
}

func runOnce(binary, rootfs, command string, n int) (Result, error) {
	start := time.Now()
	cmd := exec.Command(binary, "run", rootfs, command)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	err := cmd.Run()
	elapsed := time.Since(start)

	r := Result{
		RunNumber: n,
		LatencyMs: float64(elapsed.Milliseconds()),
	}

	if cmd.Process != nil {
		r.RSSKiB = readRSS(cmd.Process.Pid)
		r.ProcCount = countProcs(cmd.Process.Pid)
	}

	// Exit code != 0 is tolerable for benchmarking purposes.
	_ = err
	return r, nil
}

// WriteCSV writes benchmark results as CSV to w.
func WriteCSV(w io.Writer, results []Result) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"run", "latency_ms", "rss_kib", "proc_count"}); err != nil {
		return err
	}
	for _, r := range results {
		row := []string{
			strconv.Itoa(r.RunNumber),
			strconv.FormatFloat(r.LatencyMs, 'f', 2, 64),
			strconv.FormatInt(r.RSSKiB, 10),
			strconv.Itoa(r.ProcCount),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// readRSS reads VmRSS from /proc/<pid>/status in KiB.
func readRSS(pid int) int64 {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				v, _ := strconv.ParseInt(fields[1], 10, 64)
				return v
			}
		}
	}
	return 0
}

// countProcs counts entries in /proc/<pid>/task.
func countProcs(pid int) int {
	entries, err := os.ReadDir(fmt.Sprintf("/proc/%d/task", pid))
	if err != nil {
		return 0
	}
	return len(entries)
}
