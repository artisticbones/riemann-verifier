package root

import (
	"errors"
	"math"
)

var (
	ErrNoSignChange   = errors.New("no sign change in interval")
	errNonFiniteValue = errors.New("bisect: non-finite function value")
)

// Bisect 在 [a, b] 内用二分法求连续函数 f 的零点，允许端点逆序。
// 端点为零点时直接返回该端点。若 f(a) 与 f(b) 同号，返回 ErrNoSignChange。
// tol 为正的绝对位置误差限。若区间内已无可表示的浮点数，则返回近似值。
// 端点、tol 和函数值均须为有限数。
func Bisect(f func(float64) float64, a, b, tol float64) (float64, error) {
	if f == nil || !isFinite(a) || !isFinite(b) || !isFinite(tol) || tol <= 0 {
		return 0, errors.New("bisect: invalid function, interval or tolerance")
	}

	fa := f(a)
	if fa == 0 {
		return a, nil
	}
	fb := f(b)
	if !isFinite(fa) || !isFinite(fb) {
		return 0, errNonFiniteValue
	}
	if fb == 0 {
		return b, nil
	}
	// 直接比较符号，避免两个极小函数值相乘下溢。
	if math.Signbit(fa) == math.Signbit(fb) {
		return 0, ErrNoSignChange
	}

	for {
		width := b - a
		mid := a + width/2
		if math.IsInf(width, 0) {
			// 异号端点之差可能溢出，此时相加是安全的。
			mid = (a + b) / 2
		}
		if math.Abs(width) <= tol || mid == a || mid == b {
			return mid, nil
		}

		fm := f(mid)
		if !isFinite(fm) {
			return 0, errNonFiniteValue
		}
		if fm == 0 {
			return mid, nil
		}
		if math.Signbit(fm) == math.Signbit(fa) {
			a = mid
		} else {
			b = mid
		}
	}
}

func isFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
