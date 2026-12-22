//go:build !blst

package main

func newBLS() Scheme { return nil }
