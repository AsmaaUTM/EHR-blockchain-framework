package main

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"time"
)

// ---------------------------------------------------------------- messages

type Kind int

const (
	KPrePrepare Kind = iota
	KPrepare
	KCommit
	KViewChange
	KNewView
	KGlobal // certified global message between group leaders
	KFinal  // global commit certificate delivered by a leader to its members
	KAnnounce
	KCheckpoint
	KFetch      // state transfer request
	KFetchReply // committed values with commit certificates
)

var kindName = map[Kind]string{KPrePrepare: "pre-prepare", KPrepare: "prepare", KCommit: "commit",
	KViewChange: "view-change", KNewView: "new-view", KGlobal: "global", KFinal: "final", KAnnounce: "announce",
	KCheckpoint: "checkpoint", KFetch: "fetch", KFetchReply: "fetch-reply"}

type VKind int

const (
	VLocal   VKind = iota // batch of local transactions
	VGPre                 // global PRE-PREPARE(sG, batch) proposed by the coordinating group
	VGPrep                // global PREPARE(sG, H(batch))
	VGCommit              // global COMMIT(sG, H(batch)); position of execution of the batch
	VNull                 // empty slot filled by a new leader
)

type Tx struct {
	ID    int
	Local bool
	Home  int
	Sub   Time
	execs int
	done  bool
}

// Cert is a certificate: q signatures (or one aggregate) of one group on Msg.
type Cert struct {
	Group   int
	Signers []int
	Agg     []byte
	Msg     []byte
}

type Value struct {
	Kind   VKind
	Txs    []*Tx
	GSlot  int
	GDig   [32]byte
	JCerts []*Cert // justification for global steps
	dig    [32]byte
	digOK  bool
}

func (v *Value) Digest() [32]byte {
	if v.digOK {
		return v.dig
	}
	b := make([]byte, 0, 16+8*len(v.Txs)+32)
	b = binary.LittleEndian.AppendUint32(b, uint32(v.Kind))
	b = binary.LittleEndian.AppendUint32(b, uint32(v.GSlot))
	b = append(b, v.GDig[:]...)
	for _, t := range v.Txs {
		b = binary.LittleEndian.AppendUint64(b, uint64(t.ID))
	}
	v.dig = sha256.Sum256(b)
	v.digOK = true
	return v.dig
}

func batchDigest(txs []*Tx) [32]byte {
	b := make([]byte, 0, 8*len(txs))
	for _, t := range txs {
		b = binary.LittleEndian.AppendUint64(b, uint64(t.ID))
	}
	return sha256.Sum256(b)
}

type Prepared struct {
	Slot    int
	View    int
	Val     *Value
	Cert    *Cert // prepared certificate
	ComCert *Cert // commit certificate, if the sender committed the slot
}

type bkey struct {
	view int
	dig  [32]byte
}

// checkpointEvery: a replica broadcasts a signed CHECKPOINT with the digest
// of its state every checkpointEvery executed slots; q matching checkpoints
// make it stable. VIEW-CHANGE messages carry only slots above it.
const checkpointEvery = 32

type Msg struct {
	Kind   Kind
	From   int
	Group  int
	View   int
	Slot   int
	Dig    [32]byte
	Val    *Value
	Share  []byte
	Sig    []byte
	VCLast int         // view change: last executed slot of the sender
	VCPrep []*Prepared // view change: prepared certificates
	NVVCs  []*Msg      // new view: the view-change messages
	NVProp []*Prepared // new view: re-proposals (Cert nil)
	G      *GMsg
	Size   int
}

func signBytes(k Kind, group, view, slot int, dig [32]byte) []byte {
	b := make([]byte, 0, 48)
	b = binary.LittleEndian.AppendUint32(b, uint32(k))
	b = binary.LittleEndian.AppendUint32(b, uint32(group))
	b = binary.LittleEndian.AppendUint32(b, uint32(view))
	b = binary.LittleEndian.AppendUint32(b, uint32(slot))
	b = append(b, dig[:]...)
	return b
}

// ---------------------------------------------------------------- nodes

