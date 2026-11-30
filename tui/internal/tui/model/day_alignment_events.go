package model

func alignmentEventInvalidates(event string) bool {
	switch event {
	case "settings.changed",
		"data.reset",
		"issue.created",
		"issue.updated",
		"issue.deleted",
		"session.ended",
		"session.history_changed",
		"day.start",
		"day.end":
		return true
	default:
		return false
	}
}
