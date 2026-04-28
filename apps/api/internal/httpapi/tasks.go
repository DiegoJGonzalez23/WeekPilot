package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/domain"
	db "github.com/diegogonzalez/weekpilot/apps/api/internal/store/sqlc"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type createTaskRequest struct {
	Title                    string  `json:"title"`
	Description              *string `json:"description"`
	Category                 string  `json:"category"`
	DueAt                    *string `json:"due_at"`
	PreferredStartTime       *string `json:"preferred_start_time"`
	PreferredEndTime         *string `json:"preferred_end_time"`
	EstimatedDurationMinutes int32   `json:"estimated_duration_minutes"`
	Priority                 int16   `json:"priority"`
}

type patchTaskRequest struct {
	Title                    optionalString `json:"title"`
	Description              optionalString `json:"description"`
	Category                 optionalString `json:"category"`
	DueAt                    optionalTime   `json:"due_at"`
	PreferredStartTime       optionalString `json:"preferred_start_time"`
	PreferredEndTime         optionalString `json:"preferred_end_time"`
	EstimatedDurationMinutes optionalInt32  `json:"estimated_duration_minutes"`
	Priority                 optionalInt16  `json:"priority"`
	Status                   optionalString `json:"status"`
}

type taskResponse struct {
	ID                       string      `json:"id"`
	Title                    string      `json:"title"`
	Description              *string     `json:"description,omitempty"`
	Category                 string      `json:"category"`
	DueAt                    *timeString `json:"due_at,omitempty"`
	PreferredStartTime       *string     `json:"preferred_start_time,omitempty"`
	PreferredEndTime         *string     `json:"preferred_end_time,omitempty"`
	EstimatedDurationMinutes int32       `json:"estimated_duration_minutes"`
	Priority                 int16       `json:"priority"`
	Status                   string      `json:"status"`
	CreatedAt                timeString  `json:"created_at"`
	UpdatedAt                timeString  `json:"updated_at"`
}

type timeString time.Time

func (t timeString) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(t).UTC().Format(time.RFC3339) + `"`), nil
}

func (a *API) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid JSON body")
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "title is required")
		return
	}

	category := strings.TrimSpace(req.Category)
	if !domain.IsValidTaskCategory(category) {
		writeError(w, http.StatusBadRequest, "validation_error", "category is invalid")
		return
	}

	if req.EstimatedDurationMinutes <= 0 {
		writeError(w, http.StatusBadRequest, "validation_error", "estimated_duration_minutes must be greater than 0")
		return
	}

	if req.Priority < 1 || req.Priority > 3 {
		writeError(w, http.StatusBadRequest, "validation_error", "priority must be between 1 and 3")
		return
	}

	var dueAt *time.Time
	if req.DueAt != nil && strings.TrimSpace(*req.DueAt) != "" {
		parsed, err := time.Parse(time.RFC3339, *req.DueAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "due_at must be a valid RFC3339 timestamp")
			return
		}
		dueAt = &parsed
	}

	preferredStartTime, err := parseClockTime(valueOrEmpty(req.PreferredStartTime))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "preferred_start_time must use HH:MM format")
		return
	}

	preferredEndTime, err := parseClockTime(valueOrEmpty(req.PreferredEndTime))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "preferred_end_time must use HH:MM format")
		return
	}

	taskID, err := parseUUID(uuid.NewString())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to generate task ID")
		return
	}

	task, err := a.store.Queries.CreateTask(r.Context(), db.CreateTaskParams{
		ID:                       taskID,
		UserID:                   a.demoUserID,
		Title:                    strings.TrimSpace(req.Title),
		Description:              textFromPointer(stringPointerOrNil(valueOrEmpty(req.Description))),
		Category:                 category,
		DueAt:                    timeFromPointer(dueAt),
		PreferredStartTime:       preferredStartTime,
		PreferredEndTime:         preferredEndTime,
		EstimatedDurationMinutes: req.EstimatedDurationMinutes,
		Priority:                 req.Priority,
		Status:                   domain.TaskStatusOpen,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to create task")
		return
	}

	writeJSON(w, http.StatusCreated, toTaskResponse(task))
}

func (a *API) handleListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := a.store.Queries.ListTasksByUser(r.Context(), a.demoUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to list tasks")
		return
	}

	response := make([]taskResponse, 0, len(tasks))
	for _, task := range tasks {
		response = append(response, toTaskResponse(task))
	}

	writeJSON(w, http.StatusOK, response)
}

func (a *API) handleGetTask(w http.ResponseWriter, r *http.Request) {
	taskID, ok := a.taskIDFromRequest(w, r)
	if !ok {
		return
	}

	task, err := a.store.Queries.GetTask(r.Context(), taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "task not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load task")
		return
	}

	if uuidToString(task.UserID) != uuidToString(a.demoUserID) {
		writeError(w, http.StatusNotFound, "not_found", "task not found")
		return
	}

	writeJSON(w, http.StatusOK, toTaskResponse(task))
}

