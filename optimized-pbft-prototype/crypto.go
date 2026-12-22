package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
)

// Scheme is the signature layer. Shares on the same message can be
// aggregated into a certificate that is verified against the signer set.
// With Ed25519 (standard library) a certificate is the list of signatures
// and verification is linear in the number of signers. With BLS12-381
// (build tag "blst", crypto_blst.go) a certificate is one 48-byte aggregate
// verified with one pairing check.
type Scheme interface {
	Name() string
	Setup(n int, seed int64)
	Sign(signer int, msg []byte) []byte
	Verify(signer int, msg, sig []byte) bool
	Aggregate(sigs [][]byte) []byte
	VerifyAgg(signers []int, msg, agg []byte) bool
	SigSize() int
	AggSize(k int) int
}

func newScheme(name string) Scheme {
	if name == "bls" {
		if s := newBLS(); s != nil {
			return s
		}
		panic("this binary was built without BLS support: rebuild with -tags blst")
	}
	return &edScheme{}
}

// ---- Ed25519 (standard library) ----

type edScheme struct {
	priv []ed25519.PrivateKey
	pub  []ed25519.PublicKey
}

func (e *edScheme) Name() string { return "ed25519" }

func (e *edScheme) Setup(n int, seed int64) {
	e.priv = make([]ed25519.PrivateKey, n)
	e.pub = make([]ed25519.PublicKey, n)
	for i := 0; i < n; i++ {
		var s [32]byte
		binary.LittleEndian.PutUint64(s[:], uint64(seed))
		binary.LittleEndian.PutUint64(s[8:], uint64(i+1))
		h := sha256.Sum256(s[:])
		e.priv[i] = ed25519.NewKeyFromSeed(h[:])
		e.pub[i] = e.priv[i].Public().(ed25519.PublicKey)
	}
}

func (e *edScheme) Sign(i int, msg []byte) []byte { return ed25519.Sign(e.priv[i], msg) }

func (e *edScheme) Verify(i int, msg, sig []byte) bool {
	return len(sig) == ed25519.SignatureSize && ed25519.Verify(e.pub[i], msg, sig)
}

func (e *edScheme) Aggregate(sigs [][]byte) []byte {
	out := make([]byte, 0, len(sigs)*ed25519.SignatureSize)
	for _, s := range sigs {
		out = append(out, s...)
	}
	return out
}

func (e *edScheme) VerifyAgg(signers []int, msg, agg []byte) bool {
	if len(agg) != len(signers)*ed25519.SignatureSize {
		return false
	}
	for k, i := range signers {
		if !ed25519.Verify(e.pub[i], msg, agg[k*64:(k+1)*64]) {
			return false
		}
	}
	return true
}

func (e *edScheme) SigSize() int      { return 64 }
func (e *edScheme) AggSize(k int) int { return 64 * k }
