package main

import (
	"testing"
	"time"
)

func base(proto string, n int, local float64) Config {
	return Config{Proto: proto, N: n, K: 5, LocalShare: local, Rate: 200, Duration: 8 * time.Second,
		Drain: 10 * time.Second, Warmup: time.Second, Batch: 50, BatchTimeout: 50 * time.Millisecond,
		Window: 4, Intra: time.Millisecond, Inter: 20 * time.Millisecond, Jitter: 0.1, BandwidthBps: 1e9,
		TxSize: 200, ViewTimeout: time.Second, CPUScale: 1, Scheme: "ed25519", Seed: 1,
		CrashNode: -1, CrashGroup: -1, CrashAt: 4 * time.Second, EquivGroup: -1}
}

// Eq. (1) and Eq. (2) of the manuscript.
func mPBFT(m int) int { return (m - 1) + 2*m*(m-1) }

func eqCross(n, k int) int {
	gs := formGroups(n, k)
	if len(gs) < 2 {
		return mPBFT(n)
	}
	t := 0
	for _, g := range gs {
		t += 2 * mPBFT(len(g))
	}
	return t + mPBFT(len(gs)) + (n - len(gs))
}

// One transaction: the measured protocol messages must equal the equations.
func TestMessageCounts(t *testing.T) {
	for _, n := range []int{4, 10, 13, 25, 50, 100} {
		for _, tc := range []struct {
			proto string
			local float64
			want  int
		}{
			{"flat", 1, mPBFT(n)},
			{"two", 0, eqCross(n, 5)},
			{"two", 1, mPBFT(len(formGroups(n, 5)[0]))},
		} {
			c := base(tc.proto, n, tc.local)
			c.Rate, c.Duration, c.Warmup, c.Batch = 1, time.Millisecond, 0, 1
			s := NewSystem(c)
			r := s.Run()
			if tc.proto == "two" && tc.local == 1 {
				tc.want = mPBFT(len(s.groups[s.txs[0].Home]))
			}
			if r.Committed != 1 || r.ProtoMsgs != tc.want {
				t.Errorf("n=%d %s local=%v: committed %d, messages %d, want %d", n, tc.proto, tc.local, r.Committed, r.ProtoMsgs, tc.want)
			}
		}
	}
}

func TestFaults(t *testing.T) {
	cases := []struct {
		name  string
		proto string
		crash int
		equiv int
	}{
		{"flat leader crash", "flat", 0, -1},
		{"group leader crash", "two", 1, -1},
		{"coordinator leader crash", "two", 0, -1},
		{"flat equivocation", "flat", -1, 0},
		{"group equivocation", "two", -1, 1},
		{"coordinator equivocation", "two", -1, 0},
	}
	for _, tc := range cases {
		for seed := int64(1); seed <= 2; seed++ {
			c := base(tc.proto, 20, 0.8)
			c.Seed = seed
			if tc.crash >= 0 {
				c.CrashNode, c.CrashGroup = -2, tc.crash
			}
			c.EquivGroup = tc.equiv
			r := NewSystem(c).Run()
			if !r.SafetyOK || !r.GlobalOrderOK || r.Unfinished != 0 || r.ViewsInstalled < 1 {
				t.Errorf("%s seed %d: %+v", tc.name, seed, r)
			}
		}
	}
}
