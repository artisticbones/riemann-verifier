package theta

import (
	"math"
	"math/cmplx"
)

// Theta 计算黎曼-西格尔 Theta 函数 θ(t)，t > 0。
// 要求使用渐近展开或精确 LogGamma 虚部实现，t >= 10 时误差 < 1e-9。
// θ(t) = Im log Γ(1/4 + it/2) - (t/2) log π，取从 θ(0) = 0 延拓的连续分支。
func Theta(t float64) float64 {
	// 由 Γ(z+1) = z Γ(z) 将小参数移入 Stirling 展开的适用区间。
	z := complex(0.25, t/2)
	var phase float64
	for cmplx.Abs(z) < 8 {
		phase -= cmplx.Phase(z)
		z++
	}

	// 按 1/z² 用秦九韶算法计算 Stirling 修正项，保留到 z^(-11)。
	// 系数 B₂ₖ / (2k(2k-1)) 见 https://dlmf.nist.gov/5.11.E1
	coeff := [...]complex128{
		1.0 / 12, -1.0 / 360, 1.0 / 1260,
		-1.0 / 1680, 1.0 / 1188, -691.0 / 360360,
	}
	inv := 1 / z
	inv2 := inv * inv
	correction := coeff[len(coeff)-1]
	for k := len(coeff) - 2; k >= 0; k-- {
		correction = coeff[k] + inv2*correction
	}

	// 将 -(t/2) log π 合并到对数中，省略纯实数项。
	return phase + imag((z-0.5)*cmplx.Log(z/math.Pi)-z+inv*correction)
}
