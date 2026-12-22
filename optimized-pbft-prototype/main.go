package main

// opbft: prototype of the two-level Optimized PBFT protocol and a flat PBFT
// baseline in the same code base. See README.md.

import (
	"runtime/pprof"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	var c Config
	var durS, drainS, warmS, intraMs, interMs, btMs, vtMs, crashS, bwMbps float64
	var count bool
	var msgcpuUs float64
	flag.StringVar(&c.Proto, "proto", "two", "flat | two")
	flag.IntVar(&c.N, "n", 20, "number of consensus nodes")
	flag.IntVar(&c.K, "k", 5, "group size (also the size of an institution's site for network delays)")
	flag.Float64Var(&c.LocalShare, "local", 0.8, "share of transactions local to one group (two-level only)")
	flag.Float64Var(&c.Rate, "rate", 200, "offered load, tx/s")
	flag.Float64Var(&durS, "dur", 10, "load duration, s")
	flag.Float64Var(&drainS, "drain", 20, "extra time to finish outstanding transactions, s")
	flag.Float64Var(&warmS, "warmup", 2, "excluded from statistics, s")
	flag.IntVar(&c.Batch, "batch", 50, "max transactions per batch")
	flag.Float64Var(&btMs, "batchtimeout", 50, "batch timeout, ms")
	flag.IntVar(&c.Window, "window", 4, "consensus slots in flight per group")
	flag.Float64Var(&intraMs, "intra", 1, "one-way delay inside a site/group, ms")
	flag.Float64Var(&interMs, "inter", 20, "one-way delay between sites/groups, ms")
	flag.Float64Var(&c.Jitter, "jitter", 0.1, "relative delay jitter")
	flag.Float64Var(&bwMbps, "bw", 1000, "link bandwidth, Mbit/s")
	flag.IntVar(&c.TxSize, "txsize", 200, "transaction (metadata record) size, bytes")
	flag.Float64Var(&vtMs, "viewtimeout", 2000, "initial view-change timeout, ms")
	flag.Float64Var(&c.CPUScale, "cpuscale", 1, "multiplier on measured CPU time")
	flag.StringVar(&c.Scheme, "scheme", "ed25519", "ed25519 | bls (bls needs -tags blst)")
	flag.Int64Var(&c.Seed, "seed", 1, "random seed")
	flag.IntVar(&c.CrashGroup, "crashgroup", -1, "crash the leader of this group (flat: any value crashes the primary)")
	flag.Float64Var(&crashS, "crashat", 5, "time of the crash, s")
	flag.IntVar(&c.EquivGroup, "equivgroup", -1, "leader of this group equivocates (Byzantine)")
	flag.Float64Var(&msgcpuUs, "msgcpu", 0, "fixed processing cost per message sent or received, microseconds")
	flag.BoolVar(&count, "count", false, "message-count check: one transaction, no warm-up")
	flag.Parse()

	sec := func(x float64) Time { return Time(x * float64(time.Second)) }
	ms := func(x float64) Time { return Time(x * float64(time.Millisecond)) }
	c.Duration, c.Drain, c.Warmup = sec(durS), sec(drainS), sec(warmS)
	c.BatchTimeout, c.ViewTimeout = ms(btMs), ms(vtMs)
	c.Intra, c.Inter = ms(intraMs), ms(interMs)
	c.BandwidthBps = bwMbps * 1e6
	c.MsgCPU = Time(msgcpuUs * float64(time.Microsecond))
	c.CrashNode, c.CrashAt = -1, sec(crashS)
	if c.CrashGroup >= 0 {
		c.CrashNode = -2
		if c.Proto == "flat" {
			c.CrashGroup = 0
		}
	}
	if count {
		c.Rate, c.Duration, c.Warmup, c.Batch = 1, ms(1), 0, 1
	}
	if c.Proto == "flat" {
		c.LocalShare = 1
	}
	sys := NewSystem(c)
	if count && c.Proto == "two" && c.LocalShare < 1 {
		// force the single transaction to be cross-group when local < 1
		sys.cfg.LocalShare = 0
	}
	if os.Getenv("OPBFT_TRACE") != "" {
		sys.trace = func(ev string) { fmt.Fprintf(os.Stderr, "%8.3f %s\n", sys.sim.now.Seconds(), ev) }
	}
	if p := os.Getenv("OPBFT_PROF"); p != "" {
		f, _ := os.Create(p)
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}
	r := sys.Run()
	out, _ := json.Marshal(r)
	fmt.Println(string(out))
	if count {
		fmt.Fprintf(os.Stderr, "protocol messages by type: ")
		for k, v := range sys.byKind {
			fmt.Fprintf(os.Stderr, "%s=%d ", kindName[k], v)
		}
		fmt.Fprintln(os.Stderr)
	}
}
