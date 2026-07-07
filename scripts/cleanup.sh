#!/usr/bin/env bash
# cleanup.sh – force-removes any leaked containerlite cgroups and mounts.
# Run as root if the runtime crashed without cleaning up.
set -euo pipefail

CGROUP_ROOT="/sys/fs/cgroup"

echo "==> Cleaning up leaked cgroups..."
for d in "$CGROUP_ROOT"/containerlite-*; do
    [[ -d "$d" ]] || continue
    # Move any lingering pids to root cgroup before removal.
    while IFS= read -r pid; do
        echo "$pid" > "$CGROUP_ROOT/cgroup.procs" 2>/dev/null || true
    done < "$d/cgroup.procs" 2>/dev/null || true
    rmdir "$d" && echo "  removed $d" || echo "  failed to remove $d (may already be gone)"
done

echo "==> Cleaning up leaked bind mounts..."
# Find mounts whose source path contains "containerlite" or is from /tmp/containerlite*.
grep containerlite /proc/mounts | awk '{print $2}' | while read -r mnt; do
    umount -l "$mnt" 2>/dev/null && echo "  unmounted $mnt" || true
done

echo "==> Done."
