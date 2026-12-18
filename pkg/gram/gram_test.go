package gram_test

import (
	"math"
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/gram"
	"github.com/artisticbones/riemann-verifier/pkg/theta"
	"github.com/artisticbones/riemann-verifier/pkg/zeta"
)

func TestGramPoint(t *testing.T) {
	// 参考值由 Γ 函数的欧拉极限公式配合 Richardson 外推独立计算。
	for _, tc := range []struct {
		n    int
		want float64
	}{
		{0, 17.845599540411},
		{1, 23.170282701246},
		{126, 282.454720823462},
		{1000, 1421.25638903275},
	} {
		got := gram.GramPoint(tc.n)
		if math.IsNaN(got) || math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("GramPoint(%d) = %.15g, want %.15g", tc.n, got, tc.want)
		}
	}
}

func TestGramPointSequence(t *testing.T) {
	prev := 0.0
	for n := 0; n <= 1000; n++ {
		g := gram.GramPoint(n)
		if !(g > prev) {
			t.Fatalf("g_%d = %g, want > %g", n, g, prev)
		}
		diff := theta.Theta(g) - float64(n)*math.Pi
		if math.IsNaN(diff) || math.Abs(diff) > 1e-9 {
			t.Fatalf("theta(g_%d) - %d*pi = %g", n, n, diff)
		}
		prev = g
	}
}

func TestFirstGramLawFailure(t *testing.T) {
	for n := 0; n < 126; n++ {
		if !gram.IsGoodGramPoint(n) {
			t.Fatalf("Gram's law failed early at g_%d", n)
		}
	}
	if z := zeta.Z(gram.GramPoint(126)); !(z < 0) {
		t.Fatalf("Z(g_126) = %g, want a negative value", z)
	}
	if gram.IsGoodGramPoint(126) {
		t.Error("Gram's law should fail at g_126")
	}
	if !gram.IsGoodGramPoint(127) {
		t.Error("Gram's law should hold at g_127")
	}
}

func TestOddGramLawFailure(t *testing.T) {
	// Z(g_211) ≈ 0.38289，奇数下标要求 Z 为负。
	if gram.IsGoodGramPoint(211) {
		t.Error("Gram's law should fail at g_211")
	}
}

func TestNegativeIndex(t *testing.T) {
	if g := gram.GramPoint(-1); !math.IsNaN(g) {
		t.Errorf("GramPoint(-1) = %g, want NaN", g)
	}
	if gram.IsGoodGramPoint(-1) {
		t.Error("IsGoodGramPoint(-1) = true, want false")
	}
}
