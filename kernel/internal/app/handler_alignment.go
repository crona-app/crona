package app

import (
	"context"
	corecommands "crona.work/kernel/internal/core/commands"
	shareddto "crona.work/shared/dto"
	"crona.work/shared/protocol"
)

func (h *Handler) handleAlignment(ctx context.Context, req protocol.Request) protocol.Response {
	if req.Method == protocol.MethodDashboardDayAlignment {
		return handle(req, func(input shareddto.DashboardSummaryQuery) (any, error) {
			return corecommands.ComputeDayAlignmentSummary(ctx, h.core, input)
		})
	}
	return handle(req, func(input shareddto.DateRangeQuery) (any, error) {
		return corecommands.ComputeDayAlignmentRange(ctx, h.core, input)
	})
}
