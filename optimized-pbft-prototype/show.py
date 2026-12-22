import sys,json
for l in sys.stdin:
  if l.startswith('{'):
    r=json.loads(l); print(f"{r['Proto']:4} n={r['N']} local={r['LocalShare']} tput={r['ThroughputTPS']:.0f}/{r['Rate']:.0f} good={r['GoodputTPS']:.0f} lat mean/p50/p95/p99={r['LatMeanMs']:.0f}/{r['LatP50Ms']:.0f}/{r['LatP95Ms']:.0f}/{r['LatP99Ms']:.0f} msgs/tx={r['ProtoMsgsPerTx']:.1f} vc={r['ViewChanges']} safe={r['SafetyOK']}/{r['GlobalOrderOK']} unfin={r['Unfinished']} stall={r['FaultStallMs']:.0f}ms views={r['ViewsInstalled']} cpu max/mean={r['CPUBusiestPct']:.1f}/{r['CPUMeanPct']:.1f}%")
  else: print(l.rstrip())
