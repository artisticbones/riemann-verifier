package gram

import (
	"math"

	"github.com/artisticbones/riemann-verifier/pkg/root"
	"github.com/artisticbones/riemann-verifier/pkg/theta"
	"github.com/artisticbones/riemann-verifier/pkg/zeta"
)

// GramPoint 计算第 n 个格拉姆点 g_n（n >= 0），满足 θ(g_n) = n * π。
// n < 0 时返回 NaN。
func GramPoint(n int) float64 {
	if n < 0 {
		return math.NaN()
	}

	target := float64(n) * math.Pi
	f := func(t float64) float64 { return theta.Theta(t) - target }

	// θ(10) < 0，且此后 θ 单调递增。从这里开始搜索可避开 θ(0) = 0。
	lo, hi := 10.0, 20.0
	for f(hi) < 0 {
		lo, hi = hi, 2*hi
	}
	g, err := root.Bisect(f, lo, hi, 1e-12)
	if err != nil {
		return math.NaN()
	}
	return g
}

// IsGoodGramPoint 判断 g_n 是否满足格拉姆定律：(-1)^n * Z(g_n) > 0。
func IsGoodGramPoint(n int) bool {
	z := zeta.Z(GramPoint(n))
	if n%2 != 0 {
		return z < 0
	}
	return z > 0
}