type Node struct {
	id, group int
	sys       *System
	crashed   bool
	byz       string // "" or "equivocate"
	busy      Time
	running   bool
	q         []func()
	out       []*outMsg
	cpu       Time
	certOK    map[*Cert]bool
	extra     Time  // fixed per-message processing cost charged in this step
	bytesIn   int64 // protocol bytes received
	bytesOut  int64 // protocol bytes sent

	eng *Engine
	gs  *GState
}

type outMsg struct {
	to  int
	m   *Msg
	cat string
}

func (n *Node) post(fn func()) {
	if n.crashed {
		return
	}
	n.q = append(n.q, fn)
	if !n.running {
		n.running = true
		t := n.sys.sim.now
		if n.busy > t {
			t = n.busy
		}
		n.sys.sim.At(t, n.step)
	}
}

func (n *Node) step() {
	if n.crashed || len(n.q) == 0 {
		n.running = false
		return
	}
	fn := n.q[0]
	n.q = n.q[1:]
	t0 := time.Now()
	n.sys.current = n
	fn()
	n.sys.current = nil
	cost := time.Duration(float64(time.Since(t0)) * n.sys.cfg.CPUScale)
	cost += n.extra + Time(len(n.out))*n.sys.cfg.MsgCPU
	n.extra = 0
	n.cpu += cost
	n.busy = n.sys.sim.now + cost
	n.flush(n.busy)
	n.sys.sim.At(n.busy, n.step)
}

func (n *Node) send(to int, m *Msg, cat string) {
	if to == n.id {
		return
	}
	n.out = append(n.out, &outMsg{to, m, cat})
}

func (n *Node) flush(depart Time) {
	s := n.sys
	for _, o := range n.out {
		m, to := o.m, o.to
		s.countMsg(o.cat, m)
		if n.crashed {
			continue
		}
		n.bytesOut += int64(m.Size)
		s.nodes[to].bytesIn += int64(m.Size)
		at := depart + s.linkDelay(n.id, to, m.Size)
		dst := s.nodes[to]
		s.sim.At(at, func() { dst.post(func() { dst.handle(m) }) })
	}
	n.out = n.out[:0]
}

func (n *Node) after(d Time, fn func()) {
	n.sys.sim.At(n.sys.sim.now+d, func() { n.post(fn) })
}

func (n *Node) handle(m *Msg) {
	n.extra += n.sys.cfg.MsgCPU
	switch m.Kind {
	case KGlobal, KAnnounce:
		n.gs.onGlobal(m)
	case KFinal:
		n.gs.onFinal(m)
	default:
		n.eng.onMsg(m)
	}
}

// ---------------------------------------------------------------- engine
// One PBFT instance family over a set of replicas (a group, or all nodes in
// the flat baseline): pre-prepare, all-to-all prepare and commit shares,
// certificates formed by aggregating q shares, view change.

type Inst struct {
	view      int
	val       *Value
	dig       [32]byte
	ppFrom    int
	prep      map[bkey]map[int][]byte
	com       map[bkey]map[int][]byte
	prepared  bool
	prepCert  *Cert
	sentCom   bool
	committed bool
	comCert   *Cert
}

type Engine struct {
	n        *Node
	group    int
	members  []int
	f, q     int
	view     int
	insts    map[int]*Inst
	nextSlot int // next slot the leader assigns
	lastExec int // last executed slot
	inVC     bool
	vcMsgs   map[int]map[int]*Msg
	vcTimer  int // generation counter
	timeout  Time
	pending  map[int]*Tx // received, not yet executed
	proposed map[int]bool
	gQueue   []*Value // global steps the leader must propose
	batchT   bool
	arrived  map[int]Time
	execWait bool
	timerOn  bool
	timerExec, timerView int
	lastCom  int    // contiguous committed prefix
	future   []*Msg // pre-prepares / new-views for views not entered yet
	execTx   map[int]bool
	execG    map[int]bool
	stable   int // last stable checkpoint
	state    [32]byte
	cpVotes  map[int]map[[32]byte]map[int]bool
	fetching bool
	bad      map[int]int // invalid shares per signer (reputation evidence)
}

