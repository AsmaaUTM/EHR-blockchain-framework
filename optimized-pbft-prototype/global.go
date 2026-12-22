package main


// Global level: a PBFT instance among the g groups, in which each group acts
// as one replica. A group "sends" a global message only after agreeing on it
// internally (a VGPre, VGPrep or VGCommit value); the message then carries
// that group's commit certificate. Every member tracks the global state, so a
// new leader can take over the group's global duties after a view change.

type GKind int

const (
	GPre GKind = iota
	GPrep
	GCom
)

type GMsg struct {
	Kind  GKind
	Group int
	GSlot int
	GDig  [32]byte
	Txs   []*Tx
	Cert  *Cert   // the sending group's certificate for this step
	Certs []*Cert // KFinal: Q commit certificates
}

type GState struct {
	n        *Node
	coord    bool // this group coordinates cross-group batches
	nextG    int
	batch    map[int][]*Tx
	dig      map[int][32]byte
	preCert  map[int]*Cert
	prep     map[int]map[int]*Cert // sG -> group -> cert
	com      map[int]map[int]*Cert
	sentPrep map[int]bool // own group's prepare step queued/agreed
	sentCom  map[int]bool
	myCert   map[int]map[GKind]*Cert // own group's certificates per step
	final    map[int]bool
	finCerts map[int][]*Cert
	leaders  []int // known current leader of each group
	slotG    map[int]int // coordinator: internal slot -> global slot
	nextCom  int         // leader: next global slot whose COMMIT step to propose
}

func newGState(n *Node, coord bool, g int, firstLeaders []int) *GState {
	ls := append([]int{}, firstLeaders...)
	return &GState{n: n, coord: coord, nextG: 1, batch: map[int][]*Tx{}, dig: map[int][32]byte{},
		preCert: map[int]*Cert{}, prep: map[int]map[int]*Cert{}, com: map[int]map[int]*Cert{},
		sentPrep: map[int]bool{}, sentCom: map[int]bool{}, myCert: map[int]map[GKind]*Cert{},
		final: map[int]bool{}, finCerts: map[int][]*Cert{}, leaders: ls, slotG: map[int]int{}, nextCom: 1}
}

func (gs *GState) coordinates() bool { return gs.coord }
func (gs *GState) G() int            { return len(gs.n.sys.groups) }
func (gs *GState) Q() int {
	g := gs.G()
	F := (g - 1) / 3
	return (g + F + 2) / 2
}

func (gs *GState) isLeader() bool { return gs.n.eng.isLeader() }

func (gs *GState) keepCert(sG int, k GKind, c *Cert) {
	if gs.myCert[sG] == nil {
		gs.myCert[sG] = map[GKind]*Cert{}
	}
	gs.myCert[sG][k] = c
}

// onInternalCommit runs at every member when its group commits a slot.
func (gs *GState) onInternalCommit(slot int, v *Value, c *Cert) {
	if gs.G() < 2 {
		return
	}
	g := gs.n.group
	switch v.Kind {
	case VGPre:
		sG := gs.nextGFor(slot)
		gs.batch[sG] = v.Txs
		gs.dig[sG] = batchDigest(v.Txs)
		gs.preCert[sG] = c
		gs.keepCert(sG, GPre, c)
		gs.addPrep(sG, g, c) // the coordinator's pre-prepare counts as its prepare
		if gs.isLeader() {
			gs.sendGlobal(GPre, sG, c, v.Txs)
			gs.sendGlobal(GPrep, sG, c, nil)
		}
	case VGPrep:
		gs.batch[v.GSlot] = v.Txs
		gs.dig[v.GSlot] = v.GDig
		gs.keepCert(v.GSlot, GPrep, c)
		gs.addPrep(v.GSlot, g, c)
		if gs.isLeader() {
			gs.sendGlobal(GPrep, v.GSlot, c, nil)
		}
	case VGCommit:
		if len(v.Txs) > 0 && gs.batch[v.GSlot] == nil {
			gs.batch[v.GSlot] = v.Txs
			gs.dig[v.GSlot] = v.GDig
		}
		gs.keepCert(v.GSlot, GCom, c)
		gs.addCom(v.GSlot, g, c)
		if gs.isLeader() {
			gs.sendGlobal(GCom, v.GSlot, c, nil)
		}
	}
}

