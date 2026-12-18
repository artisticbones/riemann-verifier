package root

import "errors"

var ErrNoSignChange = errors.New("no sign change in interval")

// Bisect 在 [a, b] 区间内对连续函数 f 使用二分法或 Brent 法求根，精度 tol。
// 若 f(a) 与 f(b) 同号，返回 ErrNoSignChange。
func Bisect(f func(float64) float64, a, b, tol float64) (float64, error) {
	panic("TODO: unimplemented")
}