func newEngine(n *Node, group int, members []int, cfg *Config) *Engine {
	sz := len(members)
	f := (sz - 1) / 3
	q := (sz + f + 2) / 2 // ceil((sz+f+1)/2)
	return &Engine{n: n, group: group, members: members, f: f, q: q,
		insts: map[int]*Inst{}, nextSlot: 1, vcMsgs: map[int]map[int]*Msg{},
		timeout: cfg.ViewTimeout, pending: map[int]*Tx{}, arrived: map[int]Time{}, cpVotes: map[int]map[[32]byte]map[int]bool{}, execTx: map[int]bool{}, execG: map[int]bool{}, proposed: map[int]bool{}, bad: map[int]int{}}
}

func (e *Engine) leaderOf(v int) int { return e.members[v%len(e.members)] }
func (e *Engine) isLeader() bool    { return !e.inVC && e.leaderOf(e.view) == e.n.id }

func (e *Engine) inst(s int) *Inst {
	in := e.insts[s]
	if in == nil {
		in = &Inst{view: -1, prep: map[bkey]map[int][]byte{}, com: map[bkey]map[int][]byte{}}
		e.insts[s] = in
	}
	return in
}

func (e *Engine) bcast(m *Msg, cat string) {
	for _, j := range e.members {
		e.n.send(j, m, cat)
	}
}

func (e *Engine) valSize(v *Value) int {
	s := 16 + len(v.Txs)*e.n.sys.cfg.TxSize
	for _, c := range v.JCerts {
		s += 16 + e.n.sys.scheme.AggSize(len(c.Signers))
	}
	return s
}

// ---- client requests

func (e *Engine) onRequest(t *Tx) {
	if t.done {
		return
	}
	e.pending[t.ID] = t
	if _, ok := e.arrived[t.ID]; !ok {
		e.arrived[t.ID] = e.n.sys.sim.now
	}
	e.armTimer()
	if e.isLeader() {
		e.tryPropose(false)
	}
}

func (e *Engine) inflight() int {
	c := 0
	for s := e.lastExec + 1; s < e.nextSlot; s++ {
		c++
	}
	return c
}

// tryPropose: the leader proposes global steps first, then batches of
// pending requests (full batches, or any batch when the batch timer fired).
func (e *Engine) tryPropose(timerFired bool) {
	cfg := e.n.sys.cfg
	for e.isLeader() && e.inflight() < cfg.Window {
		if len(e.gQueue) > 0 {
			v := e.gQueue[0]
			e.gQueue = e.gQueue[1:]
			e.propose(v)
			continue
		}
		var txs []*Tx
		// Cross-group requests (coordinating group only) and local requests are
		// batched separately. A batch of a kind is proposed when it is full or
		// when its oldest request has waited BatchTimeout; cross-group first.
		now := e.n.sys.sim.now
		var loc, crs []int
		var oldL, oldC Time = -1, -1
		for id, t := range e.pending {
			if e.proposed[id] || t.done {
				continue
			}
			at := e.arrived[id]
			if !t.Local && e.n.gs.coordinates() && e.n.sys.cfg.Proto != "flat" {
				crs = append(crs, id)
				if oldC < 0 || at < oldC {
					oldC = at
				}
			} else {
				loc = append(loc, id)
				if oldL < 0 || at < oldL {
					oldL = at
				}
			}
		}
		ready := func(n int, old Time) bool {
			return n > 0 && (n >= cfg.Batch || now-old >= cfg.BatchTimeout)
		}
		var ids []int
		kind := VLocal
		switch {
		case ready(len(crs), oldC):
			ids, kind = crs, VGPre
		case ready(len(loc), oldL):
			ids = loc
		default:
			// arm the timer for the oldest waiting request
			old := oldL
			if old < 0 || (oldC >= 0 && oldC < old) {
				old = oldC
			}
			if old >= 0 && !e.batchT {
				e.batchT = true
				e.n.after(old+cfg.BatchTimeout-now, func() { e.batchT = false; e.tryPropose(true) })
			}
			return
		}
		sort.Ints(ids)
		if len(ids) > cfg.Batch {
			ids = ids[:cfg.Batch]
		}
		for _, id := range ids {
			txs = append(txs, e.pending[id])
		}
		e.propose(&Value{Kind: kind, Txs: txs})
		timerFired = false
	}
}

