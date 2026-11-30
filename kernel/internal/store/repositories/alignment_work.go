package repositories

import (
	"context"
	sharedtypes "crona.work/shared/types"
	"fmt"
	"github.com/uptrace/bun"
	"time"
)

// AlignmentWorkRecord is recorded work, with explicit uncertainty about timeline placement.
type AlignmentWorkRecord struct {
	SessionID   string
	IssueID     int64
	Start, End  time.Time
	WorkSeconds int
	Located     bool
}

// ListAlignmentWork reads ended, non-deleted work overlapping a half-open interval.
// It never treats rest-only sessions as legacy work or combines parent and segment totals.
func (r *SessionRepository) ListAlignmentWork(
	ctx context.Context,
	userID string,
	since, until time.Time,
) ([]AlignmentWorkRecord, error) {
	type row struct {
		ID                 string
		IssueID            int64
		StartTime, EndTime string
		DurationSeconds    *int
	}
	var rows []row
	err := r.db.NewSelect().
		TableExpr("sessions AS s").
		Join("JOIN issues AS i ON i.id = s.issue_id").
		ColumnExpr("s.id, i.public_id AS issue_id, s.start_time, s.end_time, s.duration_seconds").
		Where("s.user_id = ?", userID).
		Where("s.deleted_at IS NULL AND s.end_time IS NOT NULL").
		Where("(julianday(s.start_time) < julianday(?) AND julianday(s.end_time) > julianday(?)) OR julianday(s.start_time) IS NULL OR julianday(s.end_time) IS NULL", until.Format(time.RFC3339Nano), since.Format(time.RFC3339Nano)).
		OrderExpr("s.start_time ASC, s.id ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := []AlignmentWorkRecord{}
	ids := make([]string, 0, len(rows))
	for _, v := range rows {
		ids = append(ids, v.ID)
	}
	segments, err := NewSessionSegmentRepository(r.db).ListEndedForSessions(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	bySession := map[string][]sharedtypes.SessionSegment{}
	for _, v := range segments {
		bySession[v.SessionID] = append(bySession[v.SessionID], v)
	}
	// Count all segment rows as well: an incomplete segment set must not trigger legacy fallback.
	type countRow struct {
		SessionID string
		N         int
	}
	var counts []countRow
	if len(ids) > 0 {
		err = r.db.NewSelect().
			TableExpr("session_segments").
			ColumnExpr("session_id, COUNT(*) AS n").
			Where("user_id = ?", userID).
			Where("session_id IN (?)", bun.In(ids)).
			Group("session_id").
			Scan(ctx, &counts)
		if err != nil {
			return nil, err
		}
	}
	count := map[string]int{}
	for _, v := range counts {
		count[v.SessionID] = v.N
	}
	for _, parent := range rows {
		start, e1 := time.Parse(time.RFC3339Nano, parent.StartTime)
		end, e2 := time.Parse(time.RFC3339Nano, parent.EndTime)
		if e1 != nil || e2 != nil || !end.After(start) {
			return nil, fmt.Errorf(
				"alignment: session %s has invalid timestamps; repair its session history",
				parent.ID,
			)
		}
		list := bySession[parent.ID]
		if count[parent.ID] != len(list) {
			return nil, fmt.Errorf(
				"alignment: ended session %s has an open segment; repair its session history",
				parent.ID,
			)
		}
		if count[parent.ID] == 0 {
			seconds := int(end.Sub(start).Seconds())
			located := true
			if parent.DurationSeconds != nil {
				seconds = *parent.DurationSeconds
				located = seconds >= 0 && absAlignment(seconds-int(end.Sub(start).Seconds())) <= 1
			}
			if seconds < 0 {
				return nil, fmt.Errorf("alignment: session %s has negative duration", parent.ID)
			}
			out = append(
				out,
				AlignmentWorkRecord{parent.ID, parent.IssueID, start, end, seconds, located},
			)
			continue
		}
		for _, segment := range list {
			if segment.SegmentType != sharedtypes.SessionSegmentWork {
				continue
			}
			a, e1 := time.Parse(time.RFC3339Nano, segment.StartTime)
			b, e2 := time.Parse(time.RFC3339Nano, *segment.EndTime)
			if e1 != nil || e2 != nil || b.Before(a) || a.Before(start) || b.After(end) {
				return nil, fmt.Errorf(
					"alignment: session %s has invalid work segment timestamps",
					parent.ID,
				)
			}
			seconds := int(b.Sub(a).Seconds())
			located := true
			if segment.ElapsedOffsetSeconds != nil && *segment.ElapsedOffsetSeconds != 0 {
				seconds += *segment.ElapsedOffsetSeconds
				located = false
				a, b = start, end
			}
			if seconds < 0 {
				return nil, fmt.Errorf(
					"alignment: session %s has negative work duration",
					parent.ID,
				)
			}
			if b.After(since) && a.Before(until) && seconds > 0 {
				out = append(
					out,
					AlignmentWorkRecord{parent.ID, parent.IssueID, a, b, seconds, located},
				)
			}
		}
	}
	return out, nil
}
func absAlignment(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
