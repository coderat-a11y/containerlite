# ContainerLite

A minimal container runtime for Linux, implementing PID, mount, and UTS namespace isolation, cgroups v2 resource limits, and `pivot_root`-based filesystem isolation. Conceptually a tiny subset of `runc`.

---

## Requirements

- Linux kernel ≥ 5.10 (cgroups v2 unified hierarchy)
- Go 1.21+
- Root privileges at runtime

---

## Build

```bash
make build
# produces: ./containerlite
```

---

## Create a Rootfs

Using Docker (recommended):

```bash
make rootfs
# or manually:
bash scripts/create-rootfs.sh rootfs
```

Using debootstrap (no Docker):

```bash
sudo debootstrap --variant=minbase bookworm rootfs http://deb.debian.org/debian/
```

---

## Usage

```bash
# Run a shell
sudo ./containerlite run rootfs /bin/sh

# Run a command with arguments
sudo ./containerlite run rootfs /bin/echo hello

# Run hostname (will print "container")
sudo ./containerlite run rootfs /bin/hostname
```

---

## Benchmark

```bash
make bench
# or manually:
sudo bash scripts/benchmark.sh rootfs /bin/true 10
# Output saved to benchmark_results.csv
```

CSV columns: `run, latency_ms, rss_kib, proc_count`

---

## Tests

```bash
make test
# or manually:
sudo CONTAINERLITE_BINARY=./containerlite \
     CONTAINERLITE_ROOTFS=./rootfs \
     go test -v ./tests/...
```

Tests verify: PID isolation, UTS isolation, mount isolation, /proc availability, cgroup cleanup, no zombie processes, no leaked mounts.

---

## How It Works

1. **Parent** forks a child with `CLONE_NEWNS | CLONE_NEWPID | CLONE_NEWUTS | CLONE_NEWIPC`.
2. **Parent** creates a cgroup at `/sys/fs/cgroup/containerlite-<pid>`, writes the child PID, and sets `pids.max`.
3. **Child** (re-exec of `/proc/self/exe child`) sets the hostname, calls `pivot_root` to swap the filesystem root, mounts `/proc`, then execs the user command.
4. On exit or signal the parent removes the cgroup directory.

---

## Known Limitations

- No network namespace (`CLONE_NEWNET`) — containers share the host network.
- No user namespace (`CLONE_NEWUSER`) — root inside is root outside.
- No image pull or layer support — requires a pre-built rootfs directory.
- No resource accounting beyond `pids.max` (memory limit optional, not enforced by default).
- Single-host only; no daemon or API surface.
