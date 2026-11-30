package api

import "testing"

func TestSupportsDayAlignment(t *testing.T) {
	for _, tc := range []struct {
		v    string
		want bool
	}{{"1.8", false}, {"1.9", false}, {"1.10", false}, {"2.0", true}, {"2.1", true}, {"", false}, {"bad", false}} {
		if SupportsDayAlignment(tc.v) != tc.want {
			t.Fatalf("%s", tc.v)
		}
	}
}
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
