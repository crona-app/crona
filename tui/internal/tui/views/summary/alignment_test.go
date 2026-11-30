package summary

import (
	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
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
		Reasons:       []sharedtypes.DayAlignmentReason{sharedtypes.AlignmentOverlapCountedOnce},
		AssessedDays:  1,
		BoundaryBasis: "current_settings",
		Provisional:   true,
	}
	text := ansi.Strip(strings.Join(RenderAlignmentFacts(viewtypes.Theme{}, s, 80), "\n"))
	for _, want := range []string{"Today so far", "finished sessions only", "overlapping time counted once"} {
		if !strings.Contains(text, want) {
			t.Fatalf("%q missing: %s", want, text)
		}
	}
	for _, unwanted := range []string{"Plan 75%", "assessed day", "current boundary settings"} {
		if strings.Contains(text, unwanted) {
			t.Fatalf("unhelpful or duplicated detail %q: %s", unwanted, text)
		}
	}
}

func TestAlignmentComponentsHaveTheirOwnGauges(t *testing.T) {
	score := 50
	plan, rhythm := 0.0, 100.0
	s := &sharedtypes.DayAlignmentSummary{Score: &score, PlanPercent: &plan, RhythmPercent: &rhythm}
	lines := renderAlignmentVitals(viewtypes.Theme{}, &api.SummarySnapshot{Alignment: s}, 100)
	text := ansi.Strip(strings.Join(lines, "\n"))
	for _, want := range []string{"Alignment", "Plan", "0%", "Rhythm", "100%"} {
		if !strings.Contains(text, want) {
			t.Fatalf("%q missing: %s", want, text)
		}
	}
}
