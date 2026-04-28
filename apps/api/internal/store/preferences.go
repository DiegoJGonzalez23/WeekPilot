package store

import (
	"context"

	db "github.com/diegogonzalez/weekpilot/apps/api/internal/store/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type AvailabilityWindowInput struct {
	Weekday   int16
	StartTime pgtype.Time
	EndTime   pgtype.Time
}

type WeeklyTargetInput struct {
	Category           string
	SessionsPerWeek    int32
	DurationMinutes    int32
	PreferredStartTime pgtype.Time
	PreferredEndTime   pgtype.Time
}

type UpdatePreferencesBundleInput struct {
	UserPreferences db.UpdateUserPreferencesParams
	Availability    []AvailabilityWindowInput
	WeeklyTargets   []WeeklyTargetInput
}

type PreferencesBundle struct {
	Preferences   db.GetUserPreferencesByUserRow
	Availability  []db.WeeklyAvailability
	WeeklyTargets []db.WeeklyTarget
}

func (s *Store) GetPreferencesBundle(ctx context.Context, userID pgtype.UUID) (PreferencesBundle, error) {
	prefs, err := s.Queries.GetUserPreferencesByUser(ctx, userID)
	if err != nil {
		return PreferencesBundle{}, err
	}

	availability, err := s.Queries.ListWeeklyAvailabilityByUser(ctx, userID)
	if err != nil {
		return PreferencesBundle{}, err
	}

	targets, err := s.Queries.ListWeeklyTargetsByUser(ctx, userID)
	if err != nil {
		return PreferencesBundle{}, err
	}

	return PreferencesBundle{
		Preferences:   prefs,
		Availability:  availability,
		WeeklyTargets: targets,
	}, nil
}

func (s *Store) UpdatePreferencesBundle(ctx context.Context, input UpdatePreferencesBundleInput) (PreferencesBundle, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return PreferencesBundle{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.Queries.WithTx(tx)
	updatedPrefs, err := qtx.UpdateUserPreferences(ctx, input.UserPreferences)
	if err != nil {
		return PreferencesBundle{}, err
	}

	if err := qtx.DeleteWeeklyAvailabilityByUser(ctx, input.UserPreferences.UserID); err != nil {
		return PreferencesBundle{}, err
	}
	availability := make([]db.WeeklyAvailability, 0, len(input.Availability))
	for _, window := range input.Availability {
		created, err := qtx.CreateWeeklyAvailability(ctx, db.CreateWeeklyAvailabilityParams{
			ID:        mustPGUUID(uuid.New()),
			UserID:    input.UserPreferences.UserID,
			Weekday:   window.Weekday,
			StartTime: window.StartTime,
			EndTime:   window.EndTime,
		})
		if err != nil {
			return PreferencesBundle{}, err
		}
		availability = append(availability, created)
	}

	if err := qtx.DeleteWeeklyTargetsByUser(ctx, input.UserPreferences.UserID); err != nil {
		return PreferencesBundle{}, err
	}
	targets := make([]db.WeeklyTarget, 0, len(input.WeeklyTargets))
	for _, target := range input.WeeklyTargets {
		created, err := qtx.CreateWeeklyTarget(ctx, db.CreateWeeklyTargetParams{
			ID:                 mustPGUUID(uuid.New()),
			UserID:             input.UserPreferences.UserID,
			Category:           target.Category,
			SessionsPerWeek:    target.SessionsPerWeek,
			DurationMinutes:    target.DurationMinutes,
			PreferredStartTime: target.PreferredStartTime,
			PreferredEndTime:   target.PreferredEndTime,
		})
		if err != nil {
			return PreferencesBundle{}, err
		}
		targets = append(targets, created)
	}

	if err := tx.Commit(ctx); err != nil {
		return PreferencesBundle{}, err
	}

	return PreferencesBundle{
		Preferences: db.GetUserPreferencesByUserRow{
			ID:                         updatedPrefs.ID,
			UserID:                     updatedPrefs.UserID,
			WakeTime:                   updatedPrefs.WakeTime,
			SleepTime:                  updatedPrefs.SleepTime,
			DeepWorkStartTime:          updatedPrefs.DeepWorkStartTime,
			DeepWorkEndTime:            updatedPrefs.DeepWorkEndTime,
			GeneralStartTime:           updatedPrefs.GeneralStartTime,
			GeneralEndTime:             updatedPrefs.GeneralEndTime,
			WorkoutStartTime:           updatedPrefs.WorkoutStartTime,
			WorkoutEndTime:             updatedPrefs.WorkoutEndTime,
			ReadingStartTime:           updatedPrefs.ReadingStartTime,
			ReadingEndTime:             updatedPrefs.ReadingEndTime,
			AdminStartTime:             updatedPrefs.AdminStartTime,
			AdminEndTime:               updatedPrefs.AdminEndTime,
			PersonalStartTime:          updatedPrefs.PersonalStartTime,
			PersonalEndTime:            updatedPrefs.PersonalEndTime,
			BufferMinutes:              updatedPrefs.BufferMinutes,
			DefaultTaskDurationMinutes: updatedPrefs.DefaultTaskDurationMinutes,
			CreatedAt:                  updatedPrefs.CreatedAt,
			UpdatedAt:                  updatedPrefs.UpdatedAt,
		},
		Availability:  availability,
		WeeklyTargets: targets,
	}, nil
}
