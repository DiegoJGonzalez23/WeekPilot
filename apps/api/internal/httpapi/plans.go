package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/planner"
	"github.com/diegogonzalez/weekpilot/apps/api/internal/store"
	db "github.com/diegogonzalez/weekpilot/apps/api/internal/store/sqlc"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type generateWeekPlanRequest struct {
	WeekStartDate    *string `json:"week_start_date"`
	GenerationReason *string `json:"generation_reason"`
}

type planResponse struct {
	ID               string              `json:"id"`
	WeekStartDate    string              `json:"week_start_date"`
	VersionNumber    int32               `json:"version_number"`
	Status           string              `json:"status"`
	GenerationReason string              `json:"generation_reason"`
	CreatedAt        string              `json:"created_at"`
	Blocks           []planBlockResponse `json:"blocks"`
	UnscheduledTasks []taskResponse      `json:"unscheduled_tasks"`
	VersionHistory   []planVersionDetail `json:"version_history"`
	ChangeSummary    *planChangeSummary  `json:"change_summary,omitempty"`
}

type planBlockResponse struct {
	ID               string  `json:"id"`
	TaskID           *string `json:"task_id,omitempty"`
	Title            string  `json:"title"`
	Category         string  `json:"category"`
	StartAt          string  `json:"start_at"`
	EndAt            string  `json:"end_at"`
	Source           string  `json:"source"`
	Locked           bool    `json:"locked"`
	CompletionStatus string  `json:"completion_status"`
	RationaleText    *string `json:"rationale_text,omitempty"`
}

