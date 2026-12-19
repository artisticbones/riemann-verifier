package lehmer_test

import (
	"math"
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/lehmer"
)

func TestRefineBlockIsolatesFirstLehmerPair(t *testing.T) {
	// Zeros #6709 (~7005.06288) and #6710 (~7005.10056) form the famous first Lehmer pair.
	zeros, err := lehmer.RefineBlock(7004.5, 7005.6, 2, 1e-8)
	if err != nil {
		t.Fatalf("RefineBlock unexpected error: %v", err)
	}
	if len(zeros) < 2 {
		t.Fatalf("expected at least 2 zeros isolating the Lehmer pair, got %v", zeros)
	}

	foundPair := false
	for i := 0; i+1 < len(zeros); i++ {
		if math.Abs(zeros[i]-7005.06288) < 1e-4 && math.Abs(zeros[i+1]-7005.10056) < 1e-4 {
			foundPair = true
			break
		}
	}
	if !foundPair {
		t.Fatalf("failed to isolate Lehmer pair (7005.06288, 7005.10056) in %v", zeros)
	}
}

func TestFindClosestPairsDetectsLehmerPeak(t *testing.T) {
	zeros := []float64{
		7004.100000,
		7005.062866,
		7005.100565,
		7006.200000,
	}
	pairs := lehmer.FindClosestPairs(zeros, 2)
	if len(pairs) != 2 {
		t.Fatalf("expected 2 pairs, got %d", len(pairs))
	}
	p := pairs[0]
	if p.Index != 1 {
		t.Fatalf("closest pair index = %d, want 1", p.Index)
	}
	if math.Abs(p.Gap-0.037699) > 1e-4 {
		t.Fatalf("closest pair gap = %.6f, want ~0.037699", p.Gap)
	}
	// Between the first Lehmer pair, max |Z(t)| is famously tiny (~0.00397).
	if !(p.PeakAbsZ > 0 && p.PeakAbsZ < 0.01) {
		t.Fatalf("expected tiny Lehmer peak 0 < PeakAbsZ < 0.01, got %.6f", p.PeakAbsZ)
	}
}
