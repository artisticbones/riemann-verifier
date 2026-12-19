// Package certify runs concurrent Gram-block adaptive scanning and Turing certification.
package certify

import (
	"errors"

	"github.com/artisticbones/riemann-verifier/pkg/lehmer"
)

// Report summarizes a certified range scan of Riemann zeta nontrivial zeros.
type Report struct {
	Height         float64
	ZeroCount      int
	LastZero       float64
	BlockCount     int
	MaxBlockLength int
	GramFailures   int
	ClosestPair    lehmer.Pair
	Certified      bool
}

// CertifyRange concurrently locates and certifies all nontrivial zeros in [0, tMax].
func CertifyRange(tMax float64, workers int) (*Report, error) {
	return nil, errors.New("certify: not implemented")
}