type planVersionDetail struct {
	ID            string `json:"id"`
	VersionNumber int32  `json:"version_number"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

type planChangeSummary struct {
	AddedBlocks     int `json:"added_blocks"`
	MovedBlocks     int `json:"moved_blocks"`
	UnchangedBlocks int `json:"unchanged_blocks"`
	RemovedBlocks   int `json:"removed_blocks"`
}

func (a *API) handleGenerateWeekPlan(w http.ResponseWriter, r *http.Request) {
	var req generateWeekPlanRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid JSON body")
		return
	}

	user, prefs, weekStartDate, ok := a.loadPlanningContext(w, r, req.WeekStartDate)
	if !ok {
		return
	}

	preferencesBundle, err := a.store.GetPreferencesBundle(r.Context(), a.demoUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load scheduling preferences")
		return
	}

	tasks, err := a.store.Queries.ListOpenTasksForWeek(r.Context(), db.ListOpenTasksForWeekParams{
		UserID: a.demoUserID,
		DueAt: pgtype.Timestamptz{
			Time:  weekStartDate.UTC(),
			Valid: true,
		},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load tasks")
		return
	}

	generatedPlan, err := planner.Generate(planner.GenerateInput{
		WeekStartDate: weekStartDate,
		Location:      mustLocation(user.Timezone),
		Preferences: planner.Preferences{
			WakeTimeMicroseconds:          prefs.WakeTime.Microseconds,
			SleepTimeMicroseconds:         prefs.SleepTime.Microseconds,
			DeepWorkStartTimeMicroseconds: prefs.DeepWorkStartTime.Microseconds,
			DeepWorkEndTimeMicroseconds:   prefs.DeepWorkEndTime.Microseconds,
			BufferMinutes:                 prefs.BufferMinutes,
			DefaultTaskDurationMinutes:    prefs.DefaultTaskDurationMinutes,
			AvailabilityByWeekday:         plannerAvailability(preferencesBundle.Availability),
		},
		Tasks:   plannerTasks(tasks, prefs),
		Targets: plannerTargets(preferencesBundle.WeeklyTargets, prefs),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to generate plan")
		return
	}

	generationReason := "manual"
	if req.GenerationReason != nil && strings.TrimSpace(*req.GenerationReason) != "" {
		generationReason = strings.TrimSpace(*req.GenerationReason)
	}

	planRecord, blocks, err := a.store.CreatePlanWithBlocks(r.Context(), store.CreatePlanInput{
		UserID:           a.demoUserID,
		WeekStartDate:    generatedPlan.WeekStartDate,
		GenerationReason: generationReason,
		Blocks:           store.PlannerDraftsFromResult(generatedPlan),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to save generated plan")
		return
	}

	response, err := a.buildPlanResponse(r.Context(), planRecord, blocks)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to build generated plan response")
		return
	}

	writeJSON(w, http.StatusCreated, response)
}

func (a *API) handleGetCurrentPlan(w http.ResponseWriter, r *http.Request) {
	_, _, weekStartDate, ok := a.loadPlanningContext(w, r, nil)
	if !ok {
		return
	}

	planRecord, blocks, err := a.store.GetCurrentPlanWithBlocks(r.Context(), a.demoUserID, weekStartDate)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "current plan not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load current plan")
		return
	}

	response, err := a.buildPlanResponse(r.Context(), planRecord, blocks)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to build current plan response")
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (a *API) handleGetPlan(w http.ResponseWriter, r *http.Request) {
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "plan ID must be a valid UUID")
		return
	}

	planRecord, blocks, err := a.store.GetPlanWithBlocks(r.Context(), planID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "plan not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load plan")
		return
	}

	if uuidToString(planRecord.UserID) != uuidToString(a.demoUserID) {
		writeError(w, http.StatusNotFound, "not_found", "plan not found")
		return
	}

	response, err := a.buildPlanResponse(r.Context(), planRecord, blocks)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to build plan response")
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (a *API) loadPlanningContext(w http.ResponseWriter, r *http.Request, requestedWeekStart *string) (db.User, db.GetUserPreferencesByUserRow, time.Time, bool) {
	user, err := a.store.Queries.GetUser(r.Context(), a.demoUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load user")
		return db.User{}, db.GetUserPreferencesByUserRow{}, time.Time{}, false
	}

	prefs, err := a.store.Queries.GetUserPreferencesByUser(r.Context(), a.demoUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load user preferences")
		return db.User{}, db.GetUserPreferencesByUserRow{}, time.Time{}, false
	}

	location := mustLocation(user.Timezone)
	weekStartDate := planner.StartOfWeek(time.Now().In(location), location)
	if requestedWeekStart != nil && strings.TrimSpace(*requestedWeekStart) != "" {
		parsed, err := time.ParseInLocation(time.DateOnly, strings.TrimSpace(*requestedWeekStart), location)
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "week_start_date must use YYYY-MM-DD format")
			return db.User{}, db.GetUserPreferencesByUserRow{}, time.Time{}, false
		}
		weekStartDate = planner.StartOfWeek(parsed, location)
	}

	return user, prefs, weekStartDate, true
}

func (a *API) buildPlanResponse(ctx context.Context, planRecord db.Plan, blocks []db.PlanBlock) (planResponse, error) {
	versions, err := a.store.Queries.ListPlansForWeek(ctx, db.ListPlansForWeekParams{
		UserID:        planRecord.UserID,
		WeekStartDate: planRecord.WeekStartDate,
	})
	if err != nil {
		return planResponse{}, err
	}

	unscheduledTasks, err := a.unscheduledTasksForPlan(ctx, planRecord, blocks)
	if err != nil {
		return planResponse{}, err
	}

	response := toPlanResponse(planRecord, blocks)
	response.UnscheduledTasks = unscheduledTasks
	response.VersionHistory = toPlanVersionHistory(versions)

	if previous := previousVersion(versions, planRecord.ID); previous != nil {
		previousBlocks, err := a.store.Queries.ListPlanBlocksByPlan(ctx, previous.ID)
		if err != nil {
			return planResponse{}, err
		}
		summary := summarizePlanChanges(blocks, previousBlocks)
		response.ChangeSummary = &summary
	}

	return response, nil
}

func toPlanResponse(planRecord db.Plan, blocks []db.PlanBlock) planResponse {
	responseBlocks := make([]planBlockResponse, 0, len(blocks))
	for _, block := range blocks {
		responseBlocks = append(responseBlocks, planBlockResponse{
			ID:               uuidToString(block.ID),
			TaskID:           optionalUUIDString(block.TaskID),
			Title:            block.Title,
			Category:         block.Category,
			StartAt:          block.StartAt.Time.UTC().Format(time.RFC3339),
			EndAt:            block.EndAt.Time.UTC().Format(time.RFC3339),
			Source:           block.Source,
			Locked:           block.Locked,
			CompletionStatus: block.CompletionStatus,
			RationaleText:    textToPointer(block.RationaleText),
		})
	}

	return planResponse{
		ID:               uuidToString(planRecord.ID),
		WeekStartDate:    planRecord.WeekStartDate.Time.Format(time.DateOnly),
		VersionNumber:    planRecord.VersionNumber,
		Status:           planRecord.Status,
		GenerationReason: planRecord.GenerationReason,
		CreatedAt:        planRecord.CreatedAt.Time.UTC().Format(time.RFC3339),
		Blocks:           responseBlocks,
	}
}

func (a *API) unscheduledTasksForPlan(ctx context.Context, planRecord db.Plan, blocks []db.PlanBlock) ([]taskResponse, error) {
	tasks, err := a.store.Queries.ListOpenTasksForWeek(ctx, db.ListOpenTasksForWeekParams{
		UserID: planRecord.UserID,
		DueAt: pgtype.Timestamptz{
			Time:  planRecord.WeekStartDate.Time.UTC(),
			Valid: true,
		},
	})
	if err != nil {
		return nil, err
	}

	scheduledTaskIDs := make(map[[16]byte]struct{}, len(blocks))
	for _, block := range blocks {
		if block.TaskID.Valid {
			scheduledTaskIDs[block.TaskID.Bytes] = struct{}{}
		}
	}

	unscheduled := make([]taskResponse, 0)
	for _, task := range tasks {
		if _, exists := scheduledTaskIDs[task.ID.Bytes]; exists {
			continue
		}
		unscheduled = append(unscheduled, toTaskResponse(task))
	}

	return unscheduled, nil
}

func toPlanVersionHistory(versions []db.Plan) []planVersionDetail {
	items := make([]planVersionDetail, 0, len(versions))
	for _, version := range versions {
		items = append(items, planVersionDetail{
			ID:            uuidToString(version.ID),
			VersionNumber: version.VersionNumber,
			Status:        version.Status,
			CreatedAt:     version.CreatedAt.Time.UTC().Format(time.RFC3339),
		})
	}

	return items
}

func previousVersion(versions []db.Plan, currentPlanID pgtype.UUID) *db.Plan {
	for _, version := range versions {
		if version.ID == currentPlanID {
			continue
		}

		item := version
		return &item
	}

	return nil
}

func summarizePlanChanges(currentBlocks, previousBlocks []db.PlanBlock) planChangeSummary {
	currentByKey := make(map[string]db.PlanBlock, len(currentBlocks))
	previousByKey := make(map[string]db.PlanBlock, len(previousBlocks))

	for _, block := range currentBlocks {
		currentByKey[planBlockIdentity(block)] = block
	}
	for _, block := range previousBlocks {
		previousByKey[planBlockIdentity(block)] = block
	}

	summary := planChangeSummary{}
	for key, current := range currentByKey {
		previous, exists := previousByKey[key]
		if !exists {
			summary.AddedBlocks++
			continue
		}

		if current.StartAt.Time.Equal(previous.StartAt.Time) &&
			current.EndAt.Time.Equal(previous.EndAt.Time) &&
			current.Category == previous.Category {
			summary.UnchangedBlocks++
			continue
		}

		summary.MovedBlocks++
	}

	for key := range previousByKey {
		if _, exists := currentByKey[key]; exists {
			continue
		}
		summary.RemovedBlocks++
	}

	return summary
}

func planBlockIdentity(block db.PlanBlock) string {
	if block.TaskID.Valid {
		return uuidToString(block.TaskID)
	}

	return block.Source + ":" + block.Category + ":" + block.Title
}

func plannerTasks(tasks []db.ListOpenTasksForWeekRow, prefs db.GetUserPreferencesByUserRow) []planner.Task {
	items := make([]planner.Task, 0, len(tasks))
	for _, task := range tasks {
		preferredStartTime := timePreferencePointer(task.PreferredStartTime)
		preferredEndTime := timePreferencePointer(task.PreferredEndTime)
		if preferredStartTime == nil && preferredEndTime == nil {
			preferredStartTime, preferredEndTime = categoryDefaultWindow(task.Category, prefs)
		}

		taskID := uuid.UUID(task.ID.Bytes)
		item := planner.Task{
			ScheduleKey:              taskID.String(),
			TaskID:                   &taskID,
			Title:                    task.Title,
			Category:                 task.Category,
			DueAt:                    timeToPointer(task.DueAt),
			PreferredStartTime:       preferredStartTime,
			PreferredEndTime:         preferredEndTime,
			EstimatedDurationMinutes: task.EstimatedDurationMinutes,
			Priority:                 task.Priority,
			CreatedAt:                task.CreatedAt.Time.UTC(),
		}
		items = append(items, item)
	}

	return items
}

func plannerTargets(targets []db.WeeklyTarget, prefs db.GetUserPreferencesByUserRow) []planner.Target {
	items := make([]planner.Target, 0, len(targets))
	for _, target := range targets {
		preferredStart := timePreferencePointer(target.PreferredStartTime)
		preferredEnd := timePreferencePointer(target.PreferredEndTime)
		if preferredStart == nil && preferredEnd == nil {
			preferredStart, preferredEnd = categoryDefaultWindow(target.Category, prefs)
		}

		items = append(items, planner.Target{
			Category:           target.Category,
			SessionsPerWeek:    target.SessionsPerWeek,
			DurationMinutes:    target.DurationMinutes,
			PreferredStartTime: preferredStart,
			PreferredEndTime:   preferredEnd,
		})
	}

	return items
}

func plannerAvailability(rows []db.WeeklyAvailability) map[int][]planner.AvailabilityWindow {
	items := make(map[int][]planner.AvailabilityWindow)
	for _, row := range rows {
		weekday := int(row.Weekday)
		items[weekday] = append(items[weekday], planner.AvailabilityWindow{
			StartMicroseconds: row.StartTime.Microseconds,
			EndMicroseconds:   row.EndTime.Microseconds,
		})
	}

	return items
}

func optionalUUIDString(value pgtype.UUID) *string {
	if !value.Valid {
		return nil
	}

	id := uuid.UUID(value.Bytes).String()
	return &id
}

func mustLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}

	return location
}

func timePreferencePointer(value pgtype.Time) *int64 {
	if !value.Valid {
		return nil
	}

	microseconds := value.Microseconds
	return &microseconds
}

func categoryDefaultWindow(category string, prefs db.GetUserPreferencesByUserRow) (*int64, *int64) {
	switch category {
	case "deep_work":
		return timePreferencePointer(prefs.DeepWorkStartTime), timePreferencePointer(prefs.DeepWorkEndTime)
	case "workout":
		return timePreferencePointer(prefs.WorkoutStartTime), timePreferencePointer(prefs.WorkoutEndTime)
	case "reading":
		return timePreferencePointer(prefs.ReadingStartTime), timePreferencePointer(prefs.ReadingEndTime)
	case "admin":
		return timePreferencePointer(prefs.AdminStartTime), timePreferencePointer(prefs.AdminEndTime)
	case "personal":
		return timePreferencePointer(prefs.PersonalStartTime), timePreferencePointer(prefs.PersonalEndTime)
	default:
		return timePreferencePointer(prefs.GeneralStartTime), timePreferencePointer(prefs.GeneralEndTime)
	}
}
