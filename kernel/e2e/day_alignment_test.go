//go:build e2e

package e2e

import (
	shareddto "crona.work/shared/dto"
	"crona.work/shared/protocol"
	sharedtypes "crona.work/shared/types"
	"testing"
)

func TestDayAlignmentIPC(t *testing.T) {
	k := startTestKernel(t)
	defer k.close(t)
	var days []sharedtypes.DayAlignmentDay
	k.call(t, protocol.MethodDashboardDayAlignmentRange, shareddto.DateRangeQuery{Start: "2026-01-01", End: "2026-01-02"}, &days)
	if len(days) != 2 || days[0].Score != nil || days[0].Status != sharedtypes.DayAlignmentNotAssessed {
		t.Fatalf("%+v", days)
	}
	var s sharedtypes.DayAlignmentSummary
	k.call(t, protocol.MethodDashboardDayAlignment, shareddto.DashboardSummaryQuery{Start: "2026-01-01", End: "2026-01-02"}, &s)
	if s.Score != nil || s.UnassessedDays != 2 {
		t.Fatalf("%+v", s)
	}
	var old sharedtypes.FocusScoreSummary
	k.call(t, protocol.MethodDashboardFocusScore, shareddto.DashboardSummaryQuery{Start: "2026-01-01", End: "2026-01-02"}, &old)
	var info sharedtypes.KernelInfo
	k.call(t, protocol.MethodKernelInfoGet, nil, &info)
	if info.ProtocolVersion != "2.0" {
		t.Fatalf("%+v", info)
	}
}