func (e *Engine) propose(v *Value) {
	s := e.nextSlot
	e.nextSlot++
	for _, t := range v.Txs {
		e.proposed[t.ID] = true
	}
	d := v.Digest()
	sig := e.n.sys.scheme.Sign(e.n.id, signBytes(KPrePrepare, e.group, e.view, s, d))
	size := 64 + e.n.sys.scheme.SigSize() + e.valSize(v)
	if e.n.byz == "equivocate" && v.Kind == VLocal && len(v.Txs) > 1 {
		// Byzantine leader: different batches to the two halves of the group.
		alt := &Value{Kind: v.Kind, Txs: append([]*Tx{}, v.Txs[1:]...)}
		ad := alt.Digest()
		asig := e.n.sys.scheme.Sign(e.n.id, signBytes(KPrePrepare, e.group, e.view, s, ad))
		for k, j := range e.members {
			if k%2 == 0 {
				e.n.send(j, &Msg{Kind: KPrePrepare, From: e.n.id, Group: e.group, View: e.view, Slot: s, Dig: d, Val: v, Sig: sig, Size: size}, "proto")
			} else {
				e.n.send(j, &Msg{Kind: KPrePrepare, From: e.n.id, Group: e.group, View: e.view, Slot: s, Dig: ad, Val: alt, Sig: asig, Size: size}, "proto")
			}
		}
		e.acceptPrePrepare(s, e.view, v, d, e.n.id)
		return
	}
	e.bcast(&Msg{Kind: KPrePrepare, From: e.n.id, Group: e.group, View: e.view, Slot: s, Dig: d, Val: v, Sig: sig, Size: size}, "proto")
	e.acceptPrePrepare(s, e.view, v, d, e.n.id)
}

// ---- normal case

func (e *Engine) onMsg(m *Msg) {
	switch m.Kind {
	case KPrePrepare:
		e.onPrePrepare(m)
	case KPrepare, KCommit:
		e.onShare(m)
	case KViewChange:
		e.onViewChange(m)
	case KNewView:
		e.onNewView(m)
	case KCheckpoint:
		e.onCheckpoint(m)
	case KFetch:
		e.onFetch(m)
	case KFetchReply:
		e.onFetchReply(m)
	}
}

func (e *Engine) onPrePrepare(m *Msg) {
	if m.View > e.view || (m.View == e.view && e.inVC) {
		e.future = append(e.future, m)
		return
	}
	if m.View != e.view || m.From != e.leaderOf(m.View) {
		return
	}
	in := e.inst(m.Slot)
	if in.view == m.View || in.committed {
		return // at most one pre-prepare accepted per view and slot
	}
	sch := e.n.sys.scheme
	if !sch.Verify(m.From, signBytes(KPrePrepare, e.group, m.View, m.Slot, m.Dig), m.Sig) {
		return
	}
	if m.Val.Digest() != m.Dig || !e.validate(m.Val) {
		return
	}
	e.acceptPrePrepare(m.Slot, m.View, m.Val, m.Dig, m.From)
}

// validate checks a proposal: justification certificates of global steps.
func (e *Engine) validate(v *Value) bool {
	if (v.Kind == VGPrep || v.Kind == VGCommit) && len(v.Txs) > 0 && batchDigest(v.Txs) != v.GDig {
		return false
	}
	for _, c := range v.JCerts {
		if !e.n.sys.verifyCert(c) {
			return false
		}
	}
	return true
}

func (e *Engine) acceptPrePrepare(s, view int, v *Value, d [32]byte, from int) {
	in := e.inst(s)
	in.view, in.val, in.dig, in.ppFrom = view, v, d, from
	in.prepared, in.prepCert, in.sentCom = false, nil, false
	for _, t := range v.Txs {
		if _, ok := e.pending[t.ID]; !ok && !t.done {
			e.pending[t.ID] = t
		}
	}
	e.armTimer()
	sch := e.n.sys.scheme
	share := sch.Sign(e.n.id, signBytes(KPrepare, e.group, view, s, d))
	m := &Msg{Kind: KPrepare, From: e.n.id, Group: e.group, View: view, Slot: s, Dig: d, Share: share, Size: 64 + sch.SigSize()}
	e.bcast(m, "proto")
	e.onShare(m)
	// shares that arrived before the pre-prepare
	e.checkQuorum(s, KPrepare)
	e.checkQuorum(s, KCommit)
}

