package domain

const (
	PlanStatusActive     = "active"
	PlanStatusSuperseded = "superseded"
)

const (
	PlanBlockStatusScheduled = "scheduled"
	PlanBlockStatusCompleted = "completed"
	PlanBlockStatusMissed    = "missed"
	PlanBlockStatusSkipped   = "skipped"
)

func IsValidPlanBlockStatus(status string) bool {
	switch status {
	case PlanBlockStatusScheduled, PlanBlockStatusCompleted, PlanBlockStatusMissed, PlanBlockStatusSkipped:
		return true
	default:
		return false
	}
}
