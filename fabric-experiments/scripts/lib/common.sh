#!/bin/bash
# Shared settings and helpers for the revision experiments.
# Sourced by the other scripts; not run directly.

# ── Paths ─────────────────────────────────────────────────────────────────────
REV_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROJECT_ROOT="$(cd "$REV_DIR/.." && pwd)"                 # .../hyperledger-caliper-simulation
FABRIC_SAMPLES="${FABRIC_SAMPLES:-$HOME/fabric-samples}"
TEST_NETWORK="$FABRIC_SAMPLES/test-network"
RESULTS_ROOT="${RESULTS_ROOT:-$PROJECT_ROOT/revision-results}"
CHAINCODE_PATH="$PROJECT_ROOT/contracts/basic"

export PATH="$FABRIC_SAMPLES/bin:$PATH"

# docker compose v2 ("docker compose") or v1 ("docker-compose")
if docker compose version >/dev/null 2>&1; then
  DC="docker compose"
else
  DC="docker-compose"
fi

# Caliper CLI: local install first, then global
if [ -x "$PROJECT_ROOT/node_modules/.bin/caliper" ]; then
  CALIPER="$PROJECT_ROOT/node_modules/.bin/caliper"
else
  CALIPER="caliper"
fi

GREEN='\033[0;32m'; YELLOW='\033[1;33m'; RED='\033[0;31m'; NC='\033[0m'
log()  { echo -e "${GREEN}[$(date +%H:%M:%S)] $*${NC}"; }
warn() { echo -e "${YELLOW}[$(date +%H:%M:%S)] WARNING: $*${NC}"; }
die()  { echo -e "${RED}[$(date +%H:%M:%S)] ERROR: $*${NC}"; exit 1; }

now_ms() { perl -MTime::HiRes=time -e 'printf "%d\n", time*1000'; }

# ── Pre-flight checks ─────────────────────────────────────────────────────────
preflight() {
  for bin in docker perl node cryptogen configtxgen peer osnadmin; do
    command -v "$bin" >/dev/null 2>&1 || die "'$bin' not found (add ~/fabric-samples/bin to PATH)."
  done
  docker info >/dev/null 2>&1 || die "Docker Desktop is not running."
  [ -d "$CHAINCODE_PATH" ] || die "Chaincode not found at $CHAINCODE_PATH"
  local missing=""
  for h in orderer1.example.com orderer2.example.com orderer3.example.com orderer4.example.com \
           peer0.org1.example.com peer0.org2.example.com; do
    grep -q "$h" /etc/hosts || missing="$missing $h"
  done
  if [ -n "$missing" ]; then
    warn "/etc/hosts has no entry for:$missing"
    warn "Add them with:  echo '127.0.0.1$missing' | sudo tee -a /etc/hosts"
  fi
}

# ── Remove every network used in the experiments (ports overlap) ─────────────
teardown_all() {
  log "Tearing down all Fabric networks..."
  if [ -x "$TEST_NETWORK/network.sh" ]; then
    (cd "$TEST_NETWORK" && ./network.sh down >/dev/null 2>&1) || true
  fi
  (cd "$PROJECT_ROOT/raft3" && $DC -f docker-compose-raft3.yaml down -v >/dev/null 2>&1) || true
  (cd "$PROJECT_ROOT/bft4"  && $DC -f docker-compose-bft4.yaml  down -v >/dev/null 2>&1) || true
  # chaincode containers (CCaaS and peer-built) from earlier deployments
  docker rm -f ehr-cc-org1 ehr-cc-org2 >/dev/null 2>&1 || true
  local id
  for id in $(docker ps -aq --filter "name=dev-peer"); do docker rm -f "$id" >/dev/null 2>&1 || true; done
  for id in $(docker images -q --filter "reference=dev-peer*"); do docker rmi -f "$id" >/dev/null 2>&1 || true; done
  sleep 3
  if docker ps --format '{{.Names}}' | grep -qE 'orderer|peer0|couchdb'; then
    warn "Some Fabric containers are still running:"
    docker ps --format '  {{.Names}}  {{.Image}}'
  fi
}

# ── Record the exact software versions of the running network ────────────────
record_versions() {
  local out="$1"
  {
    echo "date_utc: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "host: $(uname -a)"
    echo "docker: $(docker version --format '{{.Server.Version}}' 2>/dev/null)"
    echo "docker_vm_cpus: $(docker info --format '{{.NCPU}}' 2>/dev/null)"
    echo "docker_vm_mem_bytes: $(docker info --format '{{.MemTotal}}' 2>/dev/null)"
    echo "node: $(node --version)"
    echo "caliper: $($CALIPER --version 2>/dev/null | head -1)"
    echo "chaincode_deployment: chaincode-as-a-service (image ehr-ccaas:1.0, node:18-alpine)"
    echo "containers:"
    docker ps --format '  {{.Names}}\t{{.Image}}' | sort
    echo "fabric_versions:"
    for c in $(docker ps --format '{{.Names}}' | grep -E '^orderer'); do
      echo "  $c: $(docker exec "$c" orderer version 2>/dev/null | grep -m1 'Version:' | awk '{print $2}')"
    done
    for c in $(docker ps --format '{{.Names}}' | grep -E '^peer0'); do
      echo "  $c: $(docker exec "$c" peer version 2>/dev/null | grep -m1 'Version:' | awk '{print $2}')"
    done
    echo "container_limits:"
    for c in $(docker ps --format '{{.Names}}' | grep -E 'orderer|peer0|couchdb|ehr-cc'); do
      echo "  $c: $(docker inspect -f 'mem={{.HostConfig.Memory}} nanocpus={{.HostConfig.NanoCpus}}' "$c")"
    done
  } > "$out"
}

# Fail early if a configuration does not run the Fabric release it claims.
check_fabric_version() {
  local expected="$1"          # e.g. 2.5 or 3.0
  local c v
  for c in $(docker ps --format '{{.Names}}' | grep -E '^orderer|^peer0'); do
    if [[ "$c" == orderer* ]]; then
      v=$(docker exec "$c" orderer version 2>/dev/null | grep -m1 'Version:' | awk '{print $2}')
    else
      v=$(docker exec "$c" peer version 2>/dev/null | grep -m1 'Version:' | awk '{print $2}')
    fi
    case "$v" in
      v$expected*|$expected*) ;;
      *) die "$c runs Fabric '$v' but this configuration needs $expected.x. See README, section 'Image versions'." ;;
    esac
  done
  log "All orderers and peers run Fabric $expected.x"
}
