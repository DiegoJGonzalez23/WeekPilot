package httpapi

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/domain"
	"github.com/diegogonzalez/weekpilot/apps/api/internal/store"
	db "github.com/diegogonzalez/weekpilot/apps/api/internal/store/sqlc"
)

var weekdays = []string{
	"monday",
	"tuesday",
	"wednesday",
	"thursday",
	"friday",
	"saturday",
	"sunday",
}

type preferencesResponse struct {
	WakeTime                   *string                    `json:"wake_time,omitempty"`
	SleepTime                  *string                    `json:"sleep_time,omitempty"`
	DeepWorkStartTime          *string                    `json:"deep_work_start_time,omitempty"`
	DeepWorkEndTime            *string                    `json:"deep_work_end_time,omitempty"`
	BufferMinutes              int32                      `json:"buffer_minutes"`
	DefaultTaskDurationMinutes int32                      `json:"default_task_duration_minutes"`
	CategoryWindows            categoryWindowsResponse    `json:"category_windows"`
	WeeklyAvailability         weeklyAvailabilityResponse `json:"weekly_availability"`
	WeeklyTargets              []weeklyTargetResponse     `json:"weekly_targets"`
}

type categoryWindowsResponse struct {
	General  timeWindowResponse `json:"general"`
	DeepWork timeWindowResponse `json:"deep_work"`
	Workout  timeWindowResponse `json:"workout"`
	Reading  timeWindowResponse `json:"reading"`
	Admin    timeWindowResponse `json:"admin"`
	Personal timeWindowResponse `json:"personal"`
}

type weeklyAvailabilityResponse struct {
	Monday    []timeWindowResponse `json:"monday"`
	Tuesday   []timeWindowResponse `json:"tuesday"`
	Wednesday []timeWindowResponse `json:"wednesday"`
	Thursday  []timeWindowResponse `json:"thursday"`
	Friday    []timeWindowResponse `json:"friday"`
	Saturday  []timeWindowResponse `json:"saturday"`
	Sunday    []timeWindowResponse `json:"sunday"`
}

type weeklyTargetResponse struct {
	Category           string  `json:"category"`
	SessionsPerWeek    int32   `json:"sessions_per_week"`
	DurationMinutes    int32   `json:"duration_minutes"`
	PreferredStartTime *string `json:"preferred_start_time,omitempty"`
	PreferredEndTime   *string `json:"preferred_end_time,omitempty"`
}

type timeWindowResponse struct {
	Start *string `json:"start,omitempty"`
	End   *string `json:"end,omitempty"`
}

type updatePreferencesRequest struct {
	WakeTime                   *string                         `json:"wake_time"`
	SleepTime                  *string                         `json:"sleep_time"`
	DeepWorkStartTime          *string                         `json:"deep_work_start_time"`
	DeepWorkEndTime            *string                         `json:"deep_work_end_time"`
	BufferMinutes              int32                           `json:"buffer_minutes"`
	DefaultTaskDurationMinutes int32                           `json:"default_task_duration_minutes"`
	CategoryWindows            updateCategoryWindowsRequest    `json:"category_windows"`
	WeeklyAvailability         updateWeeklyAvailabilityRequest `json:"weekly_availability"`
	WeeklyTargets              []updateWeeklyTargetRequest     `json:"weekly_targets"`
}

type updateCategoryWindowsRequest struct {
	General  updateTimeWindowRequest `json:"general"`
	DeepWork updateTimeWindowRequest `json:"deep_work"`
	Workout  updateTimeWindowRequest `json:"workout"`
	Reading  updateTimeWindowRequest `json:"reading"`
	Admin    updateTimeWindowRequest `json:"admin"`
	Personal updateTimeWindowRequest `json:"personal"`
}

