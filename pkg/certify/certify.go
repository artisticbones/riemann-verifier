// Package certify runs concurrent Gram-block adaptive scanning and Turing certification.
package certify

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/artisticbones/riemann-verifier/pkg/gram"
	"github.com/artisticbones/riemann-verifier/pkg/gramblock"
	"github.com/artisticbones/riemann-verifier/pkg/lehmer"
	"github.com/artisticbones/riemann-verifier/pkg/theta"
	"github.com/artisticbones/riemann-verifier/pkg/turing"
)

const (
	rootTol  = 1e-9
	dedupTol = 1e-8
)

// Report summarizes a certified range scan of Riemann zeta nontrivial zeros.
type Report struct {
	Height         float64
	ZeroCount      int
	LastZero       float64
	BlockCount     int
	MaxBlockLength int
	GramFailures   int
	ClosestPair    lehmer.Pair
	Certified      bool
}

type scanJob struct {
	lo       float64
	hi       float64
	expected int
}

// CertifyRange concurrently locates and certifies all nontrivial zeros in [0, tMax].
func CertifyRange(tMax float64, workers int) (*Report, error) {
	if math.IsNaN(tMax) || math.IsInf(tMax, 0) || tMax < 0 || tMax+1e-6 == tMax {
		return nil, errors.New("certify: invalid height tMax")
	}
	if workers < 1 {
		workers = 1
	}

	g0 := gram.GramPoint(0)
	if math.IsNaN(g0) {
		return nil, errors.New("certify: failed to compute g_0")
	}

	var blocks []gramblock.Block
	nFloor := -1
	if tMax >= g0 {
		n, err := maxGramIndexAtOrBelow(tMax)
		if err != nil {
			return nil, err
		}
		nFloor = n

		nTarget := nFloor
		if gram.GramPoint(nFloor) < tMax {
			nTarget = nFloor + 1
		}
		if nTarget > 0 {
			blocks, err = partitionBlocksConcurrent(nTarget, workers)
			if err != nil {
				return nil, err
			}
		}
	}

	jobs := make([]scanJob, 0, len(blocks)+1)
	jobs = append(jobs, scanJob{lo: 0, hi: g0, expected: 1})
	for _, blk := range blocks {
		jobs = append(jobs, scanJob{
			lo:       blk.Left,
			hi:       blk.Right,
			expected: blk.Length,
		})
	}

	rawZeros, err := scanJobsConcurrent(jobs, workers)
	if err != nil {
		return nil, err
	}

	zeros := filterAndDedupeZeros(rawZeros, tMax)

	count, ok, err := turing.VerifyRange(zeros, tMax)
	if err != nil {
		return nil, err
	}

	rep := &Report{
		Height:         tMax,
		ZeroCount:      len(zeros),
		BlockCount:     len(blocks),
		MaxBlockLength: maxBlockLength(blocks),
		GramFailures:   countGramFailuresUpTo(blocks, nFloor),
		Certified:      ok && len(zeros) == count,
	}
	if len(zeros) > 0 {
		rep.LastZero = zeros[len(zeros)-1]
	}
	if pairs := lehmer.FindClosestPairs(zeros, 1); len(pairs) > 0 {
		rep.ClosestPair = pairs[0]
	}

	return rep, nil
}

// maxGramIndexAtOrBelow returns the largest n >= 0 such that g_n <= tMax.
func maxGramIndexAtOrBelow(tMax float64) (int, error) {
	th := theta.Theta(tMax)
	if math.IsNaN(th) || math.IsInf(th, 0) {
		return 0, fmt.Errorf("certify: non-finite theta(%g)", tMax)
	}
	n := max(0, int(math.Floor(th/math.Pi)))
	for n > 0 {
		g := gram.GramPoint(n)
		if math.IsNaN(g) {
			return 0, fmt.Errorf("certify: failed to compute g_%d", n)
		}
		if g <= tMax {
			break
		}
		n--
	}
	for {
		gNext := gram.GramPoint(n + 1)
		if math.IsNaN(gNext) {
			return 0, fmt.Errorf("certify: failed to compute g_%d", n+1)
		}
		if gNext > tMax {
			break
		}
		n++
	}
	return n, nil
}

// partitionBlocksConcurrent partitions [0, nTarget] into contiguous Gram blocks across workers.
func partitionBlocksConcurrent(nTarget, workers int) ([]gramblock.Block, error) {
	if nTarget <= 0 {
		return nil, nil
	}
	numChunks := min(workers, max(1, nTarget/64))
	if numChunks <= 1 {
		return gramblock.PartitionBlocks(0, nTarget)
	}

	parts := make([][]gramblock.Block, numChunks)
	errs := make([]error, numChunks)

	var wg sync.WaitGroup
	for i := range numChunks {
		lo := i * nTarget / numChunks
		hi := (i + 1) * nTarget / numChunks
		wg.Add(1)
		go func(idx, cMin, cMax int) {
			defer wg.Done()
			parts[idx], errs[idx] = gramblock.PartitionBlocks(cMin, cMax)
		}(i, lo, hi)
	}
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	blocks := make([]gramblock.Block, 0, nTarget)
	lastEnd := 0
	for _, part := range parts {
		for _, blk := range part {
			if blk.Start < lastEnd {
				continue
			}
			blocks = append(blocks, blk)
			lastEnd = blk.End
		}
	}
	return blocks, nil
}

func scanJobsConcurrent(jobs []scanJob, workers int) ([]float64, error) {
	if len(jobs) == 0 {
		return nil, nil
	}

	results := make([][]float64, len(jobs))
	errs := make([]error, len(jobs))

	numWorkers := min(workers, len(jobs))
	var nextIdx atomic.Int64
	var hasErr atomic.Bool

	var wg sync.WaitGroup
	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !hasErr.Load() {
				idx := int(nextIdx.Add(1) - 1)
				if idx >= len(jobs) {
					return
				}
				job := jobs[idx]
				zs, err := lehmer.RefineBlock(job.lo, job.hi, job.expected, rootTol)
				if err != nil {
					errs[idx] = err
					hasErr.Store(true)
					return
				}
				results[idx] = zs
			}
		}()
	}
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	total := 0
	for _, zs := range results {
		total += len(zs)
	}
	merged := make([]float64, 0, total)
	for _, zs := range results {
		merged = append(merged, zs...)
	}
	return merged, nil
}

func filterAndDedupeZeros(raw []float64, tMax float64) []float64 {
	if len(raw) == 0 {
		return nil
	}
	slices.Sort(raw)
	zeros := make([]float64, 0, len(raw))
	for _, z := range raw {
		if z < 0 || z > tMax {
			continue
		}
		if len(zeros) > 0 && z-zeros[len(zeros)-1] <= dedupTol {
			continue
		}
		zeros = append(zeros, z)
	}
	return zeros
}

func maxBlockLength(blocks []gramblock.Block) int {
	maxLen := 0
	for _, blk := range blocks {
		if blk.Length > maxLen {
			maxLen = blk.Length
		}
	}
	return maxLen
}

// countGramFailuresUpTo counts bad Gram points g_n for 0 <= n <= nFloor using the block partition.
func countGramFailuresUpTo(blocks []gramblock.Block, nFloor int) int {
	if nFloor < 0 || len(blocks) == 0 {
		return 0
	}
	failures := 0
	for _, blk := range blocks {
		if blk.Start >= nFloor {
			break
		}
		upperBad := min(blk.End-1, nFloor)
		if upperBad > blk.Start {
			failures += upperBad - blk.Start
		}
	}
	return failures
}
