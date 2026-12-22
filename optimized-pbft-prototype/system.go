package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"
)

type Config struct {
	Proto        string  // "flat" or "two"
	N, K         int     // nodes, target group size
	LocalShare   float64 // share of transactions local to one group
	Rate         float64 // offered load, tx/s
	Duration     Time    // load duration
	Drain        Time    // extra time to finish
	Warmup       Time    // excluded from statistics
	Batch        int
	BatchTimeout Time
	Window       int // slots in flight per group
	Intra, Inter Time
	Jitter       float64
	BandwidthBps float64
	TxSize       int
	ViewTimeout  Time
	CPUScale     float64
	MsgCPU       Time // fixed processing cost per message sent or received
	Scheme       string
	Seed         int64
	CrashNode    int  // -1: none; -2: leader of group CrashGroup
	CrashGroup   int
	CrashAt      Time
	EquivGroup   int // -1: none; leader of this group equivocates
}

type System struct {
	cfg     Config
	sim     *Sim
	rng     *rand.Rand
	scheme  Scheme
	nodes   []*Node
	groups  [][]int
	groupOf []int

	msgs        map[string]int
	bytes       map[string]int64
	byKind      map[Kind]int
	viewChanges int
	txs         []*Tx
	lat         []Time
	commits     int
	ledgers     map[int][]string // node -> executed value digests (safety check)
	crashed     int
	onDone      func(*Tx)
	trace       func(string)
	current     *Node // node whose handler is running
	gorder      map[int][]int // node -> global slots in execution order
	doneAt      map[int][]Time // home group -> completion times
}

func formGroups(n, k int) [][]int {
	if k >= n {
		k = n
	}
	g := (n + k - 1) / k
	sizes := make([]int, g)
	for i := range sizes {
		sizes[i] = k
	}
	sizes[g-1] = n - (g-1)*k
	if g > 1 && sizes[g-1] < 4 {
		rest := sizes[g-1]
		sizes = sizes[:g-1]
		for i := 0; i < rest; i++ {
			sizes[i%len(sizes)]++
		}
	}
	var groups [][]int
	id := 0
	for _, s := range sizes {
		var m []int
		for j := 0; j < s; j++ {
			m = append(m, id)
			id++
		}
		groups = append(groups, m)
	}
	return groups
}

func NewSystem(cfg Config) *System {
	s := &System{cfg: cfg, sim: &Sim{}, rng: rand.New(rand.NewSource(cfg.Seed)),
		msgs: map[string]int{}, bytes: map[string]int64{}, byKind: map[Kind]int{}, ledgers: map[int][]string{}, gorder: map[int][]int{}, doneAt: map[int][]Time{}}
	s.scheme = newScheme(cfg.Scheme)
	s.scheme.Setup(cfg.N, cfg.Seed)
	// Physical layout: nodes are placed in groups of K (institutions) in both
	// protocols, so that both see the same network delays.
	s.groups = formGroups(cfg.N, cfg.K)
	s.groupOf = make([]int, cfg.N)
	for gi, m := range s.groups {
		for _, i := range m {
			s.groupOf[i] = gi
		}
	}
	s.nodes = make([]*Node, cfg.N)
	if cfg.Proto == "flat" {
		all := make([]int, cfg.N)
		for i := range all {
			all[i] = i
		}
		for i := 0; i < cfg.N; i++ {
			nd := &Node{id: i, group: 0, sys: s, certOK: map[*Cert]bool{}}
			nd.eng = newEngine(nd, 0, all, &s.cfg)
			nd.gs = newGState(nd, true, 1, []int{0})
			s.nodes[i] = nd
		}
	} else {
		leaders := make([]int, len(s.groups))
		for gi, m := range s.groups {
			leaders[gi] = m[0]
		}
		for gi, m := range s.groups {
			for _, i := range m {
				nd := &Node{id: i, group: gi, sys: s, certOK: map[*Cert]bool{}}
				nd.eng = newEngine(nd, gi, m, &s.cfg)
				nd.gs = newGState(nd, gi == 0, len(s.groups), leaders)
				s.nodes[i] = nd
			}
		}
	}
	return s
}

func (s *System) numGroups() int {
	if s.cfg.Proto == "flat" {
		return 1
	}
	return len(s.groups)
}