func (a *API) handlePatchTask(w http.ResponseWriter, r *http.Request) {
	taskID, ok := a.taskIDFromRequest(w, r)
	if !ok {
		return
	}

	existing, err := a.store.Queries.GetTask(r.Context(), taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "task not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load task")
		return
	}

	if uuidToString(existing.UserID) != uuidToString(a.demoUserID) {
		writeError(w, http.StatusNotFound, "not_found", "task not found")
		return
	}

	var req patchTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid JSON body")
		return
	}

	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			writeError(w, http.StatusBadRequest, "validation_error", "title cannot be empty")
			return
		}
		title = strings.TrimSpace(*req.Title.Value)
	}

	description := textToPointer(existing.Description)
	if req.Description.Set {
		description = stringPointerOrNil(valueOrEmpty(req.Description.Value))
	}

	category := existing.Category
	if req.Category.Set {
		if req.Category.Value == nil || !domain.IsValidTaskCategory(strings.TrimSpace(*req.Category.Value)) {
			writeError(w, http.StatusBadRequest, "validation_error", "category is invalid")
			return
		}
		category = strings.TrimSpace(*req.Category.Value)
	}

	dueAt := timeToPointer(existing.DueAt)
	if req.DueAt.Set {
		dueAt = req.DueAt.Value
	}

	preferredStartTime := existing.PreferredStartTime
	if req.PreferredStartTime.Set {
		parsed, err := parseClockTime(valueOrEmpty(req.PreferredStartTime.Value))
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "preferred_start_time must use HH:MM format")
			return
		}
		preferredStartTime = parsed
	}

	preferredEndTime := existing.PreferredEndTime
	if req.PreferredEndTime.Set {
		parsed, err := parseClockTime(valueOrEmpty(req.PreferredEndTime.Value))
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "preferred_end_time must use HH:MM format")
			return
		}
		preferredEndTime = parsed
	}

	duration := existing.EstimatedDurationMinutes
	if req.EstimatedDurationMinutes.Set {
		if req.EstimatedDurationMinutes.Value <= 0 {
			writeError(w, http.StatusBadRequest, "validation_error", "estimated_duration_minutes must be greater than 0")
			return
		}
		duration = req.EstimatedDurationMinutes.Value
	}

	priority := existing.Priority
	if req.Priority.Set {
		if req.Priority.Value < 1 || req.Priority.Value > 3 {
			writeError(w, http.StatusBadRequest, "validation_error", "priority must be between 1 and 3")
			return
		}
		priority = req.Priority.Value
	}

	status := existing.Status
	if req.Status.Set {
		if req.Status.Value == nil || !domain.IsValidTaskStatus(strings.TrimSpace(*req.Status.Value)) {
			writeError(w, http.StatusBadRequest, "validation_error", "status is invalid")
			return
		}
		status = strings.TrimSpace(*req.Status.Value)
	}

	updated, err := a.store.Queries.UpdateTask(r.Context(), db.UpdateTaskParams{
		ID:                       taskID,
		Title:                    title,
		Description:              textFromPointer(description),
		Category:                 category,
		DueAt:                    timeFromPointer(dueAt),
		PreferredStartTime:       preferredStartTime,
		PreferredEndTime:         preferredEndTime,
		EstimatedDurationMinutes: duration,
		Priority:                 priority,
		Status:                   status,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to update task")
		return
	}

	writeJSON(w, http.StatusOK, toTaskResponse(updated))
}

func (a *API) taskIDFromRequest(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	taskID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "task ID must be a valid UUID")
		return pgtype.UUID{}, false
	}

	return taskID, true
}

func toTaskResponse(task any) taskResponse {
	switch value := task.(type) {
	case db.CreateTaskRow:
		return taskResponseFromFields(
			value.ID, value.Title, value.Description, value.Category, value.DueAt,
			value.PreferredStartTime, value.PreferredEndTime, value.EstimatedDurationMinutes,
			value.Priority, value.Status, value.CreatedAt, value.UpdatedAt,
		)
	case db.ListTasksByUserRow:
		return taskResponseFromFields(
			value.ID, value.Title, value.Description, value.Category, value.DueAt,
			value.PreferredStartTime, value.PreferredEndTime, value.EstimatedDurationMinutes,
			value.Priority, value.Status, value.CreatedAt, value.UpdatedAt,
		)
	case db.ListOpenTasksForWeekRow:
		return taskResponseFromFields(
			value.ID, value.Title, value.Description, value.Category, value.DueAt,
			value.PreferredStartTime, value.PreferredEndTime, value.EstimatedDurationMinutes,
			value.Priority, value.Status, value.CreatedAt, value.UpdatedAt,
		)
	case db.GetTaskRow:
		return taskResponseFromFields(
			value.ID, value.Title, value.Description, value.Category, value.DueAt,
			value.PreferredStartTime, value.PreferredEndTime, value.EstimatedDurationMinutes,
			value.Priority, value.Status, value.CreatedAt, value.UpdatedAt,
		)
	case db.UpdateTaskRow:
		return taskResponseFromFields(
			value.ID, value.Title, value.Description, value.Category, value.DueAt,
			value.PreferredStartTime, value.PreferredEndTime, value.EstimatedDurationMinutes,
			value.Priority, value.Status, value.CreatedAt, value.UpdatedAt,
		)
	default:
		return taskResponse{}
	}
}

func taskResponseFromFields(
	id pgtype.UUID,
	title string,
	description pgtype.Text,
	category string,
	dueAt pgtype.Timestamptz,
	preferredStartTime pgtype.Time,
	preferredEndTime pgtype.Time,
	estimatedDurationMinutes int32,
	priority int16,
	status string,
	createdAt pgtype.Timestamptz,
	updatedAt pgtype.Timestamptz,
) taskResponse {
	response := taskResponse{
		ID:                       uuidToString(id),
		Title:                    title,
		Description:              textToPointer(description),
		Category:                 category,
		PreferredStartTime:       timeOfDayToPointer(preferredStartTime),
		PreferredEndTime:         timeOfDayToPointer(preferredEndTime),
		EstimatedDurationMinutes: estimatedDurationMinutes,
		Priority:                 priority,
		Status:                   status,
		CreatedAt:                timeString(createdAt.Time),
		UpdatedAt:                timeString(updatedAt.Time),
	}

	if parsedDueAt := timeToPointer(dueAt); parsedDueAt != nil {
		value := timeString(*parsedDueAt)
		response.DueAt = &value
	}

	return response
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
