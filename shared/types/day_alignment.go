package types

// DayAlignmentStatus distinguishes missing evidence from measured zero alignment.
type DayAlignmentStatus string

const (
	DayAlignmentAssessed    DayAlignmentStatus = "assessed"
	DayAlignmentPartial     DayAlignmentStatus = "partial"
	DayAlignmentNotAssessed DayAlignmentStatus = "not_assessed"
	DayAlignmentAway        DayAlignmentStatus = "away"
	DayAlignmentFuture      DayAlignmentStatus = "future"
)

// DayAlignmentReason explains why a component could not be assessed.
type DayAlignmentReason string

const (
	AlignmentAway               DayAlignmentReason = "away"
	AlignmentFuture             DayAlignmentReason = "future"
	AlignmentNoWork             DayAlignmentReason = "no_work"
	AlignmentNoPlan             DayAlignmentReason = "no_plan"
	AlignmentMissingBoundaries  DayAlignmentReason = "missing_boundaries"
	AlignmentUnlocatedWork      DayAlignmentReason = "unlocated_work"
	AlignmentOverlapCountedOnce DayAlignmentReason = "overlap_counted_once"
)

// DayAlignmentDay describes recorded attention and work-window alignment for one logical day.
type DayAlignmentDay struct {
	Date                 string               `json:"date"`
	Score                *int                 `json:"score"`
	PlanPercent          *float64             `json:"planPercent"`
	RhythmPercent        *float64             `json:"rhythmPercent"`
	Status               DayAlignmentStatus   `json:"status"`
	Reasons              []DayAlignmentReason `json:"reasons"`
	WorkedSeconds        int                  `json:"workedSeconds"`
	PlannedWorkedSeconds int                  `json:"plannedWorkedSeconds"`
	InsideWindowSeconds  int                  `json:"insideWindowSeconds"`
	UnlocatedWorkSeconds int                  `json:"unlocatedWorkSeconds"`
	Provisional          bool                 `json:"provisional"`
	WorkDataComplete     bool                 `json:"workDataComplete"`
	BoundaryBasis        string               `json:"boundaryBasis"`
	Timezone             string               `json:"timezone"`
	ReportStart          string               `json:"reportStart"`
	ReportEnd            string               `json:"reportEnd"`
	WindowStart          string               `json:"windowStart"`
	WindowEnd            string               `json:"windowEnd"`
}

// DayAlignmentSummary averages daily assessments without weighting long days more heavily.
type DayAlignmentSummary struct {
	Reasons            []DayAlignmentReason `json:"reasons"`
	StartDate          string               `json:"startDate"`
	EndDate            string               `json:"endDate"`
	AlgorithmVersion   string               `json:"algorithmVersion"`
	Score              *int                 `json:"score"`
	PlanPercent        *float64             `json:"planPercent"`
	RhythmPercent      *float64             `json:"rhythmPercent"`
	Status             DayAlignmentStatus   `json:"status"`
	AssessedDays       int                  `json:"assessedDays"`
	PlanAssessedDays   int                  `json:"planAssessedDays"`
	RhythmAssessedDays int                  `json:"rhythmAssessedDays"`
	AwayDays           int                  `json:"awayDays"`
	UnassessedDays     int                  `json:"unassessedDays"`
	FutureDays         int                  `json:"futureDays"`
	BoundaryBasis      string               `json:"boundaryBasis"`
	Provisional        bool                 `json:"provisional"`
}
