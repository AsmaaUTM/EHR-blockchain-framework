# Scalable Blockchain Framework for EHR Management

**Optimized PBFT and hybrid off-chain storage on Hyperledger Fabric: data and code**

This repository holds the code, scripts and raw results for the article:

> A. S. A. Al-Doubaee and N. H. Hassan, "Scalable Blockchain Framework for Electronic Health Record Management Using Optimized PBFT and Hybrid Off-Chain Storage," *Journal of Cloud Computing*, revised version, 2026.

The framework has two parts:

1. **Hybrid off-chain storage.** Encrypted health records are kept off-chain. Only a fixed-size metadata record with a SHA-256 hash is anchored on-chain.
2. **Optimized PBFT consensus.** Nodes are split into groups. Local transactions are agreed inside one group, and cross-group transactions are agreed among the groups. Group decisions travel as aggregated BLS certificates.

---

## Main results

| What was measured | Result |
|---|---|
| On-chain cost of realistic records (6,116 Synthea records) | Unchanged by record size; off-chain path adds a median of 4.9 ms per record |
| Largest factor in Fabric latency | The state database (26-fold), not the consensus protocol |
| SmartBFT vs Raft | SmartBFT faster with large blocks, slower with small blocks |
| Leader-orderer crash on Fabric | Raft and SmartBFT both recovered (pauses of about 10 s and 36 s with default settings) |
| Optimized PBFT prototype, message count | Exactly equal to Eqs. (5) and (6) for n = 4 to 100 |
| Prototype vs flat PBFT, n = 100 | 12× fewer messages per transaction (32 vs 398) |
| Prototype vs flat PBFT, n = 50, saturation | 12,000 tx/s carried; flat PBFT saturated at about 5,750 tx/s |
| Prototype under faults | Recovered from a crashed or equivocating leader in about 1 s, no safety violation |

All 32 Fabric benchmark runs completed with zero failed transactions.

---

## Repository structure

```
.
├── fabric-experiments/
│   ├── chaincode/          EHR chaincode (Node.js), deployed as chaincode-as-a-service
│   ├── caliper/            Caliper workload modules and benchmark settings
│   ├── scripts/            benchmark driver (run-all.sh, run-one.sh, monitor.sh, lib/common.sh)
│   ├── results/            every Caliper run of the eight configurations
│   │   ├── C, C-synthea, D, Dc, R4, E, Rs, Es/run*/
│   │   │       report.html, caliper.log, txlogs/ (per-transaction timings),
│   │   │       docker-stats.csv, orderer-logs/, benchconfig.yaml,
│   │   │       caliper-network.yaml, versions.txt, ledger-size.txt
│   │   ├── runs.csv        one row per run and round
│   │   ├── configs.csv     mean, SD, CV and 95% CI per configuration and round
│   │   └── summary.md      means and standard deviations
│   └── fault-injection/    leader-crash runs for Raft (R4-fault) and SmartBFT (E-fault)
├── synthea-workload/       record manifest, off-chain store/retrieve timings, summary
├── bls-benchmark/          BLS12-381 vs ECDSA P-256 signing and verification costs
├── message-count-simulation/
│                           simulation of Eqs. (5)-(6) and its complete output
└── optimized-pbft-prototype/
                            Go prototype (two-level Optimized PBFT + flat PBFT),
                            tests, experiment scripts, raw results (E1-E5), figures
```

### Map to the paper

| Folder | Paper section |
|---|---|
| `fabric-experiments/chaincode`, `fabric-experiments/caliper` | 3.1, 4.2, 4.4 |
| `fabric-experiments/scripts`, `fabric-experiments/results` | 4.1–4.4, 5.1–5.2, Table 4, Supplementary Table S1 and Fig. S1 |
| `fabric-experiments/fault-injection` | 4.5, 5.3, Table 6 |
| `synthea-workload` | 4.6, 5.4, Table 7 |
| `optimized-pbft-prototype` | 4.7, 5.5, Supplementary S3–S4 |
| `message-count-simulation` | 3.2.1, 5.5, Table 8, Supplementary S5 |
| `bls-benchmark` | 4.8, 5.6, Fig. 8 |

### Fabric configurations

Block size is given as MaxMessageCount / PreferredMaxBytes (Table 4 of the paper).

