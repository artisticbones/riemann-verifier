package turing

import (
	"errors"
	"math"

	"github.com/artisticbones/riemann-verifier/pkg/finder"
	"github.com/artisticbones/riemann-verifier/pkg/gram"
	"github.com/artisticbones/riemann-verifier/pkg/theta"
	"github.com/artisticbones/riemann-verifier/pkg/zeta"
)

const (
	zeroRadius    = 1e-6
	zError        = 1e-7 // pkg/zeta 给出的绝对误差限
	maxGramSearch = 128  // 每侧的搜索上限，找不到足够的好点时放弃认证
)

// VerifyRange 使用图灵方法和格拉姆块验证 zeros 是否包含 [0, tMax] 内的全部零点。
// zeros 应按升序排列，每个近似值在 ±1e-6 内须有独立的变号区间。
// 返回独立确认的零点总数和验证结果。无法确定总数时返回错误。
func VerifyRange(zeros []float64, tMax float64) (int, bool, error) {
	if !(tMax >= 0) || tMax+zeroRadius == tMax {
		return 0, false, errors.New("turing: invalid height or insufficient precision")
	}

	// θ/π 只用于定位附近的格拉姆点，不用作零点计数。
	n := max(0, int(math.Round(theta.Theta(tMax)/math.Pi)))
	lo, lower, err := gramBound(tMax, n, -1)
	if err != nil {
		return 0, false, err
	}
	hi, upper, err := gramBound(tMax, n, 1)
	if err != nil {
		return 0, false, err
	}

	// 左侧的变号提高下界，右侧的变号降低上界。两界相等才确定 N(tMax)，
	// 即使扫描跳过一对很近的零点，也不会误判为验证通过。
	left := finder.FindZeros(lo, tMax, 0.05, 1e-8, 1)
	right := finder.FindZeros(tMax, hi, 0.05, 1e-8, 1)
	lower += len(left)
	upper -= len(right)
	if lower != upper || !signChanges(left, lo, tMax) || !signChanges(right, tMax, hi) {
		return 0, false, errors.New("turing: could not certify the zero count")
	}
	return lower, len(zeros) == lower && signChanges(zeros, 0, tMax), nil
}

// gramBound 向左搜索 N(g_p) 的下界 p+1，向右搜索 N(g_n) 的上界 n+1。
// 相邻好点之间必有变号，即长度为 1 的格拉姆块满足 Rosser 法则。
// 在 [g_n, g_p] 上连续这样的块数达到下式，即可应用 Brent 定理 3.2。
// https://maths-people.anu.edu.au/~brent/pd/rpb047.pdf#page=4
func gramBound(t float64, start, dir int) (height float64, count int, err error) {
	run := 0
	for offset := range maxGramSearch {
		n := start + dir*offset
		if n < 0 {
			return 0, 0, nil // 左侧没有足够的格拉姆点，改用 N(0) = 0。
		}
		g := gram.GramPoint(n)
		if (g-t)*float64(dir) <= 0 {
			continue
		}
		// 判定好点时给 Z(g_n) 的符号留出误差余量。
		z := zeta.Z(g)
		if n%2 != 0 {
			z = -z
		}
		if !(z > zError) {
			run = 0
			continue
		}
		if run == 0 {
			height, count = g, n+1
		}
		run++
		logP := math.Log(max(height, g))
		if float64(run-1) >= 0.0061*logP*logP+0.08*logP {
			return height, count, nil
		}
	}
	return 0, 0, errors.New("turing: insufficient consecutive good Gram points")
}

// 每个候选点须在区间内有互不重叠的变号证据，避免重复计数同一个零点。
func signChanges(zeros []float64, lo, hi float64) bool {
	prev := lo
	for _, t := range zeros {
		a, b := max(lo, t-zeroRadius), min(hi, t+zeroRadius)
		if !(lo <= t && t <= hi && prev <= a) {
			return false
		}
		za, zb := zeta.Z(a), zeta.Z(b)
		if !(za < -zError && zb > zError || za > zError && zb < -zError) {
			return false
		}
		prev = b
	}
	return true
}
