#!/usr/bin/env bash
# create-rootfs.sh – builds a minimal Alpine-based rootfs using Docker export.
# Usage: ./scripts/create-rootfs.sh [TARGET_DIR]
#
# If Docker is unavailable, falls back to debootstrap (Debian/Ubuntu).
set -euo pipefail

TARGET="${1:-rootfs}"

if [[ -d "$TARGET" ]]; then
    echo "rootfs already exists at $TARGET – remove it first to recreate."
    exit 0
fi

if command -v docker &>/dev/null; then
    echo "Creating rootfs from Alpine via Docker..."
    CONTAINER_ID=$(docker create alpine:latest)
    mkdir -p "$TARGET"
    docker export "$CONTAINER_ID" | tar -xC "$TARGET"
    docker rm "$CONTAINER_ID"
    echo "Rootfs created at $TARGET"
    exit 0
fi

if command -v debootstrap &>/dev/null; then
    echo "Creating rootfs via debootstrap (Debian)..."
    sudo debootstrap --variant=minbase bookworm "$TARGET" \
        http://deb.debian.org/debian/
    echo "Rootfs created at $TARGET"
    exit 0
fi

echo "ERROR: neither docker nor debootstrap is available." >&2
echo "Install one of them or manually populate $TARGET with a Linux rootfs." >&2
exit 1