// Global slots are assigned in the order in which the coordinating group
// commits its VGPre values; every member derives the same numbering.
func (gs *GState) nextGFor(slot int) int {
	if sG, ok := gs.slotG[slot]; ok {
		return sG
	}
	sG := gs.nextG
	gs.nextG++
	gs.slotG[slot] = sG
	return sG
}

func (gs *GState) sendGlobal(k GKind, sG int, c *Cert, txs []*Tx) {
	sys := gs.n.sys
	size := 96 + sys.scheme.AggSize(len(c.Signers)) + len(txs)*sys.cfg.TxSize
	for grp, l := range gs.leaders {
		if grp == gs.n.group {
			continue
		}
		gs.n.send(l, &Msg{Kind: KGlobal, From: gs.n.id, Group: gs.n.group, Size: size,
			G: &GMsg{Kind: k, Group: gs.n.group, GSlot: sG, GDig: gs.dig[sG], Txs: txs, Cert: c}}, "proto")
	}
}

func (gs *GState) onGlobal(m *Msg) {
	if m.Kind == KAnnounce {
		gs.leaders[m.Group] = m.From
		if gs.isLeader() {
			gs.resendTo(m.From)
		}
		return
	}
	gm := m.G
	if gm.Cert == nil || !gs.n.sys.verifyCert(gm.Cert) || gm.Cert.Group != gm.Group {
		return
	}
	switch gm.Kind {
	case GPre:
		if _, ok := gs.batch[gm.GSlot]; !ok {
			gs.batch[gm.GSlot] = gm.Txs
			gs.dig[gm.GSlot] = batchDigest(gm.Txs)
			gs.preCert[gm.GSlot] = gm.Cert
		}
		gs.addPrep(gm.GSlot, gm.Group, gm.Cert)
		gs.maybePrepare(gm.GSlot)
	case GPrep:
		gs.addPrep(gm.GSlot, gm.Group, gm.Cert)
	case GCom:
		gs.addCom(gm.GSlot, gm.Group, gm.Cert)
	}
}

// maybePrepare: a non-coordinating group agrees on its global PREPARE once it
// holds the certified pre-prepare.
func (gs *GState) maybePrepare(sG int) {
	if gs.coord || gs.sentPrep[sG] || gs.preCert[sG] == nil || !gs.isLeader() {
		return
	}
	gs.sentPrep[sG] = true
	e := gs.n.eng
	e.gQueue = append(e.gQueue, &Value{Kind: VGPrep, GSlot: sG, GDig: gs.dig[sG], Txs: gs.batch[sG], JCerts: []*Cert{gs.preCert[sG]}})
	e.tryPropose(false)
}

func (gs *GState) addPrep(sG, grp int, c *Cert) {
	if gs.prep[sG] == nil {
		gs.prep[sG] = map[int]*Cert{}
	}
	gs.prep[sG][grp] = c
	gs.maybeCommit()
}

// maybeCommit: with Q certified prepares, the group agrees on its global
// COMMIT. Commit steps are proposed in global-slot order.
func (gs *GState) maybeCommit() {
	if !gs.isLeader() {
		return
	}
	// COMMIT steps are proposed in contiguous global-slot order, so every
	// group places the cross-group batches in the same order in its log.
	for ; ; gs.nextCom++ {
		sG := gs.nextCom
		if gs.sentCom[sG] || gs.myCert[sG][GCom] != nil {
			continue
		}
		if gs.batch[sG] == nil || (len(gs.prep[sG]) < gs.Q() && !gs.final[sG]) {
			return
		}
		gs.sentCom[sG] = true
		// justification: Q certified prepares, or the final certificate when
		// the global decision was reached without this group (it must still
		// place the batch in its own log)
		certs := make([]*Cert, 0, gs.Q())
		if len(gs.prep[sG]) < gs.Q() {
			certs = append(certs, gs.finCerts[sG]...)
		} else {
			for _, c := range gs.prep[sG] {
				if len(certs) < gs.Q() {
					certs = append(certs, c)
				}
			}
		}
		e := gs.n.eng
		v := &Value{Kind: VGCommit, GSlot: sG, GDig: gs.dig[sG], JCerts: certs}
		if gs.myCert[sG][GPrep] == nil && gs.myCert[sG][GPre] == nil {
			v.Txs = gs.batch[sG] // the group never agreed on this batch: carry it
		}
		e.gQueue = append(e.gQueue, v)
		e.tryPropose(false)
	}
}

