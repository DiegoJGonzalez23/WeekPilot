package httpapi

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/domain"
)

var (
	sleepRegex        = regexp.MustCompile(`(?i)(\d{1,2})\s*(hours?|hrs?)\s+of sleep`)
	afterRegex        = regexp.MustCompile(`(?i)\bafter\s+([0-9]{1,2}(?::[0-9]{2})?\s*(?:am|pm)?)`)
	beforeRegex       = regexp.MustCompile(`(?i)\bbefore\s+([0-9]{1,2}(?::[0-9]{2})?\s*(?:am|pm)?)`)
	rangeRegex        = regexp.MustCompile(`(?i)(?:from\s+)?([0-9]{1,2}(?::[0-9]{2})?\s*(?:am|pm)?)\s+(?:to|-)\s+([0-9]{1,2}(?::[0-9]{2})?\s*(?:am|pm)?)`)
	numberRegex       = regexp.MustCompile(`\b(\d{1,2})\b`)
	weekdayScopeNames = []string{"weekdays", "weekends", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
)

type parseQuickPreferencesInputRequest struct {
	Input string `json:"input"`
}

type parseQuickPreferencesInputResponse struct {
	Preferences    preferencesResponse `json:"preferences"`
	AppliedChanges []string            `json:"applied_changes"`
}

func (a *API) handleParseQuickPreferencesInput(w http.ResponseWriter, r *http.Request) {
	var req parseQuickPreferencesInputRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid JSON body")
		return
	}

	if strings.TrimSpace(req.Input) == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "input is required")
		return
	}

	bundle, err := a.store.GetPreferencesBundle(r.Context(), a.demoUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load preferences")
		return
	}

	response := toPreferencesResponse(bundle)
	applied := applyQuickPreferenceInput(&response, req.Input)

	writeJSON(w, http.StatusOK, parseQuickPreferencesInputResponse{
		Preferences:    response,
		AppliedChanges: applied,
	})
}

func applyQuickPreferenceInput(response *preferencesResponse, input string) []string {
	lower := strings.ToLower(input)
	applied := make([]string, 0)

	if changes := applySleepPhrase(response, lower); changes != "" {
		applied = append(applied, changes)
	}
	if changes := applyAvailabilityPhrases(response, lower); len(changes) > 0 {
		applied = append(applied, changes...)
	}
	if changes := applyTargetPhrases(response, lower); len(changes) > 0 {
		applied = append(applied, changes...)
	}

	return applied
}

func applySleepPhrase(response *preferencesResponse, input string) string {
	match := sleepRegex.FindStringSubmatch(input)
	if len(match) < 2 {
		return ""
	}

	hours, err := strconv.Atoi(match[1])
	if err != nil || hours <= 0 || hours > 16 {
		return ""
	}

	wake := "08:00"
	if response.WakeTime != nil && *response.WakeTime != "" {
		wake = *response.WakeTime
	}
	wakeTime, err := time.Parse("15:04", wake)
	if err != nil {
		return ""
	}

	sleepAt := time.Date(2000, 1, 2, wakeTime.Hour(), wakeTime.Minute(), 0, 0, time.UTC).
		Add(-time.Duration(hours) * time.Hour)
	formatted := sleepAt.Format("15:04")
	response.SleepTime = &formatted

	return "Set sleep duration target from your wake time"
}

func applyAvailabilityPhrases(response *preferencesResponse, input string) []string {
	applied := make([]string, 0)
	for _, scope := range weekdayScopeNames {
		if !strings.Contains(input, scope) {
			continue
		}

		segment := sliceAroundScope(input, scope)
		start, end, ok := parseTimeWindowHints(segment)
		if !ok {
			continue
		}

		for _, day := range scopeDays(scope) {
			existing := getAvailabilityForDay(&response.WeeklyAvailability, day)
			if len(existing) == 0 {
				existing = []timeWindowResponse{{}}
			}
			current := existing[0]
			if start != nil {
				current.Start = start
			}
			if end != nil {
				current.End = end
			}
			setAvailabilityForDay(&response.WeeklyAvailability, day, []timeWindowResponse{current})
		}

		applied = append(applied, "Updated "+scope+" availability")
	}

	return dedupeStrings(applied)
}

