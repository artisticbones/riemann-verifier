package finder

import (
	"math"
	"slices"
	"sync"

	"github.com/artisticbones/riemann-verifier/pkg/root"
	"github.com/artisticbones/riemann-verifier/pkg/zeta"
)

// FindZeros 并发扫描区间 [tMin, tMax]（步长 step），利用变号检测与求根器
// 返回按升序排列的临界线零点虚部列表，要求并发安全且通过 -race 检测。
// step 和 tol 须为有限正数。workers 小于 1 时按 1 处理。
func FindZeros(tMin, tMax, step, tol float64, workers int) []float64 {
	if tMin > tMax || !(step > 0) || !(tol > 0) || math.IsInf(step, 1) || math.IsInf(tol, 1) {
		return nil
	}
	count := math.Ceil((tMax - tMin) / step)
	if math.IsNaN(count) || count >= float64(math.MaxInt) {
		return nil
	}
	n := max(1, int(count))
	workers = min(max(1, workers), n)

	// 按全局下标划分连续区间，避免累加步长引入误差或改变分段边界。
	size, extra := n/workers, n%workers
	boundary := func(i int) int { return i*size + min(i, extra) }
	point := func(i int) float64 {
		if i == n {
			return tMax
		}
		return min(tMin+float64(i)*step, tMax)
	}

	parts := make([][]float64, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() {
			start, end := boundary(i), boundary(i+1)
			a := point(start)
			fa := zeta.Z(a)
			var zeros []float64
			// 每段只收录 (a, b] 内的零点，最左端点单独处理。
			if start == 0 && fa == 0 {
				zeros = append(zeros, a)
			}
			for j := start + 1; j <= end; j++ {
				b := point(j)
				if b <= a {
					continue
				}
				fb := zeta.Z(b)
				if fb == 0 {
					zeros = append(zeros, b)
				} else if fa != 0 && math.Signbit(fa) != math.Signbit(fb) {
					if zero, err := root.Bisect(zeta.Z, a, b, tol); err == nil {
						zeros = append(zeros, zero)
					}
				}
				a, fa = b, fb
			}
			parts[i] = zeros
		})
	}
	wg.Wait()
	return slices.Concat(parts...)
}