func (e *Engine) onShare(m *Msg) {
	if m.View < e.view || m.Slot <= e.lastExec {
		return
	}
	in := e.inst(m.Slot)
	book := in.prep
	if m.Kind == KCommit {
		book = in.com
	}
	k := bkey{m.View, m.Dig}
	if book[k] == nil {
		book[k] = map[int][]byte{}
	}
	book[k][m.From] = m.Share
	e.checkQuorum(m.Slot, m.Kind)
}

// checkQuorum: once q matching shares are present, aggregate them and verify
// the aggregate once; on failure, verify individually and drop invalid ones.
func (e *Engine) checkQuorum(s int, k Kind) {
	in := e.inst(s)
	if e.inVC || in.view != e.view || in.val == nil {
		return
	}
	if (k == KPrepare && in.prepared) || (k == KCommit && in.committed) {
		return
	}
	book := in.prep
	if k == KCommit {
		book = in.com
	}
	shares := book[bkey{in.view, in.dig}]
	if len(shares) < e.q {
		return
	}
	sch := e.n.sys.scheme
	msg := signBytes(k, e.group, in.view, s, in.dig)
	signers := make([]int, 0, len(shares))
	for j := range shares {
		signers = append(signers, j)
	}
	sort.Ints(signers)
	signers = signers[:e.q]
	sigs := make([][]byte, len(signers))
	for i, j := range signers {
		sigs[i] = shares[j]
	}
	agg := sch.Aggregate(sigs)
	if agg == nil || !sch.VerifyAgg(signers, msg, agg) {
		for _, j := range signers {
			if !sch.Verify(j, msg, shares[j]) {
				delete(shares, j)
				e.bad[j]++
			}
		}
		e.checkQuorum(s, k)
		return
	}
	cert := &Cert{Group: e.group, Signers: signers, Agg: agg, Msg: msg}
	if k == KPrepare {
		in.prepared, in.prepCert = true, cert
		if !in.sentCom {
			in.sentCom = true
			share := sch.Sign(e.n.id, signBytes(KCommit, e.group, in.view, s, in.dig))
			m := &Msg{Kind: KCommit, From: e.n.id, Group: e.group, View: in.view, Slot: s, Dig: in.dig, Share: share, Size: 64 + sch.SigSize()}
			e.bcast(m, "proto")
			e.onShare(m)
		}
		return
	}
	in.committed, in.comCert = true, cert
	e.advanceCommit()
}

// advanceCommit hands committed slots to the global layer in slot order, so
// that every member derives the same global numbering, then executes.
func (e *Engine) advanceCommit() {
	if e.lastCom < e.lastExec {
		e.lastCom = e.lastExec
	}
	for {
		in := e.insts[e.lastCom+1]
		if in == nil || !in.committed {
			break
		}
		e.lastCom++
		e.n.gs.onInternalCommit(e.lastCom, in.val, in.comCert)
	}
	e.execute()
}

func (e *Engine) execute() {
	for {
		in := e.insts[e.lastExec+1]
		if in == nil || !in.committed {
			break
		}
		v := in.val
		if v.Kind == VGCommit && !e.n.gs.final[v.GSlot] && !e.execG[v.GSlot] {
			e.execWait = true
			return // wait for the global commit certificate
		}
		e.execWait = false
		e.lastExec++
		e.timeout = e.n.sys.cfg.ViewTimeout // progress: reset the doubled timeout
		e.n.sys.onExecute(e.n, v, in.val.Kind)
		d := v.Digest()
		e.state = sha256.Sum256(append(e.state[:], d[:]...))
		if e.lastExec%checkpointEvery == 0 {
			e.sendCheckpoint(e.lastExec)
		}
		for _, t := range v.Txs {
			delete(e.pending, t.ID)
			delete(e.proposed, t.ID)
		}
		if v.Kind == VGCommit {
			if e.n.gs.batch[v.GSlot] == nil {
				panic("VGCommit executed without its batch")
			}
			for _, t := range e.n.gs.batch[v.GSlot] {
				delete(e.pending, t.ID)
			}
		}
	}
	e.armTimer()
	if e.isLeader() {
		e.tryPropose(false)
	}
}