func applyTargetPhrases(response *preferencesResponse, input string) []string {
	applied := make([]string, 0)
	segments := splitQuickInput(input)
	for _, segment := range segments {
		category := detectCategory(segment)
		if category == "" {
			continue
		}

		sessions := parseFrequency(segment)
		if sessions == 0 {
			continue
		}
		duration := parseDuration(segment, category)
		start, end, _ := parseTimeWindowHints(segment)

		target := weeklyTargetResponse{
			Category:           category,
			SessionsPerWeek:    int32(sessions),
			DurationMinutes:    int32(duration),
			PreferredStartTime: start,
			PreferredEndTime:   end,
		}

		upsertWeeklyTarget(response, target)
		applied = append(applied, "Updated "+strings.ReplaceAll(category, "_", " ")+" target")
	}

	return dedupeStrings(applied)
}

func splitQuickInput(input string) []string {
	normalized := strings.NewReplacer(";", ",", ".", ",", "\n", ",").Replace(input)
	parts := strings.Split(normalized, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		for _, inner := range strings.Split(part, " and ") {
			trimmed := strings.TrimSpace(inner)
			if trimmed != "" {
				items = append(items, trimmed)
			}
		}
	}
	return items
}

func detectCategory(segment string) string {
	switch {
	case containsAny(segment, "workout", "exercise", "gym", "lift", "run"):
		return domain.TaskCategoryWorkout
	case containsAny(segment, "reading", "read", "book"):
		return domain.TaskCategoryReading
	case containsAny(segment, "deep work", "study", "coding", "write", "writing"):
		return domain.TaskCategoryDeepWork
	case containsAny(segment, "admin", "email", "errands", "paperwork"):
		return domain.TaskCategoryAdmin
	case containsAny(segment, "personal", "family", "chores"):
		return domain.TaskCategoryPersonal
	default:
		return ""
	}
}

func parseFrequency(segment string) int {
	switch {
	case strings.Contains(segment, "daily"), strings.Contains(segment, "every day"):
		return 7
	case strings.Contains(segment, "twice"):
		return 2
	case strings.Contains(segment, "once"):
		return 1
	case strings.Contains(segment, "three times"):
		return 3
	case strings.Contains(segment, "four times"):
		return 4
	case strings.Contains(segment, "five times"):
		return 5
	}

	match := regexp.MustCompile(`(?i)(\d{1,2})\s*(x|times?)`).FindStringSubmatch(segment)
	if len(match) >= 2 {
		value, _ := strconv.Atoi(match[1])
		return value
	}

	match = regexp.MustCompile(`(?i)(\d{1,2})\s*(?:times?)?\s*(?:a|per)?\s*week`).FindStringSubmatch(segment)
	if len(match) >= 2 {
		value, _ := strconv.Atoi(match[1])
		return value
	}

	return 0
}

func parseDuration(segment, category string) int {
	switch {
	case strings.Contains(segment, "an hour"), strings.Contains(segment, "1 hour"):
		return 60
	case strings.Contains(segment, "half hour"):
		return 30
	}

	match := regexp.MustCompile(`(?i)for\s+(\d{1,3})\s*(minutes?|mins?)`).FindStringSubmatch(segment)
	if len(match) >= 2 {
		value, _ := strconv.Atoi(match[1])
		return value
	}

	match = regexp.MustCompile(`(?i)for\s+(\d{1,2})\s*(hours?|hrs?)`).FindStringSubmatch(segment)
	if len(match) >= 2 {
		value, _ := strconv.Atoi(match[1])
		return value * 60
	}

	switch category {
	case domain.TaskCategoryReading:
		return 45
	case domain.TaskCategoryWorkout:
		return 60
	case domain.TaskCategoryDeepWork:
		return 90
	case domain.TaskCategoryAdmin:
		return 30
	default:
		return 60
	}
}

