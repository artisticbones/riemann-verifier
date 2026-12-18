package turing_test

import (
	"math"
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/finder"
	"github.com/artisticbones/riemann-verifier/pkg/turing"
)

func TestFirstThousandRiemannZeros(t *testing.T) {
	// 前 1000 个零点全部位于 [10, 1420] 内，第 1000 个零点约 1419.422480946
	zeros := finder.FindZeros(10.0, 1420.0, 0.1, 1e-7, 4)
	if len(zeros) != 1000 {
		t.Fatalf("expected exactly 1000 zeros in [10, 1420], got %d", len(zeros))
	}

	want1000 := 1419.422480946
	if math.Abs(zeros[999]-want1000) > 1e-4 {
		t.Fatalf("zero[999]: want %.6f, got %.6f", want1000, zeros[999])
	}

	count, ok, err := turing.VerifyRange(zeros, 1420.0)
	if err != nil {
		t.Fatalf("turing verify error: %v", err)
	}
	if !ok || count != 1000 {
		t.Fatalf("turing verification failed: ok=%v, count=%d", ok, count)
	}
}
