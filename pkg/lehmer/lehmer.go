// Package lehmer detects tight zero pairs (Lehmer phenomena) and adaptively refines Gram blocks.
package lehmer

import (
	"cmp"
	"container/heap"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/artisticbones/riemann-verifier/pkg/root"
	"github.com/artisticbones/riemann-verifier/pkg/zeta"
)

const (
	maxUniformRounds    = 10
	maxUniformIntervals = 16384
	maxAdaptiveSplits   = 8192
	peakGridSamples     = 31
	peakGoldenIters     = 16
)

var (
	errInvalidInput = errors.New("lehmer: invalid interval, expected zero count, or tolerance")
	errNonFiniteZ   = errors.New("lehmer: non-finite Z(t) value")
)

// Pair describes two consecutive nontrivial zeros separated by a small gap.
type Pair struct {
	Index    int     // 0-based index of the lower zero in the input slice
	Lower    float64 // lower zero height
	Upper    float64 // upper zero height
	Gap      float64 // Upper - Lower
	PeakAbsZ float64 // max |Z(t)| sampled strictly between Lower and Upper
}

type sample struct {
	t float64
	z float64
}

type bracket struct {
	a float64
	b float64
}

type interval struct {
	a     float64
	fa    float64
	b     float64
	fb    float64
	score float64
}

type intervalHeap []interval

func (h intervalHeap) Len() int           { return len(h) }
func (h intervalHeap) Less(i, j int) bool { return h[i].score < h[j].score }
func (h intervalHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *intervalHeap) Push(x any) {
	*h = append(*h, x.(interval))
}