// ---- view change

func (e *Engine) hasWork() bool {
	if e.execWait {
		return true
	}
	for _, t := range e.pending {
		if !t.done {
			return true
		}
	}
	return false
}

// armTimer: PBFT's request timer. It runs while the replica has work it is
// waiting for, and restarts only when execution makes progress (not when new
// requests arrive), so a silent leader is suspected under any load.
func (e *Engine) armTimer() {
	if e.inVC {
		return
	}
	if !e.hasWork() {
		e.vcTimer++
		e.timerOn = false
		return
	}
	if e.timerOn && e.timerExec == e.lastExec && e.timerView == e.view {
		return // keep the running timer
	}
	e.vcTimer++
	e.timerOn, e.timerExec, e.timerView = true, e.lastExec, e.view
	gen, view, last := e.vcTimer, e.view, e.lastExec
	e.n.after(e.timeout, func() {
		if gen != e.vcTimer {
			return
		}
		e.timerOn = false
		if e.view == view && !e.inVC && e.lastExec == last && e.hasWork() {
			e.startViewChange(e.view + 1)
		} else {
			e.armTimer()
		}
	})
}

func (e *Engine) startViewChange(nv int) {
	if nv <= e.view && e.inVC {
		return
	}
	e.inVC = true
	e.timerOn = false
	e.view = nv
	e.n.sys.viewChanges++
	e.n.sys.tracef("node %d group %d starts view change to %d (lastExec %d)", e.n.id, e.group, nv, e.lastExec)
	var prep []*Prepared
	size := 64 + e.n.sys.scheme.SigSize()
	for s, in := range e.insts {
		if s > e.stable && in.val != nil && (in.prepared || in.committed) {
			p := &Prepared{Slot: s, View: in.view, Val: in.val, Cert: in.prepCert}
			if in.committed {
				p.ComCert = in.comCert
			}
			prep = append(prep, p)
			size += e.valSize(in.val) + e.n.sys.scheme.AggSize(e.q)
		}
	}
	d := sha256.Sum256(signBytes(KViewChange, e.group, nv, e.stable, [32]byte{}))
	sig := e.n.sys.scheme.Sign(e.n.id, signBytes(KViewChange, e.group, nv, e.stable, d))
	size += e.n.sys.scheme.AggSize(e.q) // stable-checkpoint proof
	m := &Msg{Kind: KViewChange, From: e.n.id, Group: e.group, View: nv, VCLast: e.stable, VCPrep: prep, Sig: sig, Dig: d, Size: size}
	e.bcast(m, "viewchange")
	e.onViewChange(m)
	e.timeout *= 2
	gen := e.vcTimer + 1
	e.vcTimer = gen
	e.n.after(e.timeout, func() {
		if gen == e.vcTimer && e.inVC && e.view == nv {
			e.startViewChange(nv + 1)
		}
	})
}

func (e *Engine) onViewChange(m *Msg) {
	if m.View < e.view || (m.View == e.view && !e.inVC) {
		return
	}
	if m.From != e.n.id && !e.n.sys.scheme.Verify(m.From, signBytes(KViewChange, e.group, m.View, m.VCLast, m.Dig), m.Sig) {
		return
	}
	if e.vcMsgs[m.View] == nil {
		e.vcMsgs[m.View] = map[int]*Msg{}
	}
	e.vcMsgs[m.View][m.From] = m
	// join a view change once f+1 members ask for it
	if m.View > e.view && len(e.vcMsgs[m.View]) >= e.f+1 {
		e.startViewChange(m.View)
	}
	if e.leaderOf(m.View) == e.n.id && e.view == m.View && e.inVC && len(e.vcMsgs[m.View]) >= e.q {
		e.sendNewView(m.View)
	}
}

func (e *Engine) sendNewView(nv int) {
	vcs := make([]*Msg, 0, e.q)
	for _, j := range e.members {
		if vm := e.vcMsgs[nv][j]; vm != nil && len(vcs) < e.q {
			vcs = append(vcs, vm)
		}
	}
	props := e.reproposals(vcs)
	size := 64 + e.n.sys.scheme.SigSize()
	for _, vm := range vcs {
		size += vm.Size
	}
	m := &Msg{Kind: KNewView, From: e.n.id, Group: e.group, View: nv, NVVCs: vcs, NVProp: props, Size: size}
	e.bcast(m, "viewchange")
	e.enterView(nv, props)
}

