package planner

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/domain"
	"github.com/google/uuid"
)

type Preferences struct {
	WakeTimeMicroseconds          int64
	SleepTimeMicroseconds         int64
	DeepWorkStartTimeMicroseconds int64
	DeepWorkEndTimeMicroseconds   int64
	BufferMinutes                 int32
	DefaultTaskDurationMinutes    int32
	AvailabilityByWeekday         map[int][]AvailabilityWindow
}

type AvailabilityWindow struct {
	StartMicroseconds int64
	EndMicroseconds   int64
}

type Task struct {
	ScheduleKey              string
	TaskID                   *uuid.UUID
	Title                    string
	Category                 string
	DueAt                    *time.Time
	PreferredStartTime       *int64
	PreferredEndTime         *int64
	EstimatedDurationMinutes int32
	Priority                 int16
	CreatedAt                time.Time
}

type GenerateInput struct {
	WeekStartDate time.Time
	Location      *time.Location
	Preferences   Preferences
	Tasks         []Task
	Targets       []Target
}

type Target struct {
	Category           string
	SessionsPerWeek    int32
	DurationMinutes    int32
	PreferredStartTime *int64
	PreferredEndTime   *int64
}

type Block struct {
	TaskID           *uuid.UUID
	Title            string
	Category         string
	StartAt          time.Time
	EndAt            time.Time
	Source           string
	Locked           bool
	CompletionStatus string
	RationaleText    string
}

type Result struct {
	WeekStartDate    time.Time
	Blocks           []Block
	UnscheduledTasks []uuid.UUID
}

type window struct {
	start time.Time
	end   time.Time
}

func Generate(input GenerateInput) (Result, error) {
	if input.Location == nil {
		return Result{}, errors.New("location is required")
	}

	weekStart := StartOfWeek(input.WeekStartDate, input.Location)
	windows, err := buildWeeklyWindows(weekStart, input.Location, input.Preferences)
	if err != nil {
		return Result{}, err
	}

	tasks := append([]Task(nil), input.Tasks...)
	tasks = append(tasks, targetTasks(input.Targets, weekStart, input.Location)...)
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].DueAt != nil && tasks[j].DueAt != nil && !tasks[i].DueAt.Equal(*tasks[j].DueAt) {
			return tasks[i].DueAt.Before(*tasks[j].DueAt)
		}
		if tasks[i].DueAt != nil && tasks[j].DueAt == nil {
			return true
		}
		if tasks[i].DueAt == nil && tasks[j].DueAt != nil {
			return false
		}
		if tasks[i].Priority != tasks[j].Priority {
			return tasks[i].Priority < tasks[j].Priority
		}
		if !tasks[i].CreatedAt.Equal(tasks[j].CreatedAt) {
			return tasks[i].CreatedAt.Before(tasks[j].CreatedAt)
		}
		return tasks[i].ScheduleKey < tasks[j].ScheduleKey
	})

	blocks := make([]Block, 0, len(tasks))
	unscheduled := make([]uuid.UUID, 0)
	buffer := time.Duration(input.Preferences.BufferMinutes) * time.Minute

	for _, task := range tasks {
		durationMinutes := task.EstimatedDurationMinutes
		if durationMinutes <= 0 {
			durationMinutes = input.Preferences.DefaultTaskDurationMinutes
		}
		if durationMinutes <= 0 {
			return Result{}, errors.New("default task duration must be greater than 0")
		}

		duration := time.Duration(durationMinutes) * time.Minute

		slot, found := findPreferredSlot(windows, duration, task, input.Location)
		rationale := "Placed in earliest available window"
		if found && (task.PreferredStartTime != nil || task.PreferredEndTime != nil) {
			rationale = "Placed within preferred time window"
		}
		if found && task.DueAt != nil {
			rationale = "Placed before due date in earliest available window"
			if task.PreferredStartTime != nil || task.PreferredEndTime != nil {
				rationale = "Placed before due date within preferred time window"
			}
		}
		if !found {
			slot, found = findSlot(windows, duration, nil)
			if found && task.DueAt != nil {
				rationale = "Placed in earliest available window after due-date capacity ran out"
			}
		}
		if !found {
			if task.TaskID != nil {
				unscheduled = append(unscheduled, *task.TaskID)
			}
			continue
		}

		commitSlot(windows, slot.dayIndex, slot.windowIndex, slot.start, slot.end, buffer)
		blocks = append(blocks, Block{
			TaskID:           task.TaskID,
			Title:            task.Title,
			Category:         task.Category,
			StartAt:          slot.start.UTC(),
			EndAt:            slot.end.UTC(),
			Source:           blockSource(task),
			Locked:           false,
			CompletionStatus: domain.PlanBlockStatusScheduled,
			RationaleText:    rationale,
		})
	}

	sort.Slice(blocks, func(i, j int) bool {
		if !blocks[i].StartAt.Equal(blocks[j].StartAt) {
			return blocks[i].StartAt.Before(blocks[j].StartAt)
		}
		return blockSortKey(blocks[i]) < blockSortKey(blocks[j])
	})

	return Result{
		WeekStartDate:    weekStart,
		Blocks:           blocks,
		UnscheduledTasks: unscheduled,
	}, nil
}

