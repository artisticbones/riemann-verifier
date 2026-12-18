package zeta

import (
	"math"
	"math/cmplx"

	"github.com/artisticbones/riemann-verifier/pkg/theta"
)

// Z 计算黎曼-西格尔实值函数 Z(t)，其零点与 ζ(1/2 + it) 的零点完全一致。
// 要求使用主和项 + 黎曼-西格尔余项（至少 C0 项），误差 < 1e-7。
func Z(t float64) float64 {
	t = math.Abs(t) // Z 是偶函数。
	if math.IsNaN(t) || math.IsInf(t, 0) {
		return math.NaN()
	}

	phase := theta.Theta(t)
	m := int(math.Sqrt(t / (2 * math.Pi)))
	var sum float64
	for n := 1; n <= m; n++ {
		x := float64(n)
		sum += math.Cos(phase-t*math.Log(x)) / math.Sqrt(x)
	}
	return 2*sum + remainder(t, phase, m)
}

// 前几个零点处仅保留 C0 精度不足，直接对完整的黎曼-西格尔余项求积。
// 见 Gabcke (1.5)–(1.6) https://d-nb.info/1072293277/34#page=16
func remainder(t, phase float64, m int) float64 {
	// 积分路径 z = m + 1/2 + (1-i)u 从相邻两极点的中间穿过。
	// 被积函数沿此路径呈高斯衰减，用等距梯形求积并截断到 |u| <= 3。
	const step = 0.05
	const limit = int(3 / step)
	const dz = 1 - 1i
	s := complex(-0.5, t)
	var integral complex128
	for k := -limit; k <= limit; k++ {
		u := float64(k) * step
		z := complex(float64(m)+0.5+u, -u)
		// 合并指数，避免分别计算 z^s 和 exp(-iπz²) 时溢出。
		exponent := s*cmplx.Log(z) - 1i*math.Pi*z*z
		integral += cmplx.Exp(exponent) / (2i * cmplx.Sin(math.Pi*z))
	}
	return 2 * step * real(cmplx.Rect(1, -phase)*dz*integral)
}