func (gs *GState) addCom(sG, grp int, c *Cert) {
	if gs.com[sG] == nil {
		gs.com[sG] = map[int]*Cert{}
	}
	gs.com[sG][grp] = c
	if gs.final[sG] || len(gs.com[sG]) < gs.Q() || !gs.isLeader() {
		return
	}
	certs := make([]*Cert, 0, gs.Q())
	for _, cc := range gs.com[sG] {
		if len(certs) < gs.Q() {
			certs = append(certs, cc)
		}
	}
	gs.setFinal(sG, certs)
	sys := gs.n.sys
	size := 64
	for _, cc := range certs {
		size += 16 + sys.scheme.AggSize(len(cc.Signers))
	}
	for _, j := range gs.n.eng.members {
		gs.n.send(j, &Msg{Kind: KFinal, From: gs.n.id, Group: gs.n.group, Size: size,
			G: &GMsg{GSlot: sG, GDig: gs.dig[sG], Certs: certs}}, "proto")
	}
}

func (gs *GState) setFinal(sG int, certs []*Cert) {
	gs.final[sG] = true
	gs.finCerts[sG] = certs
	gs.n.eng.execute()
	gs.maybeCommit()
}

func (gs *GState) onFinal(m *Msg) {
	gm := m.G
	if gs.final[gm.GSlot] || len(gm.Certs) < gs.Q() {
		return
	}
	for _, c := range gm.Certs {
		if !gs.n.sys.verifyCert(c) {
			return
		}
	}
	gs.setFinal(gm.GSlot, gm.Certs)
}

// onBecomeLeader: a new leader announces itself to the other leaders, re-sends
// its group's certified global messages that are not final yet, delivers
// known final certificates, and resumes pending global steps.
func (gs *GState) onBecomeLeader() {
	if gs.G() < 2 {
		return
	}
	gs.leaders[gs.n.group] = gs.n.id
	for grp, l := range gs.leaders {
		if grp != gs.n.group {
			gs.n.send(l, &Msg{Kind: KAnnounce, From: gs.n.id, Group: gs.n.group, Size: 64}, "viewchange")
		}
	}
	for sG, byKind := range gs.myCert {
		if gs.final[sG] {
			continue
		}
		for k, c := range byKind {
			var txs []*Tx
			if k == GPre {
				txs = gs.batch[sG]
			}
			gs.sendGlobal(k, sG, c, txs)
			if k == GPre {
				gs.sendGlobal(GPrep, sG, c, nil)
			}
		}
	}
	for sG := range gs.preCert {
		if !gs.coord && gs.myCert[sG][GPrep] == nil {
			gs.sentPrep[sG] = false
			gs.maybePrepare(sG)
		}
	}
	gs.nextCom = 1
	for sG := range gs.prep {
		if gs.myCert[sG][GCom] == nil && !gs.final[sG] {
			gs.sentCom[sG] = false
		}
	}
	gs.maybeCommit()
}

func (gs *GState) resendTo(to int) {
	sys := gs.n.sys
	for sG, byKind := range gs.myCert {
		if gs.final[sG] && len(gs.com[sG]) >= gs.Q() {
			// still useful to the new leader if it lacks the final certificate
		}
		for k, c := range byKind {
			var txs []*Tx
			if k == GPre {
				txs = gs.batch[sG]
			}
			size := 96 + sys.scheme.AggSize(len(c.Signers)) + len(txs)*sys.cfg.TxSize
			gs.n.send(to, &Msg{Kind: KGlobal, From: gs.n.id, Group: gs.n.group, Size: size,
				G: &GMsg{Kind: k, Group: gs.n.group, GSlot: sG, GDig: gs.dig[sG], Txs: txs, Cert: c}}, "viewchange")
		}
	}
}
