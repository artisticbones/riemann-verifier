// Package gramblock partitions Gram points into Gram blocks bounded by good Gram points.
package gramblock

import "errors"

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
	return Block{}, errors.New("gramblock: not implemented")
}

// PartitionBlocks partitions [nMin, nMax] into consecutive Gram blocks.
func PartitionBlocks(nMin, nMax int) ([]Block, error) {
	return nil, errors.New("gramblock: not implemented")
}

// CountGramLawFailures counts bad Gram points g_n for 0 <= n <= nMax.
func CountGramLawFailures(nMax int) int {
	return -1
}