type updateWeeklyAvailabilityRequest struct {
	Monday    []updateTimeWindowRequest `json:"monday"`
	Tuesday   []updateTimeWindowRequest `json:"tuesday"`
	Wednesday []updateTimeWindowRequest `json:"wednesday"`
	Thursday  []updateTimeWindowRequest `json:"thursday"`
	Friday    []updateTimeWindowRequest `json:"friday"`
	Saturday  []updateTimeWindowRequest `json:"saturday"`
	Sunday    []updateTimeWindowRequest `json:"sunday"`
}

type updateWeeklyTargetRequest struct {
	Category           string  `json:"category"`
	SessionsPerWeek    int32   `json:"sessions_per_week"`
	DurationMinutes    int32   `json:"duration_minutes"`
	PreferredStartTime *string `json:"preferred_start_time"`
	PreferredEndTime   *string `json:"preferred_end_time"`
}

type updateTimeWindowRequest struct {
	Start *string `json:"start"`
	End   *string `json:"end"`
}

func (a *API) handleGetPreferences(w http.ResponseWriter, r *http.Request) {
	bundle, err := a.store.GetPreferencesBundle(r.Context(), a.demoUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load preferences")
		return
	}

	writeJSON(w, http.StatusOK, toPreferencesResponse(bundle))
}

func (a *API) handleUpdatePreferences(w http.ResponseWriter, r *http.Request) {
	var req updatePreferencesRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid JSON body")
		return
	}

	wakeTime, err := parseClockTime(valueOrEmpty(req.WakeTime))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "wake_time must use HH:MM format")
		return
	}
	sleepTime, err := parseClockTime(valueOrEmpty(req.SleepTime))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "sleep_time must use HH:MM format")
		return
	}
	deepWorkStart, err := parseClockTime(valueOrEmpty(req.DeepWorkStartTime))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "deep_work_start_time must use HH:MM format")
		return
	}
	deepWorkEnd, err := parseClockTime(valueOrEmpty(req.DeepWorkEndTime))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "deep_work_end_time must use HH:MM format")
		return
	}
	generalStart, err := parseClockTime(valueOrEmpty(req.CategoryWindows.General.Start))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "general start must use HH:MM format")
		return
	}
	generalEnd, err := parseClockTime(valueOrEmpty(req.CategoryWindows.General.End))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "general end must use HH:MM format")
		return
	}
	workoutStart, err := parseClockTime(valueOrEmpty(req.CategoryWindows.Workout.Start))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "workout start must use HH:MM format")
		return
	}
	workoutEnd, err := parseClockTime(valueOrEmpty(req.CategoryWindows.Workout.End))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "workout end must use HH:MM format")
		return
	}
	readingStart, err := parseClockTime(valueOrEmpty(req.CategoryWindows.Reading.Start))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "reading start must use HH:MM format")
		return
	}
	readingEnd, err := parseClockTime(valueOrEmpty(req.CategoryWindows.Reading.End))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "reading end must use HH:MM format")
		return
	}
	adminStart, err := parseClockTime(valueOrEmpty(req.CategoryWindows.Admin.Start))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "admin start must use HH:MM format")
		return
	}
	adminEnd, err := parseClockTime(valueOrEmpty(req.CategoryWindows.Admin.End))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "admin end must use HH:MM format")
		return
	}
	personalStart, err := parseClockTime(valueOrEmpty(req.CategoryWindows.Personal.Start))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "personal start must use HH:MM format")
		return
	}
	personalEnd, err := parseClockTime(valueOrEmpty(req.CategoryWindows.Personal.End))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "personal end must use HH:MM format")
		return
	}

	if req.BufferMinutes < 0 {
		writeError(w, http.StatusBadRequest, "validation_error", "buffer_minutes must be zero or greater")
		return
	}
	if req.DefaultTaskDurationMinutes <= 0 {
		writeError(w, http.StatusBadRequest, "validation_error", "default_task_duration_minutes must be greater than 0")
		return
	}

	availability, err := parseWeeklyAvailability(req.WeeklyAvailability)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	targets, err := parseWeeklyTargets(req.WeeklyTargets)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	bundle, err := a.store.UpdatePreferencesBundle(r.Context(), store.UpdatePreferencesBundleInput{
		UserPreferences: db.UpdateUserPreferencesParams{
			UserID:                     a.demoUserID,
			WakeTime:                   wakeTime,
			SleepTime:                  sleepTime,
			DeepWorkStartTime:          deepWorkStart,
			DeepWorkEndTime:            deepWorkEnd,
			GeneralStartTime:           generalStart,
			GeneralEndTime:             generalEnd,
			WorkoutStartTime:           workoutStart,
			WorkoutEndTime:             workoutEnd,
			ReadingStartTime:           readingStart,
			ReadingEndTime:             readingEnd,
			AdminStartTime:             adminStart,
			AdminEndTime:               adminEnd,
			PersonalStartTime:          personalStart,
			PersonalEndTime:            personalEnd,
			BufferMinutes:              req.BufferMinutes,
			DefaultTaskDurationMinutes: req.DefaultTaskDurationMinutes,
		},
		Availability:  availability,
		WeeklyTargets: targets,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to update preferences")
		return
	}

	writeJSON(w, http.StatusOK, toPreferencesResponse(bundle))
}