func (s *System) linkDelay(from, to, size int) Time {
	base := s.cfg.Intra
	if s.groupOf[from] != s.groupOf[to] {
		base = s.cfg.Inter
	}
	j := 1 + s.cfg.Jitter*(2*s.rng.Float64()-1)
	tx := Time(float64(size*8) / s.cfg.BandwidthBps * float64(time.Second))
	return Time(float64(base)*j) + tx
}

func (s *System) countMsg(cat string, m *Msg) {
	s.msgs[cat]++
	s.bytes[cat] += int64(m.Size)
	if cat == "proto" {
		s.byKind[m.Kind]++
	}
}

// verifyCert verifies a certificate. A replica remembers certificates it has
// already verified (keyed by their bytes in a real system; by identity here),
// so the same certificate repeated in many VIEW-CHANGE messages costs one
// verification. The cache is per node because the cost is charged per node.
func (s *System) verifyCert(c *Cert) bool {
	if c == nil {
		return false
	}
	n := s.current
	if n != nil {
		if ok, seen := n.certOK[c]; seen {
			return ok
		}
	}
	ok := s.scheme.VerifyAgg(c.Signers, c.Msg, c.Agg)
	if n != nil {
		n.certOK[c] = ok
	}
	return ok
}

func (s *System) homeF(home int) int {
	if s.cfg.Proto == "flat" {
		return (s.cfg.N - 1) / 3
	}
	return (len(s.groups[home]) - 1) / 3
}

// onExecute records execution at a node; a transaction counts as committed
// when f+1 members of its home group (all nodes in the flat baseline) have
// executed it, the number of matching replies a PBFT client waits for.
func (s *System) onExecute(n *Node, v *Value, k VKind) {
	e := n.eng
	var txs []*Tx
	switch v.Kind {
	case VLocal:
		txs = v.Txs
	case VGCommit:
		if e.execG[v.GSlot] {
			break // duplicate COMMIT step after a view change: no-op
		}
		e.execG[v.GSlot] = true
		s.gorder[n.id] = append(s.gorder[n.id], v.GSlot)
		txs = n.gs.batch[v.GSlot]
	}
	var d [32]byte
	if v.Kind == VGCommit {
		d = v.GDig
	} else {
		d = v.Digest()
	}
	s.ledgers[n.id] = append(s.ledgers[n.id], string(d[:8]))
	for _, t := range txs {
		if e.execTx[t.ID] {
			continue // duplicate request (PBFT: timestamp check)
		}
		e.execTx[t.ID] = true
		s.ledgers[n.id] = append(s.ledgers[n.id], fmt.Sprint("tx", t.ID))
		if t.done {
			continue
		}
		if !(s.cfg.Proto == "flat" || n.group == t.Home) {
			continue
		}
		t.execs++
		if t.execs >= s.homeF(t.Home)+1 {
			t.done = true
			s.doneAt[t.Home] = append(s.doneAt[t.Home], s.sim.now)
			if s.onDone != nil {
				s.onDone(t)
			}
			if t.Sub >= s.cfg.Warmup && t.Sub < s.cfg.Duration {
				s.lat = append(s.lat, s.sim.now-t.Sub)
				s.commits++
			}
		}
	}
}

func (s *System) onNewLeader(n *Node, group, leader int) {
	if s.trace != nil {
		s.trace(fmt.Sprintf("node %d group %d enters view %d leader %d lastExec %d", n.id, group, n.eng.view, leader, n.eng.lastExec))
	}
}

func (s *System) tracef(f string, a ...any) {
	if s.trace != nil {
		s.trace(fmt.Sprintf(f, a...))
	}
}

// ---------------------------------------------------------------- workload

func (s *System) startLoad() {
	if s.cfg.Rate <= 0 {
		return
	}
	gap := Time(float64(time.Second) / s.cfg.Rate)
	id := 0
	for t := Time(0); t < s.cfg.Duration; t += gap {
		id++
		tx := &Tx{ID: id, Sub: t}
		g := s.numGroups()
		if s.cfg.Proto == "flat" || g == 1 {
			tx.Local = true
			tx.Home = 0
		} else {
			tx.Local = s.rng.Float64() < s.cfg.LocalShare
			tx.Home = s.rng.Intn(g)
		}
		s.txs = append(s.txs, tx)
		target := tx.Home
		if s.cfg.Proto != "flat" && !tx.Local {
			target = 0 // cross-group requests go to the coordinating group
		}
		var dests []int
		if s.cfg.Proto == "flat" {
			for i := 0; i < s.cfg.N; i++ {
				dests = append(dests, i)
			}
		} else {
			dests = s.groups[target]
		}
		txx := tx
		for _, d := range dests {
			nd := s.nodes[d]
			s.sim.At(t+s.cfg.Intra, func() { nd.post(func() { nd.eng.onRequest(txx) }) })
		}
		s.msgs["client"] += len(dests)
	}
}

