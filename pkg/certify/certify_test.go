package certify_test

import (
	"math"
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/certify"
)

func TestCertifyFirstTenThousandZeros(t *testing.T) {
	rep, err := certify.CertifyRange(9878.0, 4)
	if err != nil {
		t.Fatalf("CertifyRange(9878.0, 4) error: %v", err)
	}
	if !rep.Certified {
		t.Fatalf("expected Certified=true, got %+v", rep)
	}
	if rep.ZeroCount != 10000 {
		t.Fatalf("ZeroCount = %d, want 10000", rep.ZeroCount)
	}
	if math.Abs(rep.LastZero-9877.782654) > 1e-4 {
		t.Fatalf("LastZero = %.6f, want ~9877.782654", rep.LastZero)
	}
	if rep.MaxBlockLength < 2 {
		t.Fatalf("MaxBlockLength = %d, want >= 2", rep.MaxBlockLength)
	}
	if rep.GramFailures < 42 {
		t.Fatalf("GramFailures = %d, want >= 42", rep.GramFailures)
	}
	// First Lehmer pair is at 0-based index 6708 (zeros #6709 and #6710).
	if rep.ClosestPair.Index != 6708 {
		t.Fatalf("ClosestPair.Index = %d, want 6708 (%+v)", rep.ClosestPair.Index, rep.ClosestPair)
	}
	if math.Abs(rep.ClosestPair.Gap-0.0377) > 1e-3 {
		t.Fatalf("ClosestPair.Gap = %.6f, want ~0.0377", rep.ClosestPair.Gap)
	}
	if !(rep.ClosestPair.PeakAbsZ > 0 && rep.ClosestPair.PeakAbsZ < 0.01) {
		t.Fatalf("ClosestPair.PeakAbsZ = %.6f, want in (0, 0.01)", rep.ClosestPair.PeakAbsZ)
	}
}
