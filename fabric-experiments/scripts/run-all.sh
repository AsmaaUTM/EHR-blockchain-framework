#!/bin/bash
# Runs the revision experiments unattended. Each run starts from a freshly
# built network, so every run of every configuration follows the same protocol.
#
# Usage:
#   ./run-all.sh                 # default plan: E R4 C D Es, 3 runs each
#   ./run-all.sh E R4            # only these configurations
#   RUNS=5 ./run-all.sh E        # 5 runs of E
#
# Configurations:
#   C   1 Raft orderer, Fabric 2.5 (fabric-samples test-network)        — thesis C
#   D   3 Raft orderers, Fabric 2.5 (raft3/)                            — thesis D
#   E   4 SmartBFT orderers, Fabric 3.0, blocks 500 tx / 2 MB (bft4/)   — thesis E
#   R4  4 Raft orderers,     Fabric 3.0, blocks 500 tx / 2 MB (bft4/)   — NEW control
#   Es  4 SmartBFT orderers, Fabric 3.0, blocks 10 tx / 512 KB (bft4/)  — NEW control
#
# Already finished runs are skipped, so you can stop (Ctrl+C) and start again.
source "$(dirname "$0")/lib/common.sh"

RUNS="${RUNS:-3}"
CONFIGS=("$@")
[ ${#CONFIGS[@]} -eq 0 ] && CONFIGS=(E R4 C D Es)

preflight
mkdir -p "$RESULTS_ROOT"
MASTER_LOG="$RESULTS_ROOT/run-all-$(date +%Y%m%d-%H%M%S).log"
exec > >(tee -a "$MASTER_LOG") 2>&1

setup_config() {
  case "$1" in
    C)  bash "$REV_DIR/setup/setup-config-c.sh" && NETCFG="$RESULTS_ROOT/.netcfg/caliper-network-C.yaml" ;;
    D)  bash "$REV_DIR/setup/setup-config-d.sh" && NETCFG="$RESULTS_ROOT/.netcfg/caliper-network-D.yaml" ;;
    E)  bash "$REV_DIR/setup/setup-fabric3.sh" bft  large && NETCFG="$RESULTS_ROOT/.netcfg/caliper-network-fabric3.yaml" ;;
    R4) bash "$REV_DIR/setup/setup-fabric3.sh" raft large && NETCFG="$RESULTS_ROOT/.netcfg/caliper-network-fabric3.yaml" ;;
    Es) bash "$REV_DIR/setup/setup-fabric3.sh" bft  small && NETCFG="$RESULTS_ROOT/.netcfg/caliper-network-fabric3.yaml" ;;
    Rs) bash "$REV_DIR/setup/setup-fabric3.sh" raft small && NETCFG="$RESULTS_ROOT/.netcfg/caliper-network-fabric3.yaml" ;;
    Dc) D_COUCHDB=1 bash "$REV_DIR/setup/setup-config-d.sh" && NETCFG="$RESULTS_ROOT/.netcfg/caliper-network-D.yaml" ;;
    *)  die "unknown configuration '$1'" ;;
  esac
}

START=$(date +%s)
for cfg in "${CONFIGS[@]}"; do
  for run in $(seq 1 "$RUNS"); do
    if [ -f "$RESULTS_ROOT/$cfg/run$run/caliper.log" ]; then
      log "Skipping $cfg run $run (already done)"
      continue
    fi
    log "════════ $cfg — run $run of $RUNS ════════"
    teardown_all
    if ! setup_config "$cfg"; then
      warn "Setup of $cfg failed. Retrying once from a clean state..."
      teardown_all
      setup_config "$cfg" || { warn "Setup of $cfg failed twice — skipping this configuration."; break; }
    fi
    log "Letting the network settle for 30 s..."
    sleep 30
    bash "$REV_DIR/run-one.sh" "$cfg" "$run" "$NETCFG" || warn "$cfg run $run reported an error"
  done
done
teardown_all
log "All done in $(( ($(date +%s) - START) / 60 )) minutes. Results: $RESULTS_ROOT"
log "Next: python3 $REV_DIR/analysis/analyze.py $RESULTS_ROOT"
