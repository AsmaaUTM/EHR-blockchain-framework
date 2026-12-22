#!/bin/bash
# Samples per-container resource use with `docker stats` until killed.
# Usage: monitor.sh <output.csv>
# Columns: epoch_ms,container,cpu_pct,mem_usage,mem_pct,net_io,block_io
# Note: `docker stats --no-stream` itself takes about 1-2 s on Docker Desktop,
# so the real sampling interval is recorded by the timestamps, not assumed.

OUT="$1"
[ -n "$OUT" ] || { echo "usage: $0 <output.csv>"; exit 1; }
echo "epoch_ms,container,cpu_pct,mem_usage,mem_pct,net_io,block_io" > "$OUT"

trap 'exit 0' TERM INT
while true; do
  TS=$(perl -MTime::HiRes=time -e 'printf "%d", time*1000')
  docker stats --no-stream \
    --format '{{.Name}},{{.CPUPerc}},{{.MemUsage}},{{.MemPerc}},{{.NetIO}},{{.BlockIO}}' 2>/dev/null \
    | grep -E 'orderer|peer0|couchdb|dev-peer|ehr-cc' \
    | sed "s/^/${TS},/" >> "$OUT"
  sleep 0.5
done
