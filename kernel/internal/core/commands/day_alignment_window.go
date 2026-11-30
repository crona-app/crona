package commands

import (
	sharedtypes "crona.work/shared/types"
	"fmt"
	"time"
)

type alignmentDayWindow struct {
	Date                                       string
	ReportStart, ReportEnd, WorkStart, WorkEnd time.Time
	HasWindow                                  bool
}

func alignmentBoundary(date time.Time, s sharedtypes.DayBoundarySchedule) (time.Time, error) {
	minutes, err := s.MinutesForWeekday(date.Weekday())
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		minutes/60,
		minutes%60,
		0,
		0,
		date.Location(),
	), nil
}

func alignmentWindows(
	date string,
	settings *sharedtypes.CoreSettings,
	location *time.Location,
) (alignmentDayWindow, error) {
	var w alignmentDayWindow
	if location == nil {
		location = time.Local
	}
	d, err := time.ParseInLocation(time.DateOnly, date, location)
	if err != nil {
		return w, fmt.Errorf("alignment date: %w", err)
	}
	w.Date = date
	w.ReportStart = d
	w.ReportEnd = d.AddDate(0, 0, 1)
	if settings == nil {
		return w, nil
	}
	start, end := settings.StartOfDay, settings.EndOfDay
	if start.Enabled {
		w.ReportStart, err = alignmentBoundary(d, start)
		if err != nil {
			return w, err
		}
		w.ReportEnd, err = alignmentBoundary(d.AddDate(0, 0, 1), start)
		if err != nil {
			return w, err
		}
	}
	if !w.ReportEnd.After(w.ReportStart) {
		return w, fmt.Errorf("alignment reporting window is not positive")
	}
	if !start.Enabled || !end.Enabled {
		return w, nil
	}
	w.WorkStart = w.ReportStart
	w.WorkEnd, err = alignmentBoundary(d, end)
	if err != nil {
		return w, err
	}
	if w.WorkEnd.Equal(w.WorkStart) {
		return w, nil
	}
	if w.WorkEnd.Before(w.WorkStart) {
		w.WorkEnd, err = alignmentBoundary(d.AddDate(0, 0, 1), end)
		if err != nil {
			return w, err
		}
	}
	if w.WorkEnd.After(w.ReportEnd) {
		w.WorkEnd = w.ReportEnd
	}
	w.HasWindow = w.WorkEnd.After(w.WorkStart)
	return w, nil
}