func (s *System) scheduleFaults() {
	c := s.cfg
	if c.CrashNode != -1 {
		s.sim.At(c.CrashAt, func() {
			victim := c.CrashNode
			if victim == -2 {
				// current leader of the group
				for _, i := range s.groups[c.CrashGroup] {
					if s.cfg.Proto == "flat" {
						victim = s.nodes[0].eng.leaderOf(s.nodes[0].eng.view)
						break
					}
					nd := s.nodes[i]
					if !nd.crashed {
						victim = nd.eng.leaderOf(nd.eng.view)
						break
					}
				}
			}
			s.nodes[victim].crashed = true
			s.crashed = victim
		})
	}
	if c.EquivGroup >= 0 {
		l := s.groups[c.EquivGroup][0]
		if s.cfg.Proto == "flat" {
			l = 0
		}
		s.nodes[l].byz = "equivocate"
	}
}

// ---------------------------------------------------------------- results

type Result struct {
	Proto, Scheme                    string
	N, K, G                          int
	LocalShare, Rate                 float64
	IntraMs, InterMs                 float64
	Batch                            int
	Offered, Committed               int
	ThroughputTPS                    float64
	LatMeanMs, LatP50Ms, LatP95Ms    float64
	LatP99Ms, LatMaxMs               float64
	ProtoMsgs, ViewChangeMsgs        int
	ProtoMsgsPerTx                   float64
	ProtoMBytes                      float64
	ViewChanges                      int
	SafetyOK                         bool
	CPUBusiestPct, CPUMeanPct        float64
	Crashed                          int
	Equivocating                     int
	Unfinished                       int     // offered in the window but never committed
	FaultStallMs                     float64 // longest gap between commits in the faulty group after the fault
	CheckpointMsgs, StateMsgs        int
	ViewsInstalled                   int
	GlobalOrderOK                    bool
	GoodputTPS                       float64 // completions inside [warmup, duration] per second
	MsgCPUus                         float64
	MaxNodeMbps, MeanNodeMbps        float64 // in+out protocol traffic per node
	CapCPU                           float64 // offered load / busiest-node CPU share
	BytesPerTx                       float64
}

func pct(xs []Time, p float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	i := int(math.Ceil(p*float64(len(xs)))) - 1
	if i < 0 {
		i = 0
	}
	return float64(xs[i]) / float64(time.Millisecond)
}