// reproposals: for every slot above the lowest executed slot in the quorum,
// re-propose the value prepared in the highest view, or an empty value.
func (e *Engine) reproposals(vcs []*Msg) []*Prepared {
	minS, maxS := 0, 0
	best := map[int]*Prepared{}
	for _, vm := range vcs {
		if vm.VCLast > minS {
			minS = vm.VCLast
		}
		for _, p := range vm.VCPrep {
			if p.Slot > maxS {
				maxS = p.Slot
			}
			b := best[p.Slot]
			switch {
			case b == nil:
				best[p.Slot] = p
			case b.ComCert != nil:
			case p.ComCert != nil || p.View > b.View:
				best[p.Slot] = p
			}
		}
	}
	var out []*Prepared
	for s := minS + 1; s <= maxS; s++ {
		if b := best[s]; b != nil && b.Val != nil {
			out = append(out, &Prepared{Slot: s, View: b.View, Val: b.Val, ComCert: b.ComCert})
		} else {
			out = append(out, &Prepared{Slot: s, Val: &Value{Kind: VNull}})
		}
	}
	return out
}

func (e *Engine) onNewView(m *Msg) {
	if m.View < e.view || m.From != e.leaderOf(m.View) || (m.View == e.view && !e.inVC) {
		return
	}
	if len(m.NVVCs) < e.q {
		return
	}
	sch := e.n.sys.scheme
	for _, vm := range m.NVVCs {
		if vm.From != e.n.id && !sch.Verify(vm.From, signBytes(KViewChange, e.group, vm.View, vm.VCLast, vm.Dig), vm.Sig) {
			return
		}
		for _, p := range vm.VCPrep {
			if p.Cert != nil && !e.n.sys.verifyCert(p.Cert) {
				return
			}
			if p.ComCert != nil && !e.n.sys.verifyCert(p.ComCert) {
				return
			}
		}
	}
	e.enterView(m.View, e.reproposals(m.NVVCs))
}

func (e *Engine) enterView(nv int, props []*Prepared) {
	e.view = nv
	e.inVC = false
	for s, in := range e.insts {
		if !in.committed && s > e.lastExec {
			in.view = -1
			in.prepared = false
			in.sentCom = false
		}
	}
	e.proposed = map[int]bool{}
	maxS := e.lastExec
	for _, p := range props {
		if p.Slot > maxS {
			maxS = p.Slot
		}
	}
	for s, in := range e.insts {
		if s > maxS && !in.committed {
			// forget old-view proposals, keep votes already received for
			// this or later views (they are keyed by view)
			in.val, in.view, in.prepared, in.prepCert, in.sentCom = nil, -1, false, nil, false
		}
	}
	if cp := e.vcStable(nv); cp > maxS {
		maxS = cp
	}
	e.nextSlot = maxS + 1
	if cp := e.vcStable(nv); cp > e.lastExec {
		e.requestFetch(e.leaderOf(nv), cp)
	}
	e.n.sys.onNewLeader(e.n, e.group, e.leaderOf(nv))
	viaCert := false
	for _, p := range props {
		in := e.inst(p.Slot)
		if in.committed || p.Slot <= e.lastExec {
			continue
		}
		if p.ComCert != nil && e.certMatches(p) {
			// already committed by a quorum: adopt it without a new round
			in.view, in.val, in.dig = nv, p.Val, p.Val.Digest()
			in.committed, in.comCert, in.prepared = true, p.ComCert, true
			viaCert = true
			continue
		}
		v := p.Val
		for _, t := range v.Txs {
			e.proposed[t.ID] = true
		}
		e.acceptPrePrepare(p.Slot, nv, v, v.Digest(), e.leaderOf(nv))
	}
	if viaCert {
		e.advanceCommit()
	}
	// replay buffered messages for this view; keep those for later views
	fut := e.future
	e.future = nil
	for _, m := range fut {
		if m.View >= e.view {
			e.onMsg(m)
		}
	}
	if e.isLeader() {
		e.n.gs.onBecomeLeader()
	}
	e.armTimer()
	if e.isLeader() {
		e.tryPropose(true)
	}
}

