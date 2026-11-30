package calendar

func (s ScoreSelection) alignmentLoaded(date string) bool {
	_, ok := s.Alignment[date]
	return ok || s.AlignmentError != ""
}