func (s *System) Run() Result {
	s.crashed = -1
	s.startLoad()
	s.scheduleFaults()
	s.sim.Run(s.cfg.Duration + s.cfg.Drain)
	sort.Slice(s.lat, func(i, j int) bool { return s.lat[i] < s.lat[j] })
	var sum Time
	for _, l := range s.lat {
		sum += l
	}
	offered := 0
	for _, t := range s.txs {
		if t.Sub >= s.cfg.Warmup && t.Sub < s.cfg.Duration {
			offered++
		}
	}
	win := (s.cfg.Duration - s.cfg.Warmup).Seconds()
	r := Result{Proto: s.cfg.Proto, Scheme: s.scheme.Name(), N: s.cfg.N, K: s.cfg.K, G: s.numGroups(),
		LocalShare: s.cfg.LocalShare, Rate: s.cfg.Rate, Batch: s.cfg.Batch,
		IntraMs: float64(s.cfg.Intra) / 1e6, InterMs: float64(s.cfg.Inter) / 1e6,
		Offered: offered, Committed: s.commits, ThroughputTPS: float64(s.commits) / win,
		ProtoMsgs: s.msgs["proto"], ViewChangeMsgs: s.msgs["viewchange"],
		ProtoMBytes: float64(s.bytes["proto"]) / 1e6, ViewChanges: s.viewChanges,
		Crashed: s.crashed, Equivocating: s.cfg.EquivGroup}
	if s.commits > 0 {
		r.LatMeanMs = float64(sum) / float64(len(s.lat)) / 1e6
		r.LatP50Ms, r.LatP95Ms, r.LatP99Ms = pct(s.lat, .5), pct(s.lat, .95), pct(s.lat, .99)
		r.LatMaxMs = float64(s.lat[len(s.lat)-1]) / 1e6
	}
	if len(s.txs) > 0 {
		r.ProtoMsgsPerTx = float64(s.msgs["proto"]) / float64(len(s.txs))
	}
	total := (s.cfg.Duration + s.cfg.Drain).Seconds()
	var mx, sm float64
	for _, nd := range s.nodes {
		u := nd.cpu.Seconds() / total * 100
		sm += u
		if u > mx {
			mx = u
		}
	}
	r.CPUBusiestPct, r.CPUMeanPct = mx, sm/float64(len(s.nodes))
	var bm, bs float64
	for _, nd := range s.nodes {
		b := float64(nd.bytesIn+nd.bytesOut) * 8 / total / 1e6
		bs += b
		if b > bm {
			bm = b
		}
	}
	r.MaxNodeMbps, r.MeanNodeMbps = bm, bs/float64(len(s.nodes))
	r.MsgCPUus = float64(s.cfg.MsgCPU) / 1e3
	if mx > 0 {
		r.CapCPU = s.cfg.Rate / (mx / 100)
	}
	nd := 0
	for _, ts := range s.doneAt {
		for _, t := range ts {
			if t >= s.cfg.Warmup && t < s.cfg.Duration {
				nd++
			}
		}
	}
	r.GoodputTPS = float64(nd) / win
	if len(s.txs) > 0 {
		r.BytesPerTx = float64(s.bytes["proto"]) / float64(len(s.txs))
	}
	r.SafetyOK = s.checkSafety()
	r.GlobalOrderOK = s.checkGlobalOrder()
	for _, t := range s.txs {
		if !t.done {
			r.Unfinished++
		}
	}
	r.CheckpointMsgs, r.StateMsgs = s.msgs["checkpoint"], s.msgs["statetransfer"]
	views := map[int]int{}
	for _, nd := range s.nodes {
		if !nd.crashed && nd.eng.view > views[nd.eng.group] {
			views[nd.eng.group] = nd.eng.view
		}
	}
	for _, v := range views {
		r.ViewsInstalled += v
	}
	fg := -1
	from := Time(0)
	if s.cfg.CrashNode != -1 {
		fg, from = s.cfg.CrashGroup, s.cfg.CrashAt
	} else if s.cfg.EquivGroup >= 0 {
		fg = s.cfg.EquivGroup
	}
	if s.cfg.Proto == "flat" && fg >= 0 {
		fg = 0
	}
	if fg >= 0 {
		ts := append([]Time{}, s.doneAt[fg]...)
		sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
		prev := from
		var gap Time
		for _, t := range ts {
			if t < from {
				continue
			}
			if t-prev > gap {
				gap = t - prev
			}
			prev = t
			if t > s.cfg.Duration {
				break
			}
		}
		r.FaultStallMs = float64(gap) / 1e6
	}
	return r
}

// checkSafety: the executed sequences of the correct members of each group
// (all nodes in the flat baseline) must be prefixes of one another.
func (s *System) checkSafety() bool {
	for gi, m := range s.groups {
		members := m
		if s.cfg.Proto == "flat" {
			if gi > 0 {
				break
			}
			members = make([]int, s.cfg.N)
			for i := range members {
				members[i] = i
			}
		}
		var ref []string
		for _, i := range members {
			if s.nodes[i].crashed || s.nodes[i].byz != "" {
				continue
			}
			l := s.ledgers[i]
			if len(l) > len(ref) {
				l, ref = ref, l
			}
			for k := range l {
				if l[k] != ref[k] {
					s.tracef("SAFETY group %d node %d pos %d: %s vs %s (ctx %v | %v)", gi, i, k, l[k], ref[k], l[max(0, k-3):min(len(l), k+3)], ref[max(0, k-3):min(len(ref), k+3)])
					return false
				}
			}
		}
	}
	return true
}

// checkGlobalOrder: every correct node, in every group, executes the
// cross-group batches in the same order.
func (s *System) checkGlobalOrder() bool {
	var ref []int
	for _, nd := range s.nodes {
		if nd.crashed || nd.byz != "" {
			continue
		}
		l := s.gorder[nd.id]
		a, b := l, ref
		if len(a) > len(b) {
			a, b = b, a
		}
		for k := range a {
			if a[k] != b[k] {
				s.tracef("GLOBAL ORDER node %d pos %d: %d vs %d", nd.id, k, a[k], b[k])
				return false
			}
		}
		if len(l) > len(ref) {
			ref = l
		}
	}
	return true
}
