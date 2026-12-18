package zeta_test

import (
	"math"
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/zeta"
)

func TestZFirstFiveZeros(t *testing.T) {
	for _, height := range []float64{
		14.1347251417,
		21.0220396388,
		25.0108575801,
		30.4248761259,
		32.9350615877,
	} {
		got := zeta.Z(height)
		t.Logf("|Z(%.10f)| = %.3e", height, math.Abs(got))
		if math.IsNaN(got) || math.Abs(got) >= 1e-5 {
			t.Errorf("Z(%.10f) = %.12g, want |Z| < 1e-5", height, got)
		}
	}
}

func TestZ(t *testing.T) {
	// 参考值用欧拉-麦克劳林公式独立计算。8π 处主和项数从 1 增至 2。
	for _, tc := range []struct{ height, want float64 }{
		{-20, 1.1478424121851976},
		{0, -1.4603545088095868},
		{10, -1.5491945461810224},
		{15, 0.7199423913421371},
		{math.Nextafter(8*math.Pi, 0), 0.169649142143705},
		{8 * math.Pi, 0.169649142143705},
		{32, -0.8668041927349912},
		{100, 2.6926970566644632},
		{10000, -0.3413947242312086},
	} {
		got := zeta.Z(tc.height)
		if math.IsNaN(got) || math.Abs(got-tc.want) >= 1e-7 {
			t.Errorf("Z(%g) = %.17g, want %.17g", tc.height, got, tc.want)
		}
	}
}

func TestZNonFinite(t *testing.T) {
	for _, height := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got := zeta.Z(height); !math.IsNaN(got) {
			t.Errorf("Z(%g) = %g, want NaN", height, got)
		}
	}
}
