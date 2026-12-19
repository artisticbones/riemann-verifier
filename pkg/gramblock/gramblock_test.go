package gramblock_test

import (
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/gramblock"
)

func TestNextBlockAroundFirstGramFailure(t *testing.T) {
	blk, err := gramblock.NextBlock(125)
	if err != nil {
		t.Fatalf("NextBlock(125) unexpected error: %v", err)
	}
	if blk.Start != 125 || blk.End != 127 || blk.Length != 2 {
		t.Fatalf("expected length-2 Gram block [125, 127] wrapping g_126, got %+v", blk)
	}
	if !blk.GoodLeft || !blk.GoodRight || !(blk.Left < blk.Right) {
		t.Fatalf("invalid Gram block boundaries: %+v", blk)
	}
}

func TestPartitionBlocksCoversRangeContiguously(t *testing.T) {
	blocks, err := gramblock.PartitionBlocks(124, 128)
	if err != nil {
		t.Fatalf("PartitionBlocks(124, 128) unexpected error: %v", err)
	}
	if len(blocks) < 3 {
		t.Fatalf("expected at least 3 blocks covering [124, 128], got %d: %+v", len(blocks), blocks)
	}
	foundLen2 := false
	for i, blk := range blocks {
		if blk.Length == 2 && blk.Start == 125 && blk.End == 127 {
			foundLen2 = true
		}
		if i > 0 && blocks[i-1].End != blk.Start {
			t.Fatalf("blocks not contiguous at %d: prev=%+v cur=%+v", i, blocks[i-1], blk)
		}
	}
	if !foundLen2 {
		t.Fatalf("expected length-2 block [125, 127] in %+v", blocks)
	}
}

func TestCountGramLawFailuresFirstThousand(t *testing.T) {
	if got := gramblock.CountGramLawFailures(1000); got != 42 {
		t.Fatalf("CountGramLawFailures(1000) = %d, want 42", got)
	}
	if got := gramblock.CountGramLawFailures(125); got != 0 {
		t.Fatalf("CountGramLawFailures(125) = %d, want 0", got)
	}
	if got := gramblock.CountGramLawFailures(126); got != 1 {
		t.Fatalf("CountGramLawFailures(126) = %d, want 1", got)
	}
}
