#!/usr/bin/env bash
# benchmark.sh – runs the built-in bench subcommand and saves CSV output.
# Usage: sudo ./scripts/benchmark.sh [ROOTFS] [COMMAND] [RUNS] [OUTPUT_CSV]
set -euo pipefail

BINARY="${CONTAINERLITE_BINARY:-./containerlite}"
ROOTFS="${1:-rootfs}"
COMMAND="${2:-/bin/true}"
RUNS="${3:-10}"
OUTPUT="${4:-benchmark_results.csv}"

if [[ $EUID -ne 0 ]]; then
    echo "WARNING: benchmarks likely require root for namespace creation." >&2
fi

if [[ ! -d "$ROOTFS" ]]; then
    echo "ERROR: rootfs '$ROOTFS' not found. Run scripts/create-rootfs.sh first." >&2
    exit 1
fi

if [[ ! -x "$BINARY" ]]; then
    echo "ERROR: binary '$BINARY' not found. Run 'make build' first." >&2
    exit 1
fi

echo "Benchmarking $RUNS runs of '$COMMAND' in '$ROOTFS'..."
"$BINARY" bench "$ROOTFS" "$COMMAND" "$RUNS" >"$OUTPUT"
echo "Results saved to $OUTPUT"
cat "$OUTPUT"
