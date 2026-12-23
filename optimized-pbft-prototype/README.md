# opbft — prototype of the two-level Optimized PBFT

This is a standalone prototype of the consensus protocol described in Section 3.2 of the manuscript. The same code also contains flat PBFT as the baseline, so both protocols are measured under identical conditions.

## What is implemented

**Level 1 (inside a group).** This is full PBFT:
- the leader sends PRE-PREPARE;
- the members exchange PREPARE and COMMIT messages all-to-all;
- the quorum is q = ⌈(|G| + f + 1)/2⌉;
- the q signature shares are aggregated into one certificate, which is verified once; on failure, each share is checked individually and invalid signers are recorded;
- view change with prepared certificates and NEW-VIEW re-proposals;
- checkpoints every 32 slots and state transfer for replicas that fall behind.

**Level 2 (among groups).** PBFT in which each group acts as one replica. A group sends a global message only after it has agreed on it internally; the message then carries the group's certificate:
- The coordinating group runs one agreement for the PRE-PREPARE. Its certificate also serves as the coordinator's PREPARE.
- Every other group runs one agreement for its PREPARE and one for its COMMIT.
- The coordinator runs one agreement for its COMMIT.
- Global quorum: Q = ⌈(g + F + 1)/2⌉.
- Once a leader holds Q commit certificates, it delivers the decision (the "final" message) to the members of its group.
- Every group places each cross-group batch in its own log at the position of its COMMIT step. COMMIT steps are proposed in global-slot order, so all groups execute the batches in the same order.
- After a view change, a new group leader announces itself to the other leaders, re-sends its group's certificates and resumes pending global steps.

**Local transactions** need Level 1 only.

**Message counts.** For a single transaction, the prototype sends exactly the number of messages given by Eq. (5) (flat PBFT, and a local transaction) and Eq. (6) (a cross-group transaction). `go test` checks this for n = 4 … 100.

**Faults that can be injected:**
- a crash of the leader of any group (or of the flat PBFT primary);
- a Byzantine leader that equivocates, i.e. sends two different batches to the two halves of its group.

**Built-in checks after every run:**
- all correct members of a group executed the same sequence (safety);
- all correct nodes executed the cross-group batches in the same order;
- no transaction was left unfinished.

## How it runs

The program is an execution-driven discrete-event simulation:
- The protocol code, the messages and the cryptography are real.
- The network (delay, jitter, bandwidth) and the clock are simulated.
- Each node is a single virtual processor. Every handler is timed while it runs, and that real CPU time (× `-cpuscale`) is charged to the node, so the cost of signing and verifying is measured, not assumed.
- `-msgcpu` adds a fixed cost per message sent or received (serialization, TLS, RPC); it is 0 by default.
- Both protocols place nodes in sites of k nodes. Delay inside a site is `-intra`; delay between sites is `-inter`.
- Clients send each request to all members of the home group (flat: all replicas). A transaction counts as committed when f + 1 members of its home group have executed it, which is the number of matching replies a PBFT client waits for.

## Build and test

Requires Go ≥ 1.22.

```
go build -o opbft .          # Ed25519 (standard library); default
go test ./...                # message counts = Eq. (5)/(6); fault tests
```

With BLS12-381 signatures (min-sig; aggregate verified with one FastAggregateVerify):

```
go get github.com/supranational/blst/bindings/go@v0.3.13
go build -tags blst -o opbft .
./opbft -scheme bls -count -n 25 -proto two -local 0      # quick check
```

## Examples

```
./opbft -proto flat -n 50 -rate 2000                     # flat PBFT, 50 nodes
./opbft -proto two  -n 50 -k 5 -rate 2000 -local 0.8     # two-level, 10 groups
./opbft -proto two  -n 20 -crashgroup 1 -crashat 4       # crash leader of group 1
./opbft -proto two  -n 20 -equivgroup 0                  # coordinator leader equivocates
./opbft -proto two  -n 100 -local 0 -count               # message count of one cross tx
```

Every run prints one JSON line containing:
- throughput and goodput, latency percentiles, protocol messages per transaction;
- per-node CPU and traffic;
- view changes and the stall after a fault;
- the results of the safety checks.

## Experiments

```
python3 experiments.py              # E1–E5, Ed25519
python3 experiments.py --scheme bls # same with BLS (blst build)
python3 analyze.py                  # tables (CSV) and figures
```

| Exp | What it varies |
|-----|----------------|
| E1 | n = 10–100, both protocols, 2,000 tx/s, 80 % local, WAN (1 ms in a site, 20 ms between sites) |
| E2 | share of local transactions (0–100 %), n = 50 |
| E3 | inter-site delay 1 / 20 / 50 ms, n = 50 |
| E4 | offered load 1,000–12,000 tx/s with 20 µs per message, n = 50 |
| E5 | leader crash and equivocating leader, n = 20 and 50, 5 seeds |

## Limits

- This is a protocol prototype, not a Fabric ordering service. It does not execute chaincode or write blocks.
- The network is simulated: there is no packet loss, and links are reliable apart from crashed nodes.
- The stable-checkpoint proof in VIEW-CHANGE messages is counted in the message size but not verified.
- Group membership is static; reconfiguration and reputation-based leader choice are not implemented.