// ---- checkpoints and state transfer

func (e *Engine) vcStable(nv int) int {
	m := 0
	for _, vm := range e.vcMsgs[nv] {
		if vm.VCLast > m {
			m = vm.VCLast
		}
	}
	return m
}

func (e *Engine) sendCheckpoint(s int) {
	sig := e.n.sys.scheme.Sign(e.n.id, signBytes(KCheckpoint, e.group, 0, s, e.state))
	m := &Msg{Kind: KCheckpoint, From: e.n.id, Group: e.group, Slot: s, Dig: e.state, Sig: sig, Size: 64 + e.n.sys.scheme.SigSize()}
	e.bcast(m, "checkpoint")
	e.onCheckpoint(m)
}

func (e *Engine) onCheckpoint(m *Msg) {
	if m.Slot <= e.stable {
		return
	}
	if m.From != e.n.id && !e.n.sys.scheme.Verify(m.From, signBytes(KCheckpoint, e.group, 0, m.Slot, m.Dig), m.Sig) {
		return
	}
	if e.cpVotes[m.Slot] == nil {
		e.cpVotes[m.Slot] = map[[32]byte]map[int]bool{}
	}
	if e.cpVotes[m.Slot][m.Dig] == nil {
		e.cpVotes[m.Slot][m.Dig] = map[int]bool{}
	}
	e.cpVotes[m.Slot][m.Dig][m.From] = true
	if len(e.cpVotes[m.Slot][m.Dig]) < e.q {
		return
	}
	e.stable = m.Slot
	for s := range e.cpVotes {
		if s <= e.stable {
			delete(e.cpVotes, s)
		}
	}
	// garbage-collect old instances, keeping a margin for state transfer
	for s := range e.insts {
		if s <= e.lastExec && s <= e.stable-8*checkpointEvery {
			delete(e.insts, s)
		}
	}
	if e.lastExec < e.stable {
		e.requestFetch(m.From, e.stable)
	}
}

func (e *Engine) requestFetch(from, upto int) {
	if e.fetching || from == e.n.id {
		return
	}
	e.fetching = true
	e.n.send(from, &Msg{Kind: KFetch, From: e.n.id, Group: e.group, Slot: e.lastExec, VCLast: upto, Size: 64}, "statetransfer")
	e.n.after(e.n.sys.cfg.ViewTimeout, func() { e.fetching = false })
}

func (e *Engine) onFetch(m *Msg) {
	var out []*Prepared
	size := 64
	for s := m.Slot + 1; s <= e.lastCom; s++ {
		in := e.insts[s]
		if in == nil || !in.committed {
			break
		}
		out = append(out, &Prepared{Slot: s, View: in.view, Val: in.val, ComCert: in.comCert})
		size += e.valSize(in.val) + e.n.sys.scheme.AggSize(e.q)
	}
	e.n.send(m.From, &Msg{Kind: KFetchReply, From: e.n.id, Group: e.group, VCPrep: out, Size: size}, "statetransfer")
}

// certMatches: a commit certificate is accepted for slot s only if it signs
// exactly (commit, group, view, s, digest of the value).
func (e *Engine) certMatches(p *Prepared) bool {
	if p.ComCert == nil || p.Val == nil {
		return false
	}
	want := signBytes(KCommit, e.group, p.View, p.Slot, p.Val.Digest())
	if string(want) != string(p.ComCert.Msg) || p.ComCert.Group != e.group || len(p.ComCert.Signers) < e.q {
		return false
	}
	return e.n.sys.verifyCert(p.ComCert)
}

func (e *Engine) onFetchReply(m *Msg) {
	e.fetching = false
	got := false
	for _, p := range m.VCPrep {
		in := e.inst(p.Slot)
		if in.committed || p.Slot <= e.lastExec || !e.certMatches(p) {
			continue
		}
		in.view, in.val, in.dig = p.View, p.Val, p.Val.Digest()
		in.committed, in.comCert, in.prepared = true, p.ComCert, true
		got = true
	}
	if got {
		e.advanceCommit()
	}
}
