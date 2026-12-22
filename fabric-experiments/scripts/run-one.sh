#!/bin/bash
# Run ONE Caliper benchmark against the network that is currently up, and
# collect everything the reviewers asked for.
#
# Usage: run-one.sh <CONFIG_LABEL> <RUN_NO> <caliper-network.yaml> [benchconfig.yaml]
#
# Saves in revision-results/<CONFIG_LABEL>/run<RUN_NO>/ :
#   caliper.log            full Caliper output (summary tables, round times)
#   report.html            Caliper HTML report
#   txlogs/*.csv           per-transaction latency (for mean, SD, percentiles)
#   docker-stats.csv       per-container CPU / memory / network / disk samples
#   orderer-logs/*.log     orderer logs (view changes, leader elections)
#   ledger-size.txt        peer ledger size before and after the run
#   versions.txt           exact Fabric / Docker / Caliper versions and limits
#   configtx.yaml          channel configuration used (where available)
set -e
source "$(dirname "$0")/lib/common.sh"

LABEL="$1"; RUN="$2"; NETCFG="$3"
BENCH="${4:-$REV_DIR/caliper/caliper-benchmark-revision.yaml}"
[ -n "$LABEL" ] && [ -n "$RUN" ] && [ -f "$NETCFG" ] || die "usage: $0 <LABEL> <RUN_NO> <caliper-network.yaml> [benchconfig]"

OUT="$RESULTS_ROOT/$LABEL/run$RUN"
[ -e "$OUT/caliper.log" ] && die "$OUT already exists — use another run number or delete it."
mkdir -p "$OUT/txlogs" "$OUT/orderer-logs"

PEER=$(docker ps --format '{{.Names}}' | grep -m1 '^peer0.org1')
ledger_size() {
  docker exec "$PEER" sh -c 'du -sk /var/hyperledger/production/ledgersData 2>/dev/null | cut -f1' 2>/dev/null || echo "NA"
}

record_versions "$OUT/versions.txt"
cp "$NETCFG" "$OUT/caliper-network.yaml"
cp "$BENCH" "$OUT/benchconfig.yaml"
[ -f "$RESULTS_ROOT/.netcfg/last-configtx.yaml" ] && [[ "$LABEL" == E* || "$LABEL" == R* ]] && \
  cp "$RESULTS_ROOT/.netcfg/last-configtx.yaml" "$OUT/configtx.yaml"
echo "before_kb: $(ledger_size)" > "$OUT/ledger-size.txt"

log "[$LABEL run $RUN] starting resource monitor"
bash "$REV_DIR/lib/monitor.sh" "$OUT/docker-stats.csv" &
MON_PID=$!
trap 'kill $MON_PID 2>/dev/null || true' EXIT
sleep 3   # idle baseline samples before the benchmark starts

log "[$LABEL run $RUN] running Caliper (about 2-3 minutes)"
cd "$PROJECT_ROOT"
export TXLOG_DIR="$OUT/txlogs"
set +e
$CALIPER launch manager \
  --caliper-workspace ./ \
  --caliper-benchconfig "$BENCH" \
  --caliper-networkconfig "$NETCFG" \
  --caliper-report-path "$OUT/report.html" 2>&1 | tee "$OUT/caliper.log"
CAL_RC=${PIPESTATUS[0]}
set -e

sleep 3
kill $MON_PID 2>/dev/null || true
echo "after_kb: $(ledger_size)" >> "$OUT/ledger-size.txt"

for c in $(docker ps --format '{{.Names}}' | grep -E '^orderer'); do
  docker logs "$c" > "$OUT/orderer-logs/$c.log" 2>&1 || true
done

# quick sanity check
NTX=$(cat "$OUT"/txlogs/*.csv 2>/dev/null | grep -vc '^round' || true)
log "[$LABEL run $RUN] finished (Caliper exit code $CAL_RC, $NTX timed transactions)"
[ "$NTX" -ge 3000 ] || warn "Fewer timed transactions than expected (3,200). Check $OUT/caliper.log"
grep -qi "view change\|viewchange\|ViewChange" "$OUT"/orderer-logs/*.log 2>/dev/null && \
  log "[$LABEL run $RUN] orderer logs mention view changes — kept for the analysis"
exit 0
