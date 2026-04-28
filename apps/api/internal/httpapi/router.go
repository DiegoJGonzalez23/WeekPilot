package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgtype"
)

const demoUserID = "00000000-0000-0000-0000-000000000001"

type API struct {
	store      *store.Store
	demoUserID pgtype.UUID
}

func NewRouter(store *store.Store) (http.Handler, error) {
	demoID, err := parseUUID(demoUserID)
	if err != nil {
		return nil, err
	}

	api := &API{
		store:      store,
		demoUserID: demoID,
	}

	r := chi.NewRouter()
	r.Use(corsMiddleware)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", api.handleHealth)
		r.Post("/tasks", api.handleCreateTask)
		r.Get("/tasks", api.handleListTasks)
		r.Get("/tasks/{id}", api.handleGetTask)
		r.Patch("/tasks/{id}", api.handlePatchTask)
		r.Get("/preferences", api.handleGetPreferences)
		r.Patch("/preferences", api.handleUpdatePreferences)
		r.Post("/preferences/parse-quick-input", api.handleParseQuickPreferencesInput)
		r.Post("/plans/generate-week", api.handleGenerateWeekPlan)
		r.Get("/plans/current", api.handleGetCurrentPlan)
		r.Get("/plans/{id}", api.handleGetPlan)
		r.Post("/plan-blocks/{id}/complete", api.handleCompletePlanBlock)
		r.Post("/plan-blocks/{id}/miss", api.handleMissPlanBlock)
	})

	return r, nil
}

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := a.store.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "dependency_unavailable", "database is unavailable")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "http://localhost:3000" || origin == "http://127.0.0.1:3000" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Vary", "Origin")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