func toPreferencesResponse(bundle store.PreferencesBundle) preferencesResponse {
	prefs := bundle.Preferences
	return preferencesResponse{
		WakeTime:                   timeOfDayToPointer(prefs.WakeTime),
		SleepTime:                  timeOfDayToPointer(prefs.SleepTime),
		DeepWorkStartTime:          timeOfDayToPointer(prefs.DeepWorkStartTime),
		DeepWorkEndTime:            timeOfDayToPointer(prefs.DeepWorkEndTime),
		BufferMinutes:              prefs.BufferMinutes,
		DefaultTaskDurationMinutes: prefs.DefaultTaskDurationMinutes,
		CategoryWindows: categoryWindowsResponse{
			General:  timeWindowResponse{Start: timeOfDayToPointer(prefs.GeneralStartTime), End: timeOfDayToPointer(prefs.GeneralEndTime)},
			DeepWork: timeWindowResponse{Start: timeOfDayToPointer(prefs.DeepWorkStartTime), End: timeOfDayToPointer(prefs.DeepWorkEndTime)},
			Workout:  timeWindowResponse{Start: timeOfDayToPointer(prefs.WorkoutStartTime), End: timeOfDayToPointer(prefs.WorkoutEndTime)},
			Reading:  timeWindowResponse{Start: timeOfDayToPointer(prefs.ReadingStartTime), End: timeOfDayToPointer(prefs.ReadingEndTime)},
			Admin:    timeWindowResponse{Start: timeOfDayToPointer(prefs.AdminStartTime), End: timeOfDayToPointer(prefs.AdminEndTime)},
			Personal: timeWindowResponse{Start: timeOfDayToPointer(prefs.PersonalStartTime), End: timeOfDayToPointer(prefs.PersonalEndTime)},
		},
		WeeklyAvailability: toWeeklyAvailabilityResponse(bundle.Availability),
		WeeklyTargets:      toWeeklyTargetResponses(bundle.WeeklyTargets),
	}
}

func toWeeklyAvailabilityResponse(rows []db.WeeklyAvailability) weeklyAvailabilityResponse {
	response := weeklyAvailabilityResponse{
		Monday:    []timeWindowResponse{},
		Tuesday:   []timeWindowResponse{},
		Wednesday: []timeWindowResponse{},
		Thursday:  []timeWindowResponse{},
		Friday:    []timeWindowResponse{},
		Saturday:  []timeWindowResponse{},
		Sunday:    []timeWindowResponse{},
	}

	for _, row := range rows {
		window := timeWindowResponse{
			Start: timeOfDayToPointer(row.StartTime),
			End:   timeOfDayToPointer(row.EndTime),
		}
		switch row.Weekday {
		case 1:
			response.Monday = append(response.Monday, window)
		case 2:
			response.Tuesday = append(response.Tuesday, window)
		case 3:
			response.Wednesday = append(response.Wednesday, window)
		case 4:
			response.Thursday = append(response.Thursday, window)
		case 5:
			response.Friday = append(response.Friday, window)
		case 6:
			response.Saturday = append(response.Saturday, window)
		case 7:
			response.Sunday = append(response.Sunday, window)
		}
	}

	return response
}

