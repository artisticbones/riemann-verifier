package theta_test

import (
	"math"
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/theta"
)

func TestTheta(t *testing.T) {
	// 用高精度欧拉极限公式计算参考值。第 0 个 Gram 点和 t = 1e6 的值
	// 取自 https://mpmath.org/doc/current/functions/zeta.html#mpmath.siegeltheta
	for _, tc := range []struct{ t, want float64 }{
		{1, -1.7675479528122904},
		{6, -3.5275739709413700},
		{10, -3.0670743962898953},
		{14.134725, -1.7286703041172765},
		{15.99, -0.9183746352398495},
		{16, -0.9137034546555065},
		{17.84559954041086, 0},
		{100, 87.97216523178722},
		{1e6, 5488816.35307840344488},
	} {
		got := theta.Theta(tc.t)
		if diff := math.Abs(got - tc.want); math.IsNaN(got) || diff >= 1e-9 {
			t.Errorf("Theta(%g) = %.17g, want %.17g (diff=%.2e)", tc.t, got, tc.want, diff)
		}
	}
}
