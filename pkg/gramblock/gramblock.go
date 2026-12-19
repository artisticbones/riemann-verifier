// Package gramblock partitions Gram points into Gram blocks bounded by good Gram points.
package gramblock

import (
	"fmt"
	"math"

	"github.com/artisticbones/riemann-verifier/pkg/gram"
)

// Block represents a Gram block [g_Start, g_End] bounded by good Gram points.
type Block struct {
	Start     int
	End       int
	Left      float64
	Right     float64
	Length    int
	GoodLeft  bool
	GoodRight bool
}

// NextBlock returns the Gram block starting at good Gram point index start.
func NextBlock(start int) (Block, error) {
	if start < 0 {
		return Block{}, fmt.Errorf("gramblock: invalid start index %d", start)
	}
	if !gram.IsGoodGramPoint(start) {
		return Block{}, fmt.Errorf("gramblock: g_%d is not a good Gram point", start)
	}
	left := gram.GramPoint(start)
	if math.IsNaN(left) {
		return Block{}, fmt.Errorf("gramblock: failed to compute g_%d", start)
	}
	return nextBlockFrom(start, left)
}

func nextBlockFrom(start int, left float64) (Block, error) {
	for end := start + 1; ; end++ {
		right := gram.GramPoint(end)
		if math.IsNaN(right) {
			return Block{}, fmt.Errorf("gramblock: failed to compute g_%d", end)
		}
		if gram.IsGoodGramPoint(end) {
			return Block{
				Start:     start,
				End:       end,
				Left:      left,
				Right:     right,
				Length:    end - start,
				GoodLeft:  true,
				GoodRight: true,
			}, nil
		}
	}
}

// PartitionBlocks partitions [nMin, nMax] into consecutive Gram blocks.
func PartitionBlocks(nMin, nMax int) ([]Block, error) {
	if nMin < 0 || nMax < nMin {
		return nil, fmt.Errorf("gramblock: invalid range [%d, %d]", nMin, nMax)
	}

	start := nMin
	for start > 0 && !gram.IsGoodGramPoint(start) {
		start--
	}
	if !gram.IsGoodGramPoint(start) {
		return nil, fmt.Errorf("gramblock: no good Gram point at or before %d", nMin)
	}

	left := gram.GramPoint(start)
	if math.IsNaN(left) {
		return nil, fmt.Errorf("gramblock: failed to compute g_%d", start)
	}

	var blocks []Block
	cur := start
	for cur < nMax {
		blk, err := nextBlockFrom(cur, left)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, blk)
		cur = blk.End
		left = blk.Right
	}
	return blocks, nil
}

// CountGramLawFailures counts bad Gram points g_n for 0 <= n <= nMax.
func CountGramLawFailures(nMax int) int {
	if nMax < 0 {
		return 0
	}
	failures := 0
	for n := 0; n <= nMax; n++ {
		if !gram.IsGoodGramPoint(n) {
			failures++
		}
	}
	return failures
}
