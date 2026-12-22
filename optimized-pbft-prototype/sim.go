package main

// Discrete-event core. Protocol code and cryptography run for real; the
// network and the clock are virtual. Each node has its own virtual CPU: the
// real time a handler takes (signing, verifying, hashing, bookkeeping) is
// charged to that node, so CPU contention per node is modeled without
// needing one physical core per node.

import (
	"container/heap"
	"time"
)

type Time = time.Duration

type event struct {
	at  Time
	seq uint64
	fn  func()
}

type evHeap []*event

func (h evHeap) Len() int { return len(h) }
func (h evHeap) Less(i, j int) bool {
	if h[i].at != h[j].at {
		return h[i].at < h[j].at
	}
	return h[i].seq < h[j].seq
}
func (h evHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *evHeap) Push(x interface{}) { *h = append(*h, x.(*event)) }
func (h *evHeap) Pop() interface{} {
	old := *h
	n := len(old)
	e := old[n-1]
	*h = old[:n-1]
	return e
}

type Sim struct {
	now Time
	h   evHeap
	seq uint64
}

func (s *Sim) At(t Time, fn func()) {
	if t < s.now {
		t = s.now
	}
	s.seq++
	heap.Push(&s.h, &event{at: t, seq: s.seq, fn: fn})
}

func (s *Sim) Run(until Time) {
	for len(s.h) > 0 {
		e := heap.Pop(&s.h).(*event)
		if e.at > until {
			s.now = until
			return
		}
		s.now = e.at
		e.fn()
	}
}
