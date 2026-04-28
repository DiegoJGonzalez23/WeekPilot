package httpapi

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type updateBlockStatusRequest struct {
	Note *string `json:"note"`
}

func (a *API) handleCompletePlanBlock(w http.ResponseWriter, r *http.Request) {
	a.handleUpdatePlanBlockStatus(w, r, domain.PlanBlockStatusCompleted)
}

func (a *API) handleMissPlanBlock(w http.ResponseWriter, r *http.Request) {
	a.handleUpdatePlanBlockStatus(w, r, domain.PlanBlockStatusMissed)
}

func (a *API) handleUpdatePlanBlockStatus(w http.ResponseWriter, r *http.Request, targetStatus string) {
	blockID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "plan block ID must be a valid UUID")
		return
	}

	var req updateBlockStatusRequest
	if r.ContentLength > 0 {
		if err := decodeJSON(r, &req); err != nil && !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "validation_error", "invalid JSON body")
			return
		}
	}

	block, err := a.store.UpdatePlanBlockStatusWithCheckin(r.Context(), blockID, targetStatus, stringPointerOrNil(valueOrEmpty(req.Note)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "plan block not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal_error", "failed to update plan block")
		return
	}

	if uuidToString(block.UserID) != uuidToString(a.demoUserID) {
		writeError(w, http.StatusNotFound, "not_found", "plan block not found")
		return
	}

	writeJSON(w, http.StatusOK, planBlockResponse{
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

func planBlockIDFromRequest(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	blockID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "plan block ID must be a valid UUID")
		return pgtype.UUID{}, false
	}

	return blockID, true
}
