package planner

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestGenerateProducesNonOverlappingBlocks(t *testing.T) {
	location := mustLocation(t, "America/New_York")
	weekStart := time.Date(2026, 4, 27, 10, 0, 0, 0, location)

	result, err := Generate(GenerateInput{
		WeekStartDate: weekStart,
		Location:      location,
		Preferences:   defaultPreferences(),
		Tasks: []Task{
			newTask("Task A", 120, 1, time.Date(2026, 4, 28, 18, 0, 0, 0, time.UTC)),
			newTask("Task B", 90, 2, time.Date(2026, 4, 29, 18, 0, 0, 0, time.UTC)),
			newTask("Task C", 60, 3, time.Date(2026, 4, 30, 18, 0, 0, 0, time.UTC)),
		},
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	for i := 1; i < len(result.Blocks); i++ {
		if !result.Blocks[i].StartAt.After(result.Blocks[i-1].EndAt) && !result.Blocks[i].StartAt.Equal(result.Blocks[i-1].EndAt) {
			t.Fatalf("blocks overlap: %#v and %#v", result.Blocks[i-1], result.Blocks[i])
		}
	}
}

func TestGenerateSchedulesBeforeDueDateWhenCapacityExists(t *testing.T) {
	location := mustLocation(t, "America/New_York")
	dueAt := time.Date(2026, 4, 27, 20, 0, 0, 0, location).UTC()

	result, err := Generate(GenerateInput{
		WeekStartDate: time.Date(2026, 4, 27, 9, 0, 0, 0, location),
		Location:      location,
		Preferences:   defaultPreferences(),
		Tasks: []Task{
			newTask("Urgent task", 120, 1, dueAt),
		},
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if len(result.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(result.Blocks))
	}

	if result.Blocks[0].EndAt.After(dueAt) {
		t.Fatalf("expected block to finish before due date, got end=%s due=%s", result.Blocks[0].EndAt, dueAt)
	}
}

func TestGenerateIsStableForFixedInput(t *testing.T) {
	location := mustLocation(t, "America/New_York")
	input := GenerateInput{
		WeekStartDate: time.Date(2026, 4, 27, 9, 0, 0, 0, location),
		Location:      location,
		Preferences:   defaultPreferences(),
		Tasks: []Task{
			newTask("A", 60, 1, time.Date(2026, 4, 28, 18, 0, 0, 0, time.UTC)),
			newTask("B", 90, 2, time.Date(2026, 4, 29, 18, 0, 0, 0, time.UTC)),
			newTask("C", 45, 3, time.Date(2026, 4, 30, 18, 0, 0, 0, time.UTC)),
		},
	}

	first, err := Generate(input)
	if err != nil {
		t.Fatalf("first Generate returned error: %v", err)
	}

	second, err := Generate(input)
	if err != nil {
		t.Fatalf("second Generate returned error: %v", err)
	}

	if len(first.Blocks) != len(second.Blocks) {
		t.Fatalf("block count mismatch: %d vs %d", len(first.Blocks), len(second.Blocks))
	}

	for i := range first.Blocks {
		if first.Blocks[i].TaskID != second.Blocks[i].TaskID ||
			!first.Blocks[i].StartAt.Equal(second.Blocks[i].StartAt) ||
			!first.Blocks[i].EndAt.Equal(second.Blocks[i].EndAt) {
			t.Fatalf("planner output is not stable: %#v vs %#v", first.Blocks[i], second.Blocks[i])
		}
	}

	if !slices.Equal(first.UnscheduledTasks, second.UnscheduledTasks) {
		t.Fatalf("unscheduled tasks mismatch: %v vs %v", first.UnscheduledTasks, second.UnscheduledTasks)
	}
}

func TestGenerateRespectsPreferredStartWindowWhenCapacityExists(t *testing.T) {
	location := mustLocation(t, "America/New_York")
	preferredStart := int64(17 * time.Hour / time.Microsecond)
	preferredEnd := int64(22 * time.Hour / time.Microsecond)

	result, err := Generate(GenerateInput{
		WeekStartDate: time.Date(2026, 4, 27, 9, 0, 0, 0, location),
		Location:      location,
		Preferences:   defaultPreferences(),
		Tasks: []Task{
			{
				ScheduleKey:              uuid.NewString(),
				Title:                    "Workout",
				Category:                 "workout",
				PreferredStartTime:       &preferredStart,
				PreferredEndTime:         &preferredEnd,
				EstimatedDurationMinutes: 60,
				Priority:                 1,
				CreatedAt:                time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC),
			},
		},
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if len(result.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(result.Blocks))
	}

	localStart := result.Blocks[0].StartAt.In(location)
	if localStart.Hour() < 17 {
		t.Fatalf("expected preferred start after 17:00, got %s", localStart)
	}
}

func defaultPreferences() Preferences {
	return Preferences{
		WakeTimeMicroseconds:          8 * int64(time.Hour/time.Microsecond),
		SleepTimeMicroseconds:         0,
		DeepWorkStartTimeMicroseconds: 9 * int64(time.Hour/time.Microsecond),
		DeepWorkEndTimeMicroseconds:   12 * int64(time.Hour/time.Microsecond),
		BufferMinutes:                 15,
		DefaultTaskDurationMinutes:    60,
	}
}

func newTask(title string, minutes int32, priority int16, dueAt time.Time) Task {
	taskID := uuid.New()
	return Task{
		ScheduleKey:              taskID.String(),
		TaskID:                   &taskID,
		Title:                    title,
		Category:                 "general",
		DueAt:                    &dueAt,
		EstimatedDurationMinutes: minutes,
		Priority:                 priority,
		CreatedAt:                time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC),
	}
}

func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()

	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("failed to load location: %v", err)
	}

	return location
}