func (h *intervalHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// RefineBlock adaptively subdivides [lo, hi] until at least expectedZeros sign-change roots
// are isolated and refined to tol.
func RefineBlock(lo, hi float64, expectedZeros int, tol float64) ([]float64, error) {
	if !isFinite(lo) || !isFinite(hi) || !isFinite(tol) || tol <= 0 || expectedZeros < 0 || lo > hi {
		return nil, errInvalidInput
	}
	if expectedZeros == 0 {
		return nil, nil
	}
	if lo == hi {
		z := zeta.Z(lo)
		if !isFinite(z) {
			return nil, errNonFiniteZ
		}
		if z == 0 {
			roots := []float64{lo}
			if expectedZeros <= 1 {
				return roots, nil
			}
			return roots, fmt.Errorf("lehmer: isolated 1 root in degenerate interval [%g, %g], expected at least %d", lo, hi, expectedZeros)
		}
		return nil, fmt.Errorf("lehmer: isolated 0 roots in degenerate interval [%g, %g], expected at least %d", lo, hi, expectedZeros)
	}

	// Phase 1: Nested dyadic uniform refinement, reusing all previously sampled Z(t) values.
	n := min(max(1, expectedZeros), maxUniformIntervals)
	samples := make([]sample, n+1)
	for i := 0; i <= n; i++ {
		var t float64
		switch i {
		case 0:
			t = lo
		case n:
			t = hi
		default:
			t = lo + (hi-lo)*float64(i)/float64(n)
		}
		z := zeta.Z(t)
		if !isFinite(z) {
			return nil, errNonFiniteZ
		}
		samples[i] = sample{t: t, z: z}
	}

	for round := 0; round < maxUniformRounds; round++ {
		if countSampleRoots(samples) >= expectedZeros {
			return extractGridRoots(samples, tol)
		}
		intervals := len(samples) - 1
		if intervals*2 > maxUniformIntervals {
			break
		}
		next := make([]sample, 0, intervals*2+1)
		progressed := false
		for i := 0; i < intervals; i++ {
			left, right := samples[i], samples[i+1]
			next = append(next, left)
			mid := midpoint(left.t, right.t)
			if mid > left.t && mid < right.t {
				progressed = true
				zm := zeta.Z(mid)
				if !isFinite(zm) {
					return nil, errNonFiniteZ
				}
				next = append(next, sample{t: mid, z: zm})
			}
		}
		next = append(next, samples[intervals])
		samples = next
		if !progressed {
			break
		}
	}

	if countSampleRoots(samples) >= expectedZeros {
		return extractGridRoots(samples, tol)
	}

	// Phase 2: Targeted adaptive subdivision prioritizing intervals where |Z(t)| / width is smallest.
	var exactZeros []float64
	var brackets []bracket
	pq := make(intervalHeap, 0, len(samples)-1)

	if samples[0].z == 0 {
		exactZeros = append(exactZeros, samples[0].t)
	}
	for i := 1; i < len(samples); i++ {
		left, right := samples[i-1], samples[i]
		if right.z == 0 {
			exactZeros = append(exactZeros, right.t)
			if left.z != 0 {
				pq = append(pq, makeInterval(left.t, left.z, right.t, right.z))
			}
		} else if left.z == 0 {
			pq = append(pq, makeInterval(left.t, left.z, right.t, right.z))
		} else if math.Signbit(left.z) != math.Signbit(right.z) {
			brackets = append(brackets, bracket{a: left.t, b: right.t})
		} else {
			pq = append(pq, makeInterval(left.t, left.z, right.t, right.z))
		}
	}
	heap.Init(&pq)

	rootCount := len(exactZeros) + len(brackets)
	for splits := 0; splits < maxAdaptiveSplits && rootCount < expectedZeros && len(pq) > 0; splits++ {
		iv := heap.Pop(&pq).(interval)
		mid := midpoint(iv.a, iv.b)
		if !(mid > iv.a && mid < iv.b) {
			continue
		}
		fm := zeta.Z(mid)
		if !isFinite(fm) {
			return nil, errNonFiniteZ
		}
		if fm == 0 {
			exactZeros = append(exactZeros, mid)
			rootCount++
			if iv.fa != 0 {
				heap.Push(&pq, makeInterval(iv.a, iv.fa, mid, 0))
			}
			if iv.fb != 0 {
				heap.Push(&pq, makeInterval(mid, 0, iv.b, iv.fb))
			}
			continue
		}

		if iv.fa != 0 && math.Signbit(iv.fa) != math.Signbit(fm) {
			brackets = append(brackets, bracket{a: iv.a, b: mid})
			rootCount++
		} else {
			heap.Push(&pq, makeInterval(iv.a, iv.fa, mid, fm))
		}

		if iv.fb != 0 && math.Signbit(fm) != math.Signbit(iv.fb) {
			brackets = append(brackets, bracket{a: mid, b: iv.b})
			rootCount++
		} else {
			heap.Push(&pq, makeInterval(mid, fm, iv.b, iv.fb))
		}
	}

	roots := make([]float64, 0, len(exactZeros)+len(brackets))
	roots = append(roots, exactZeros...)
	for _, br := range brackets {
		r, err := root.Bisect(zeta.Z, br.a, br.b, tol)
		if err != nil {
			return nil, err
		}
		roots = append(roots, r)
	}
	slices.Sort(roots)

	if len(roots) < expectedZeros {
		return roots, fmt.Errorf("lehmer: isolated %d roots in [%g, %g], expected at least %d", len(roots), lo, hi, expectedZeros)
	}
	return roots, nil
}

// FindClosestPairs returns up to topK tightest consecutive zero pairs sorted by Gap ascending.
func FindClosestPairs(zeros []float64, topK int) []Pair {
	if len(zeros) < 2 || topK <= 0 {
		return nil
	}

	pairs := make([]Pair, 0, len(zeros)-1)
	for i := 0; i+1 < len(zeros); i++ {
		lo, hi := zeros[i], zeros[i+1]
		gap := hi - lo
		if !isFinite(lo) || !isFinite(hi) || !isFinite(gap) || gap < 0 {
			continue
		}
		pairs = append(pairs, Pair{
			Index: i,
			Lower: lo,
			Upper: hi,
			Gap:   gap,
		})
	}
	if len(pairs) == 0 {
		return nil
	}

	slices.SortFunc(pairs, func(a, b Pair) int {
		if c := cmp.Compare(a.Gap, b.Gap); c != 0 {
			return c
		}
		return cmp.Compare(a.Index, b.Index)
	})

	k := min(topK, len(pairs))
	result := slices.Clone(pairs[:k])
	for i := range result {
		result[i].PeakAbsZ = samplePeakAbsZ(result[i].Lower, result[i].Upper)
	}
	return result
}

func countSampleRoots(samples []sample) int {
	if len(samples) == 0 {
		return 0
	}
	count := 0
	if samples[0].z == 0 {
		count++
	}
	for i := 1; i < len(samples); i++ {
		prev, cur := samples[i-1].z, samples[i].z
		if cur == 0 {
			count++
		} else if prev != 0 && math.Signbit(prev) != math.Signbit(cur) {
			count++
		}
	}
	return count
}

func extractGridRoots(samples []sample, tol float64) ([]float64, error) {
	var roots []float64
	if len(samples) == 0 {
		return nil, nil
	}
	if samples[0].z == 0 {
		roots = append(roots, samples[0].t)
	}
	for i := 1; i < len(samples); i++ {
		left, right := samples[i-1], samples[i]
		if right.z == 0 {
			roots = append(roots, right.t)
		} else if left.z != 0 && math.Signbit(left.z) != math.Signbit(right.z) {
			r, err := root.Bisect(zeta.Z, left.t, right.t, tol)
			if err != nil {
				return nil, err
			}
			roots = append(roots, r)
		}
	}
	return roots, nil
}

func makeInterval(a, fa, b, fb float64) interval {
	width := b - a
	var minAbs float64
	switch {
	case fa == 0 && fb == 0:
		minAbs = 0
	case fa == 0:
		minAbs = math.Abs(fb)
	case fb == 0:
		minAbs = math.Abs(fa)
	default:
		minAbs = min(math.Abs(fa), math.Abs(fb))
	}
	score := math.Inf(1)
	if width > 0 {
		score = minAbs / width
	}
	return interval{
		a:     a,
		fa:    fa,
		b:     b,
		fb:    fb,
		score: score,
	}
}

func samplePeakAbsZ(lo, hi float64) float64 {
	if !(lo < hi) || !isFinite(lo) || !isFinite(hi) {
		return 0
	}
	const n = peakGridSamples
	step := (hi - lo) / float64(n+1)
	if !isFinite(step) || step <= 0 {
		return 0
	}

	var peak float64
	bestIdx := -1
	for i := 1; i <= n; i++ {
		t := lo + float64(i)*step
		if !(t > lo && t < hi) {
			continue
		}
		v := math.Abs(zeta.Z(t))
		if isFinite(v) && (bestIdx == -1 || v > peak) {
			peak = v
			bestIdx = i
		}
	}
	if bestIdx == -1 {
		return peak
	}

	a := lo
	if bestIdx > 1 {
		a = lo + float64(bestIdx-1)*step
	}
	b := hi
	if bestIdx < n {
		b = lo + float64(bestIdx+1)*step
	}

	const invPhi = math.Phi - 1
	c := b - invPhi*(b-a)
	d := a + invPhi*(b-a)
	fc := math.NaN()
	if c > lo && c < hi {
		fc = math.Abs(zeta.Z(c))
		if isFinite(fc) && fc > peak {
			peak = fc
		}
	}
	fd := math.NaN()
	if d > lo && d < hi {
		fd = math.Abs(zeta.Z(d))
		if isFinite(fd) && fd > peak {
			peak = fd
		}
	}

	for range peakGoldenIters {
		if !isFinite(fc) || !isFinite(fd) {
			break
		}
		if fc < fd {
			a = c
			c = d
			fc = fd
			d = a + invPhi*(b-a)
			if !(d > lo && d < hi) || d <= c {
				break
			}
			fd = math.Abs(zeta.Z(d))
			if isFinite(fd) && fd > peak {
				peak = fd
			}
		} else {
			b = d
			d = c
			fd = fc
			c = b - invPhi*(b-a)
			if !(c > lo && c < hi) || c >= d {
				break
			}
			fc = math.Abs(zeta.Z(c))
			if isFinite(fc) && fc > peak {
				peak = fc
			}
		}
	}
	return peak
}

func midpoint(a, b float64) float64 {
	width := b - a
	if math.IsInf(width, 0) {
		return (a + b) / 2
	}
	return a + width/2
}

func isFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