func StartOfWeek(value time.Time, location *time.Location) time.Time {
	local := value.In(location)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)

	offset := (int(midnight.Weekday()) + 6) % 7
	return midnight.AddDate(0, 0, -offset)
}

type slotChoice struct {
	dayIndex    int
	windowIndex int
	start       time.Time
	end         time.Time
}

func buildWeeklyWindows(weekStart time.Time, location *time.Location, preferences Preferences) ([][]window, error) {
	if preferences.DefaultTaskDurationMinutes <= 0 {
		return nil, errors.New("default task duration must be greater than 0")
	}

	week := make([][]window, 0, 7)
	for dayIndex := 0; dayIndex < 7; dayIndex++ {
		day := weekStart.AddDate(0, 0, dayIndex).In(location)
		windows, err := availabilityWindows(day, location, preferences, dayIndex+1)
		if err != nil {
			return nil, err
		}
		week = append(week, windows)
	}

	return week, nil
}

func preferredWindows(day time.Time, location *time.Location, base []window, preferences Preferences) []window {
	deepStart := timeOfDay(day, location, preferences.DeepWorkStartTimeMicroseconds)
	deepEnd := timeOfDay(day, location, preferences.DeepWorkEndTimeMicroseconds)
	if !deepEnd.After(deepStart) {
		return base
	}

	segments := make([]window, 0, len(base)*3)
	for _, current := range base {
		if overlap := intersectWindow(window{start: deepStart, end: deepEnd}, current); overlap != nil {
			segments = append(segments, *overlap)
		}
	}
	for _, current := range base {
		if current.start.Before(deepStart) {
			if overlap := intersectWindow(window{start: current.start, end: deepStart}, current); overlap != nil {
				segments = append(segments, *overlap)
			}
		}
	}
	for _, current := range base {
		if deepEnd.Before(current.end) {
			if overlap := intersectWindow(window{start: deepEnd, end: current.end}, current); overlap != nil {
				segments = append(segments, *overlap)
			}
		}
	}

	if len(segments) == 0 {
		return base
	}

	return segments
}

func availabilityWindows(day time.Time, location *time.Location, preferences Preferences, weekday int) ([]window, error) {
	base := make([]window, 0)
	for _, item := range preferences.AvailabilityByWeekday[weekday] {
		start := timeOfDay(day, location, item.StartMicroseconds)
		end := timeOfDay(day, location, item.EndMicroseconds)
		if !end.After(start) {
			return nil, fmt.Errorf("invalid availability window for weekday %d", weekday)
		}
		base = append(base, window{start: start, end: end})
	}

	if len(base) == 0 {
		dayStart, dayEnd, err := dayBounds(day, location, preferences.WakeTimeMicroseconds, preferences.SleepTimeMicroseconds)
		if err != nil {
			return nil, err
		}
		base = []window{{start: dayStart, end: dayEnd}}
	}

	return preferredWindows(day, location, base, preferences), nil
}

func targetTasks(targets []Target, weekStart time.Time, location *time.Location) []Task {
	items := make([]Task, 0)
	now := time.Now().UTC()
	for _, target := range targets {
		for session := int32(1); session <= target.SessionsPerWeek; session++ {
			dayIndex := spacedDayIndex(session, target.SessionsPerWeek)
			dueAt := time.Date(
				weekStart.In(location).AddDate(0, 0, dayIndex).Year(),
				weekStart.In(location).AddDate(0, 0, dayIndex).Month(),
				weekStart.In(location).AddDate(0, 0, dayIndex).Day(),
				23,
				59,
				0,
				0,
				location,
			).UTC()
			items = append(items, Task{
				ScheduleKey:              fmt.Sprintf("target:%s:%02d", target.Category, session),
				Title:                    fmt.Sprintf("%s %d", displayCategory(target.Category), session),
				Category:                 target.Category,
				DueAt:                    &dueAt,
				PreferredStartTime:       target.PreferredStartTime,
				PreferredEndTime:         target.PreferredEndTime,
				EstimatedDurationMinutes: target.DurationMinutes,
				Priority:                 2,
				CreatedAt:                now,
			})
		}
	}

	return items
}

