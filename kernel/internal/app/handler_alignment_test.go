package app

import (
	"context"
	"crona.work/shared/protocol"
	"encoding/json"
	"testing"
)

func TestDayAlignmentRejectsInvalidQueries(t *testing.T) {
	h := &Handler{}
	for _, method := range []string{protocol.MethodDashboardDayAlignment, protocol.MethodDashboardDayAlignmentRange} {
		resp, ok := h.handleWorkMethods(
			context.Background(),
			protocol.Request{
				ID:     "a",
				Method: method,
				Params: json.RawMessage(`{"start":"bad","end":"2026-11-30"}`),
			},
		)
		if !ok || resp.Error == nil {
			t.Fatalf("%s: %+v", method, resp)
		}
	}
}