| Config | Ordering service | Fabric | Block size | State DB | Workload | Runs |
|---|---|---|---|---|---|---|
| C | 1 Raft orderer | 2.5.16 | 10 tx / 512 KB | CouchDB | Synthetic | 3 |
| Dc | 3 Raft orderers | 2.5.16 | 10 tx / 512 KB | CouchDB | Synthetic | 3 |
| D | 3 Raft orderers | 2.5.16 | 10 tx / 512 KB | LevelDB | Synthetic | 3 |
| Rs | 4 Raft orderers | 3.0.0 | 10 tx / 512 KB | CouchDB | Synthetic | 5 |
| R4 | 4 Raft orderers | 3.0.0 | 500 tx / 2 MB | CouchDB | Synthetic | 5 |
| Es | 4 SmartBFT orderers | 3.0.0 | 10 tx / 512 KB | CouchDB | Synthetic | 5 |
| E | 4 SmartBFT orderers | 3.0.0 | 500 tx / 2 MB | CouchDB | Synthetic | 5 |
| C-synthea | 1 Raft orderer | 2.5.16 | 10 tx / 512 KB | CouchDB | Synthea records | 3 |

The exact settings of each run are in its `benchconfig.yaml`, `caliper-network.yaml` and `versions.txt`.

---

## Quick start

### 1. Message-count simulation (Python 3)

```bash
cd message-count-simulation
python3 message_count_sim.py            # k = 5, n = 4..100; writes message_counts.csv
python3 message_count_sim.py 5 4 1000   # [k] [n_min] [n_max]
```

### 2. Optimized PBFT prototype (Go 1.22 or later)

```bash
cd optimized-pbft-prototype
go test ./...                               # message counts = Eqs. (5)-(6); fault tests
go build -o opbft .

./opbft -proto two  -n 50 -rate 2000        # Optimized PBFT (two-level)
./opbft -proto flat -n 50 -rate 2000        # flat PBFT baseline
./opbft -proto two  -n 20 -crashgroup 1 -viewtimeout 1000   # leader crash
./opbft -proto two  -n 20 -equivgroup 0     # equivocating (Byzantine) leader
```

Each run prints one JSON line with throughput, latency percentiles, messages per transaction, per-node load and the safety-check results.

To rerun all prototype experiments and redraw the figures:

```bash
python3 experiments.py      # E1-E5, writes results/
python3 analyze.py          # writes analysis/ (CSV tables, PDF/PNG figures)
```

To use BLS12-381 signatures instead of Ed25519:

```bash
go get github.com/supranational/blst/bindings/go@v0.3.13
go build -tags blst -o opbft .
./opbft -scheme bls -proto two -n 25
```

See [`optimized-pbft-prototype/README.md`](optimized-pbft-prototype/README.md) for all options and the design of the prototype.

### 3. Fabric benchmarks

Requirements: Docker, Hyperledger Fabric 2.5.16 and 3.0.0 test networks, Hyperledger Caliper 0.6.0, Node.js.

```bash
cd fabric-experiments/scripts
./run-all.sh                 # default plan, 3 runs per configuration
./run-all.sh E R4            # only these configurations
RUNS=5 ./run-all.sh E        # 5 runs of E
./run-one.sh <CONFIG_LABEL> <RUN_NO> <caliper-network.yaml> [benchconfig.yaml]
```

`run-all.sh` builds a fresh network for every run and skips runs that are already finished, so it can be stopped and restarted. Paths to the Fabric networks and Caliper workspace are set in `lib/common.sh`; adjust them to your machine.

The chaincode in `fabric-experiments/chaincode` is deployed as an external service (chaincode-as-a-service); the Caliper workload modules and benchmark settings are in `fabric-experiments/caliper`. The endorsement policy is the channel default, `MAJORITY Endorsement`.

---

## Notes

- **No real patient data.** All health records are synthetic, generated with [Synthea](https://github.com/synthetichealth/synthea).
- **No keys.** The network configuration files contain local file paths from the test machine. The cryptographic material of the Fabric test networks is not included; each run regenerates it.
- **Prototype scope.** The Optimized PBFT prototype runs the real protocol and cryptography on a simulated network. It is not a Fabric ordering service; integration into Fabric is future work.

---

## How to cite

If you use this code or data, please cite the article above. A machine-readable citation is in [`CITATION.cff`](CITATION.cff).

## License

- Code: [MIT License](LICENSE)
- Data and results: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

## Contact

Asmaa Sheikhan Abdulrahman Al-Doubaee, Universiti Teknologi Malaysia.