func spacedDayIndex(session, totalSessions int32) int {
	if totalSessions <= 1 {
		return 0
	}

	return int((session - 1) * 7 / totalSessions)
}

func displayCategory(category string) string {
	switch category {
	case "deep_work":
		return "Deep work"
	case "workout":
		return "Workout"
	case "reading":
		return "Reading"
	case "admin":
		return "Admin"
	case "personal":
		return "Personal"
	default:
		return "General"
	}
}

func blockSortKey(block Block) string {
	if block.TaskID != nil {
		return block.TaskID.String()
	}

	return block.Category + ":" + block.Title
}

func blockSource(task Task) string {
	if task.TaskID != nil {
		return "task"
	}

	return "system"
}

func intersectWindow(a, b window) *window {
	start := maxTime(a.start, b.start)
	end := minTime(a.end, b.end)
	if !end.After(start) {
		return nil
	}

	return &window{start: start, end: end}
}

func dayBounds(day time.Time, location *time.Location, wakeMicroseconds, sleepMicroseconds int64) (time.Time, time.Time, error) {
	dayStart := timeOfDay(day, location, wakeMicroseconds)
	dayEnd := timeOfDay(day, location, sleepMicroseconds)
	if !dayEnd.After(dayStart) {
		dayEnd = dayEnd.Add(24 * time.Hour)
	}
	if !dayEnd.After(dayStart) {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid day bounds for %s", day.Format(time.DateOnly))
	}

	return dayStart, dayEnd, nil
}

func findSlot(week [][]window, duration time.Duration, dueAt *time.Time) (slotChoice, bool) {
	for dayIndex, windows := range week {
		for windowIndex, current := range windows {
			start := current.start
			end := start.Add(duration)
			if end.After(current.end) {
				continue
			}
			if dueAt != nil && end.After(*dueAt) {
				continue
			}

			return slotChoice{
				dayIndex:    dayIndex,
				windowIndex: windowIndex,
				start:       start,
				end:         end,
			}, true
		}
	}

	return slotChoice{}, false
}

func findPreferredSlot(week [][]window, duration time.Duration, task Task, location *time.Location) (slotChoice, bool) {
	if task.PreferredStartTime == nil && task.PreferredEndTime == nil {
		return findSlot(week, duration, task.DueAt)
	}

	for dayIndex, windows := range week {
		for windowIndex, current := range windows {
			candidate := current
			if task.PreferredStartTime != nil {
				start := timeOfDay(current.start, location, *task.PreferredStartTime)
				candidate.start = maxTime(candidate.start, start)
			}
			if task.PreferredEndTime != nil {
				end := timeOfDay(current.start, location, *task.PreferredEndTime)
				candidate.end = minTime(candidate.end, end)
			}
			if !candidate.end.After(candidate.start) {
				continue
			}

			start := candidate.start
			end := start.Add(duration)
			if end.After(candidate.end) {
				continue
			}
			if task.DueAt != nil && end.After(*task.DueAt) {
				continue
			}

			return slotChoice{
				dayIndex:    dayIndex,
				windowIndex: windowIndex,
				start:       start,
				end:         end,
			}, true
		}
	}

	return slotChoice{}, false
}

func commitSlot(week [][]window, dayIndex, windowIndex int, start, end time.Time, buffer time.Duration) {
	nextStart := end.Add(buffer)
	current := week[dayIndex][windowIndex]
	if !nextStart.Before(current.end) {
		week[dayIndex] = append(week[dayIndex][:windowIndex], week[dayIndex][windowIndex+1:]...)
		return
	}

	week[dayIndex][windowIndex].start = nextStart
}

func timeOfDay(day time.Time, location *time.Location, microseconds int64) time.Time {
	localDay := day.In(location)
	midnight := time.Date(localDay.Year(), localDay.Month(), localDay.Day(), 0, 0, 0, 0, location)
	return midnight.Add(time.Duration(microseconds) * time.Microsecond)
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
