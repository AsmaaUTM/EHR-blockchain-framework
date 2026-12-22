#!/usr/bin/env python3
"""Aggregates results/*.jsonl into tables (CSV) and figures (PDF + PNG).
Mean ± sample standard deviation over seeds."""
import json, os, glob, statistics as st, sys
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, "analysis")
os.makedirs(OUT, exist_ok=True)
SCHEME = sys.argv[1] if len(sys.argv) > 1 else "ed25519"

plt.rcParams.update({"font.size": 9, "font.family": "serif", "mathtext.fontset": "cm",
                     "axes.spines.top": False, "axes.spines.right": False,
                     "axes.grid": True, "grid.alpha": .3, "legend.frameon": False})
C = {"flat": "#B4443A", "two": "#2F6B9A"}
LBL = {"flat": "Flat PBFT", "two": "Optimized PBFT (two-level)"}

def load(exp):
    p = os.path.join(HERE, "results", "%s_%s.jsonl" % (exp, SCHEME))
    return [json.loads(l) for l in open(p)] if os.path.exists(p) else []

def ms(v):
    v = [x for x in v if x == x]
    if not v:
        return float("nan"), 0.0
    return st.mean(v), (st.stdev(v) if len(v) > 1 else 0.0)

def group(rows, keyf):
    g = {}
    for r in rows:
        g.setdefault(keyf(r), []).append(r)
    return g

def fmt(m, s, d=1):
    return ("%.*f ± %.*f" % (d, m, d, s))

def save(fig, name):
    fig.tight_layout()
    fig.savefig(os.path.join(OUT, name + ".pdf"))
    fig.savefig(os.path.join(OUT, name + ".png"), dpi=200)
    plt.close(fig)

METRICS = [("GoodputTPS", "goodput_tps", 0), ("LatP50Ms", "lat_p50_ms", 1), ("LatP95Ms", "lat_p95_ms", 1),
           ("ProtoMsgsPerTx", "msgs_per_tx", 1), ("BytesPerTx", "bytes_per_tx", 0),
           ("CPUBusiestPct", "cpu_busiest_pct", 2), ("MaxNodeMbps", "busiest_node_mbps", 2),
           ("CapCPU", "cpu_capacity_tps", 0)]

def table(rows, keyf, keynames, name):
    g = group(rows, keyf)
    lines = [",".join(keynames + ["runs"] + [m[1] for m in METRICS] + ["safety_ok", "unfinished"])]
    for k in sorted(g):
        rs = g[k]
        cells = list(map(str, k)) + [str(len(rs))]
        for f, _, d in METRICS:
            cells.append(fmt(*ms([r[f] for r in rs]), d))
        cells.append(str(all(r["SafetyOK"] and r["GlobalOrderOK"] for r in rs)))
        cells.append(str(sum(r["Unfinished"] for r in rs)))
        lines.append(",".join('"%s"' % c for c in cells))
    open(os.path.join(OUT, name + ".csv"), "w").write("\n".join(lines) + "\n")
    return g

# ---- E1 scale
e1 = load("E1")
if e1:
    g = table(e1, lambda r: (r["Proto"], r["N"]), ["protocol", "n"], "E1_scale")
    fig, ax = plt.subplots(1, 3, figsize=(7.2, 2.4))
    for p in ["flat", "two"]:
        ns = sorted(n for (q, n) in g if q == p)
        for i, (f, yl) in enumerate([("ProtoMsgsPerTx", "Messages per transaction"),
                                     ("LatP50Ms", "Median latency (ms)"),
                                     ("CPUBusiestPct", "Busiest node CPU (%)")]):
            m = [ms([r[f] for r in g[(p, n)]]) for n in ns]
            ax[i].errorbar(ns, [x[0] for x in m], yerr=[x[1] for x in m], marker="o", ms=3.5,
                           color=C[p], label=LBL[p], capsize=2, lw=1.4)
            ax[i].set_xlabel("Number of nodes $n$")
            ax[i].set_ylabel(yl)
    ax[0].set_yscale("log")
    ax[0].legend(fontsize=7)
    save(fig, "fig_E1_scale")

