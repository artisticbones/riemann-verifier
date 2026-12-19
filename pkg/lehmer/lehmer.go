// Package lehmer detects tight zero pairs (Lehmer phenomena) and adaptively refines Gram blocks.
package lehmer

import "errors"

// Pair describes two consecutive nontrivial zeros separated by a small gap.
type Pair struct {
	Index    int     // 0-based index of the lower zero in the input slice
	Lower    float64 // lower zero height
	Upper    float64 // upper zero height
	Gap      float64 // Upper - Lower
	PeakAbsZ float64 // max |Z(t)| sampled strictly between Lower and Upper
}

// RefineBlock adaptively subdivides [lo, hi] until at least expectedZeros sign-change roots
// are isolated and refined to tol.
func RefineBlock(lo, hi float64, expectedZeros int, tol float64) ([]float64, error) {
	return nil, errors.New("lehmer: not implemented")
}

// FindClosestPairs returns up to topK tightest consecutive zero pairs sorted by Gap ascending.
func FindClosestPairs(zeros []float64, topK int) []Pair {
	return nil
}
