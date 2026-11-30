package api

import "testing"

func TestAlignmentGeneration(t *testing.T) {
	c := &Client{}
	if c.AlignmentGeneration() != 0 {
		t.Fatal("initial generation")
	}
	c.InvalidateAlignment()
	if c.AlignmentGeneration() != 1 {
		t.Fatal("invalidation")
	}
}
