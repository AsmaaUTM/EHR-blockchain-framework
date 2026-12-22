#!/usr/bin/env python3
"""Runs the prototype experiments and appends one JSON line per run to
results/<experiment>.jsonl. Already completed runs are skipped, so the
script can be stopped and restarted.

  python3 experiments.py [EXPERIMENT ...] [--jobs 2] [--scheme ed25519|bls]

Experiments
  E1 scale     n = 10..100, flat vs two-level, 2,000 tx/s, WAN, 80% local
  E2 local     share of local transactions 0..100%, n = 50
  E3 network   LAN vs WAN (inter-site delay 1 / 20 / 50 ms), n = 50
  E4 sat       offered load sweep with 20 us per-message cost, n = 50
  E5 faults    leader crash and equivocating leader, n = 20 and 50
"""
import argparse, json, os, subprocess, sys
from concurrent.futures import ThreadPoolExecutor

HERE = os.path.dirname(os.path.abspath(__file__))
BIN = os.path.join(HERE, "opbft")
SEEDS = [1, 2, 3]

def runs(exp):
    common = dict(k=5, batch=50, window=16, intra=1, inter=20, viewtimeout=1000)
    out = []
    if exp == "E1":
        for n in [10, 25, 50, 75, 100]:
            for p in ["flat", "two"]:
                for s in SEEDS:
                    out.append(dict(common, proto=p, n=n, rate=2000, local=0.8, dur=5, warmup=1, drain=4, seed=s))
    if exp == "E2":
        for l in [0, 0.25, 0.5, 0.8, 0.95, 1.0]:
            for s in SEEDS:
                out.append(dict(common, proto="two", n=50, rate=2000, local=l, dur=5, warmup=1, drain=4, seed=s))
        for s in SEEDS:
            out.append(dict(common, proto="flat", n=50, rate=2000, local=1, dur=5, warmup=1, drain=4, seed=s))
    if exp == "E3":
        for inter in [1, 20, 50]:
            for p in ["flat", "two"]:
                for s in SEEDS:
                    out.append(dict(common, proto=p, n=50, rate=2000, local=0.8, dur=5, warmup=1, drain=4, seed=s, inter=inter))
    if exp == "E4":
        for r in [1000, 2000, 4000, 6000, 8000, 12000]:
            for p in ["flat", "two"]:
                for s in SEEDS[:2]:
                    out.append(dict(common, proto=p, n=50, rate=r, local=0.8, dur=3, warmup=1, drain=3, seed=s, msgcpu=20))
    if exp == "E5":
        faults = [("flat", "crashgroup", 0), ("two", "crashgroup", 0), ("two", "crashgroup", 1),
                  ("flat", "equivgroup", 0), ("two", "equivgroup", 0), ("two", "equivgroup", 1)]
        for n in [20, 50]:
            for p, f, g in faults:
                for s in [1, 2, 3, 4, 5]:
                    d = dict(common, proto=p, n=n, rate=500, local=0.8, dur=10, warmup=1, drain=8, seed=s, crashat=4)
                    d[f] = g
                    out.append(d)
    for d in out:
        d["exp"] = exp
    return out

def key(d):
    return json.dumps({k: d[k] for k in sorted(d) if k != "scheme"}, sort_keys=True)

def run_one(d, scheme, path):
    args = [BIN, "-scheme", scheme]
    for k, v in d.items():
        if k != "exp":
            args += ["-" + k, str(v)]
    r = subprocess.run(args, capture_output=True, text=True, timeout=3600)
    if r.returncode != 0:
        print("FAILED", args, r.stderr[-500:], file=sys.stderr)
        return
    res = json.loads(r.stdout.strip().splitlines()[-1])
    res["params"] = d
    res["key"] = key(d)
    with open(path, "a") as f:
        f.write(json.dumps(res) + "\n")
    print(d["exp"], d["proto"], "n=%d" % d["n"], "seed=%d" % d["seed"],
          "good=%.0f p50=%.0f safe=%s" % (res["GoodputTPS"], res["LatP50Ms"], res["SafetyOK"]), flush=True)

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("exps", nargs="*", default=["E1", "E2", "E3", "E4", "E5"])
    ap.add_argument("--jobs", type=int, default=2)
    ap.add_argument("--scheme", default="ed25519")
    a = ap.parse_args()
    os.makedirs(os.path.join(HERE, "results"), exist_ok=True)
    for exp in a.exps:
        path = os.path.join(HERE, "results", "%s_%s.jsonl" % (exp, a.scheme))
        done = set()
        if os.path.exists(path):
            done = {json.loads(l)["key"] for l in open(path) if l.strip()}
        todo = [d for d in runs(exp) if key(d) not in done]
        # largest runs first so that the pool stays busy at the end
        todo.sort(key=lambda d: -d["n"] * d["rate"])
        print("%s: %d runs to do" % (exp, len(todo)), flush=True)
        with ThreadPoolExecutor(a.jobs) as ex:
            list(ex.map(lambda d: run_one(d, a.scheme, path), todo))

if __name__ == "__main__":
    main()