func parseTimeWindowHints(segment string) (*string, *string, bool) {
	if containsAny(segment, "morning") {
		return stringPointer("06:00"), stringPointer("11:00"), true
	}
	if containsAny(segment, "afternoon") {
		return stringPointer("12:00"), stringPointer("17:00"), true
	}
	if containsAny(segment, "evening") {
		return stringPointer("17:00"), stringPointer("21:00"), true
	}
	if containsAny(segment, "night") {
		return stringPointer("21:00"), stringPointer("23:30"), true
	}

	if match := rangeRegex.FindStringSubmatch(segment); len(match) >= 3 {
		start := parseLooseClock(match[1])
		end := parseLooseClock(match[2])
		if start != nil && end != nil {
			return start, end, true
		}
	}
	if match := afterRegex.FindStringSubmatch(segment); len(match) >= 2 {
		start := parseLooseClock(match[1])
		if start != nil {
			return start, nil, true
		}
	}
	if match := beforeRegex.FindStringSubmatch(segment); len(match) >= 2 {
		end := parseLooseClock(match[1])
		if end != nil {
			return nil, end, true
		}
	}

	return nil, nil, false
}

func parseLooseClock(raw string) *string {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	normalized = strings.ReplaceAll(normalized, " ", "")
	layouts := []string{"3pm", "3:04pm", "15:04", "15"}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, normalized); err == nil {
			value := parsed.Format("15:04")
			return &value
		}
	}
	if match := numberRegex.FindStringSubmatch(normalized); len(match) >= 2 {
		value, err := strconv.Atoi(match[1])
		if err == nil && value >= 0 && value <= 23 {
			formatted := time.Date(0, 1, 1, value, 0, 0, 0, time.UTC).Format("15:04")
			return &formatted
		}
	}
	return nil
}

func upsertWeeklyTarget(response *preferencesResponse, target weeklyTargetResponse) {
	for index, existing := range response.WeeklyTargets {
		if existing.Category != target.Category {
			continue
		}
		response.WeeklyTargets[index] = target
		return
	}
	response.WeeklyTargets = append(response.WeeklyTargets, target)
}

func sliceAroundScope(input, scope string) string {
	index := strings.Index(input, scope)
	if index == -1 {
		return input
	}
	end := len(input)
	if next := strings.IndexAny(input[index:], ",.;"); next != -1 {
		end = index + next
	}
	return input[index:end]
}

func scopeDays(scope string) []string {
	switch scope {
	case "weekdays":
		return []string{"monday", "tuesday", "wednesday", "thursday", "friday"}
	case "weekends":
		return []string{"saturday", "sunday"}
	default:
		return []string{scope}
	}
}

func getAvailabilityForDay(response *weeklyAvailabilityResponse, day string) []timeWindowResponse {
	switch day {
	case "monday":
		return response.Monday
	case "tuesday":
		return response.Tuesday
	case "wednesday":
		return response.Wednesday
	case "thursday":
		return response.Thursday
	case "friday":
		return response.Friday
	case "saturday":
		return response.Saturday
	default:
		return response.Sunday
	}
}

func setAvailabilityForDay(response *weeklyAvailabilityResponse, day string, value []timeWindowResponse) {
	switch day {
	case "monday":
		response.Monday = value
	case "tuesday":
		response.Tuesday = value
	case "wednesday":
		response.Wednesday = value
	case "thursday":
		response.Thursday = value
	case "friday":
		response.Friday = value
	case "saturday":
		response.Saturday = value
	case "sunday":
		response.Sunday = value
	}
}

func containsAny(input string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(input, candidate) {
			return true
		}
	}
	return false
}

func dedupeStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

func stringPointer(value string) *string {
	return &value
}
