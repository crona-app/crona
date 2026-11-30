package types

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDayAlignmentJSONDistinguishesZero(t *testing.T) {
	zero := 0
	for _, tc := range []struct {
		score *int
		want  string
	}{{nil, `"score":null`}, {&zero, `"score":0`}} {
		b, e := json.Marshal(DayAlignmentDay{Score: tc.score})
		if e != nil || !strings.Contains(string(b), tc.want) {
			t.Fatalf("%s %v", b, e)
		}
	}
}
