package domain

const (
	TaskStatusOpen       = "open"
	TaskStatusScheduled  = "scheduled"
	TaskStatusInProgress = "in_progress"
	TaskStatusDone       = "done"
	TaskStatusCancelled  = "cancelled"
)

const (
	TaskCategoryGeneral  = "general"
	TaskCategoryDeepWork = "deep_work"
	TaskCategoryWorkout  = "workout"
	TaskCategoryReading  = "reading"
	TaskCategoryAdmin    = "admin"
	TaskCategoryPersonal = "personal"
)

func IsValidTaskStatus(status string) bool {
	switch status {
	case TaskStatusOpen, TaskStatusScheduled, TaskStatusInProgress, TaskStatusDone, TaskStatusCancelled:
		return true
	default:
		return false
	}
}

func IsValidTaskCategory(category string) bool {
	switch category {
	case TaskCategoryGeneral, TaskCategoryDeepWork, TaskCategoryWorkout, TaskCategoryReading, TaskCategoryAdmin, TaskCategoryPersonal:
		return true
	default:
		return false
	}
}
