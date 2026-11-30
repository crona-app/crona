package commands

import (
	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

// DayAlignmentLoadedMsg carries a range-qualified, generation-qualified nullable assessment.
type DayAlignmentLoadedMsg struct {
	Start, End string
	WindowDays int
	Summary    *api.DayAlignmentSummary
	Generation uint64
	Err        error
}

// LoadDayAlignment reads only the protocol 2.0 alignment contract.
func LoadDayAlignment(c *api.Client, start, end string, windowDays int) tea.Cmd {
	gen := c.AlignmentGeneration()
	return func() tea.Msg {
		s, err := c.GetDayAlignmentSummary(start, end)
		if err != nil {
			s = &api.DayAlignmentSummary{
				StartDate: start,
				EndDate:   end,
				Status:    sharedtypes.DayAlignmentNotAssessed,
			}
		}
		return DayAlignmentLoadedMsg{
			Start:      start,
			End:        end,
			WindowDays: windowDays,
			Summary:    s,
			Generation: gen,
			Err:        err,
		}
	}
}