# ---- E2 local share
e2 = load("E2")
if e2:
    g = table(e2, lambda r: (r["Proto"], r["LocalShare"]), ["protocol", "local_share"], "E2_local")
    fig, ax = plt.subplots(1, 2, figsize=(6.0, 2.4))
    ls = sorted(l for (p, l) in g if p == "two")
    for i, (f, yl) in enumerate([("ProtoMsgsPerTx", "Messages per transaction"), ("LatP50Ms", "Median latency (ms)")]):
        m = [ms([r[f] for r in g[("two", l)]]) for l in ls]
        ax[i].errorbar([100 * l for l in ls], [x[0] for x in m], yerr=[x[1] for x in m], marker="o", ms=3.5,
                       color=C["two"], label=LBL["two"], capsize=2, lw=1.4)
        if ("flat", 1.0) in g:
            fm = ms([r[f] for r in g[("flat", 1.0)]])[0]
            ax[i].axhline(fm, color=C["flat"], ls="--", lw=1.2, label=LBL["flat"])
        ax[i].set_xlabel("Local transactions (%)")
        ax[i].set_ylabel(yl)
    ax[0].legend(fontsize=7)
    save(fig, "fig_E2_local")

# ---- E3 network
e3 = load("E3")
if e3:
    table(e3, lambda r: (r["Proto"], r["InterMs"]), ["protocol", "inter_site_delay_ms"], "E3_network")

# ---- E4 saturation
e4 = load("E4")
if e4:
    g = table(e4, lambda r: (r["Proto"], r["Rate"]), ["protocol", "offered_tps"], "E4_saturation")
    fig, ax = plt.subplots(1, 2, figsize=(6.0, 2.4))
    for p in ["flat", "two"]:
        rs = sorted(r for (q, r) in g if q == p)
        for i, (f, yl) in enumerate([("GoodputTPS", "Goodput (tx/s)"), ("LatP50Ms", "Median latency (ms)")]):
            m = [ms([x[f] for x in g[(p, r)]]) for r in rs]
            ax[i].errorbar(rs, [x[0] for x in m], yerr=[x[1] for x in m], marker="o", ms=3.5,
                           color=C[p], label=LBL[p], capsize=2, lw=1.4)
            ax[i].set_xlabel("Offered load (tx/s)")
            ax[i].set_xticks([0, 4000, 8000, 12000])
            ax[i].set_xticklabels(["0", "4,000", "8,000", "12,000"])
            ax[i].set_ylabel(yl)
    ax[0].plot([0, max(r["Rate"] for r in e4)], [0, max(r["Rate"] for r in e4)], color="0.6", lw=.8, ls=":")
    ax[1].set_yscale("log")
    ax[0].legend(fontsize=7)
    save(fig, "fig_E4_saturation")

# ---- E5 faults
e5 = load("E5")
if e5:
    def fk(r):
        p = r["params"]
        if "crashgroup" in p:
            what = "leader crash, " + ("primary" if r["Proto"] == "flat" else ("coordinating group" if p["crashgroup"] == 0 else "other group"))
        else:
            what = "equivocating leader, " + ("primary" if r["Proto"] == "flat" else ("coordinating group" if p["equivgroup"] == 0 else "other group"))
        return (r["N"], r["Proto"], what)
    g = group(e5, fk)
    lines = ["n,protocol,fault,runs,views_installed,stall_ms,lat_p50_ms,lat_p99_ms,goodput_tps,safety_ok,global_order_ok,unfinished"]
    for k in sorted(g):
        rs = g[k]
        lines.append(",".join('"%s"' % c for c in [k[0], k[1], k[2], len(rs),
                     fmt(*ms([r["ViewsInstalled"] for r in rs]), 1),
                     fmt(*ms([r["FaultStallMs"] for r in rs]), 0),
                     fmt(*ms([r["LatP50Ms"] for r in rs]), 0),
                     fmt(*ms([r["LatP99Ms"] for r in rs]), 0),
                     fmt(*ms([r["GoodputTPS"] for r in rs]), 0),
                     all(r["SafetyOK"] for r in rs), all(r["GlobalOrderOK"] for r in rs),
                     sum(r["Unfinished"] for r in rs)]))
    open(os.path.join(OUT, "E5_faults.csv"), "w").write("\n".join(lines) + "\n")

print("written to", OUT, sorted(os.listdir(OUT)))
