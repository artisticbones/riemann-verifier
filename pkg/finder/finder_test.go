package finder_test

import (
	"math"
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/finder"
)

func TestFirstFiveRiemannZeros(t *testing.T) {
	// 前 5 个黎曼 ζ 函数非平凡零点的已知虚部
	expected := []float64{
		14.1347251417,
		21.0220396388,
		25.0108575801,
		30.4248761259,
		32.9350615877,
	}

	got := finder.FindZeros(10.0, 35.0, 0.25, 1e-8, 4)
	if len(got) != len(expected) {
		t.Fatalf("expected %d zeros, got %d: %v", len(expected), len(got), got)
	}

	for i, want := range expected {
		if math.Abs(got[i]-want) > 1e-6 {
			t.Errorf("zero[%d]: want %.9f, got %.9f (diff=%.2e)", i, want, got[i], math.Abs(got[i]-want))
		}
	}
}
