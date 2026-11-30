package summary

import (
	sharedtypes "crona.work/shared/types"
	viewtypes "crona.work/tui/internal/tui/views/types"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestAlignmentFacts(t *testing.T) {
	score := 88
	plan, rhythm := 75.0, 100.0
	s := &sharedtypes.DayAlignmentSummary{
		Score:         &score,
		PlanPercent:   &plan,
		RhythmPercent: &rhythm,
		Status:        sharedtypes.DayAlignmentAssessed,
		AssessedDays:  1,
		BoundaryBasis: "current_settings",
		Provisional:   true,
	}
	text := ansi.Strip(strings.Join(RenderAlignmentFacts(viewtypes.Theme{}, s, 80), "\n"))
	for _, want := range []string{"Plan 75%", "Rhythm 100%", "provisional", "current"} {
		if !strings.Contains(text, want) {
			t.Fatalf("%q missing: %s", want, text)
		}
	}
}