func toWeeklyTargetResponses(rows []db.WeeklyTarget) []weeklyTargetResponse {
	items := make([]weeklyTargetResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, weeklyTargetResponse{
			Category:           row.Category,
			SessionsPerWeek:    row.SessionsPerWeek,
			DurationMinutes:    row.DurationMinutes,
			PreferredStartTime: timeOfDayToPointer(row.PreferredStartTime),
			PreferredEndTime:   timeOfDayToPointer(row.PreferredEndTime),
		})
	}

	return items
}

func parseWeeklyAvailability(req updateWeeklyAvailabilityRequest) ([]store.AvailabilityWindowInput, error) {
	result := make([]store.AvailabilityWindowInput, 0)
	dayGroups := [][]updateTimeWindowRequest{
		req.Monday,
		req.Tuesday,
		req.Wednesday,
		req.Thursday,
		req.Friday,
		req.Saturday,
		req.Sunday,
	}

	for dayIndex, windows := range dayGroups {
		for _, window := range windows {
			if strings.TrimSpace(valueOrEmpty(window.Start)) == "" || strings.TrimSpace(valueOrEmpty(window.End)) == "" {
				return nil, errorf("%s availability windows need both start and end", weekdays[dayIndex])
			}
			start, err := parseClockTime(valueOrEmpty(window.Start))
			if err != nil {
				return nil, errorf("%s availability start must use HH:MM format", weekdays[dayIndex])
			}
			end, err := parseClockTime(valueOrEmpty(window.End))
			if err != nil {
				return nil, errorf("%s availability end must use HH:MM format", weekdays[dayIndex])
			}
			if !end.Valid || !start.Valid || end.Microseconds <= start.Microseconds {
				return nil, errorf("%s availability end must be after start", weekdays[dayIndex])
			}
			result = append(result, store.AvailabilityWindowInput{
				Weekday:   int16(dayIndex + 1),
				StartTime: start,
				EndTime:   end,
			})
		}
	}

	return result, nil
}

func parseWeeklyTargets(req []updateWeeklyTargetRequest) ([]store.WeeklyTargetInput, error) {
	targets := make([]store.WeeklyTargetInput, 0, len(req))
	for _, target := range req {
		category := strings.TrimSpace(target.Category)
		if !domain.IsValidTaskCategory(category) {
			return nil, errorf("weekly target category is invalid")
		}
		if target.SessionsPerWeek <= 0 {
			return nil, errorf("weekly target sessions_per_week must be greater than 0")
		}
		if target.DurationMinutes <= 0 {
			return nil, errorf("weekly target duration_minutes must be greater than 0")
		}
		preferredStart, err := parseClockTime(valueOrEmpty(target.PreferredStartTime))
		if err != nil {
			return nil, errorf("%s target preferred_start_time must use HH:MM format", category)
		}
		preferredEnd, err := parseClockTime(valueOrEmpty(target.PreferredEndTime))
		if err != nil {
			return nil, errorf("%s target preferred_end_time must use HH:MM format", category)
		}

		targets = append(targets, store.WeeklyTargetInput{
			Category:           category,
			SessionsPerWeek:    target.SessionsPerWeek,
			DurationMinutes:    target.DurationMinutes,
			PreferredStartTime: preferredStart,
			PreferredEndTime:   preferredEnd,
		})
	}

	return targets, nil
}

func errorf(format string, args ...any) error {
	return &validationError{message: fmt.Sprintf(format, args...)}
}

type validationError struct {
	message string
}

func (e *validationError) Error() string {
	return e.message
}
