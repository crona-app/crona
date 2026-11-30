package api

import (
	shareddto "crona.work/shared/dto"
	"crona.work/shared/protocol"
	sharedtypes "crona.work/shared/types"
	"fmt"
	"strconv"
	"strings"
)

type DayAlignmentDay = sharedtypes.DayAlignmentDay
type DayAlignmentSummary = sharedtypes.DayAlignmentSummary

// GetDayAlignmentSummary returns nullable scores and assessed-day counts for a date range.
func (c *Client) GetDayAlignmentSummary(start, end string) (*DayAlignmentSummary, error) {
	var out DayAlignmentSummary
	err := c.call(protocol.MethodDashboardDayAlignment, shareddto.DashboardSummaryQuery{Start: start, End: end}, &out)
	return &out, err
}

// GetDayAlignmentRange returns a status-bearing row for every requested date.
func (c *Client) GetDayAlignmentRange(start, end string) ([]DayAlignmentDay, error) {
	var out []DayAlignmentDay
	err := c.call(protocol.MethodDashboardDayAlignmentRange, shareddto.DateRangeQuery{Start: start, End: end}, &out)
	return out, err
}

// SupportsDayAlignment compares protocol versions numerically, including multi-digit minors.
func SupportsDayAlignment(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) != 2 {
		return false
	}
	major, e1 := strconv.Atoi(parts[0])
	minor, e2 := strconv.Atoi(parts[1])
	return e1 == nil && e2 == nil && minor >= 0 && major >= 2
}

// AlignmentGeneration identifies the latest requested scoring-data generation.
func (c *Client) AlignmentGeneration() uint64 {
	if c == nil {
		return 0
	}
	return c.alignmentGeneration.Load()
}

// InvalidateAlignment prevents older asynchronous responses from replacing fresh data.
func (c *Client) InvalidateAlignment() {
	if c != nil {
		c.alignmentGeneration.Add(1)
	}
}

// CheckDayAlignment reports a missing daemon capability without falling back to legacy scoring.
func (c *Client) CheckDayAlignment() error {
	info, err := c.GetKernelInfo()
	if err != nil {
		return err
	}
	if !SupportsDayAlignment(info.ProtocolVersion) {
		return fmt.Errorf("Day Alignment requires protocol 2.0")
	}
	return nil
}
