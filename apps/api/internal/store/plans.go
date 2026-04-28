package store

import (
	"context"
	"time"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/domain"
	"github.com/diegogonzalez/weekpilot/apps/api/internal/planner"
	db "github.com/diegogonzalez/weekpilot/apps/api/internal/store/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type PlanBlockDraft struct {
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

type CreatePlanInput struct {
	UserID           pgtype.UUID
	WeekStartDate    time.Time
	GenerationReason string
	Blocks           []PlanBlockDraft
}

func (s *Store) CreatePlanWithBlocks(ctx context.Context, input CreatePlanInput) (db.Plan, []db.PlanBlock, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return db.Plan{}, nil, err
	}
	defer tx.Rollback(ctx)

	qtx := s.Queries.WithTx(tx)
	weekStartDate := dateToPG(input.WeekStartDate)

	version, err := qtx.GetNextPlanVersion(ctx, db.GetNextPlanVersionParams{
		UserID:        input.UserID,
		WeekStartDate: weekStartDate,
	})
	if err != nil {
		return db.Plan{}, nil, err
	}

	if err := qtx.SupersedeActivePlansForWeek(ctx, db.SupersedeActivePlansForWeekParams{
		UserID:        input.UserID,
		WeekStartDate: weekStartDate,
	}); err != nil {
		return db.Plan{}, nil, err
	}

	planID := mustPGUUID(uuid.New())
	planRecord, err := qtx.CreatePlan(ctx, db.CreatePlanParams{
		ID:               planID,
		UserID:           input.UserID,
		WeekStartDate:    weekStartDate,
		VersionNumber:    version,
		Status:           domain.PlanStatusActive,
		GenerationReason: input.GenerationReason,
	})
	if err != nil {
		return db.Plan{}, nil, err
	}

	blocks := make([]db.PlanBlock, 0, len(input.Blocks))
	scheduledTaskIDs := make(map[uuid.UUID]struct{})
	for _, block := range input.Blocks {
		var taskID pgtype.UUID
		if block.TaskID != nil {
			taskID = mustPGUUID(*block.TaskID)
			scheduledTaskIDs[*block.TaskID] = struct{}{}
		}

		createdBlock, err := qtx.CreatePlanBlock(ctx, db.CreatePlanBlockParams{
			ID:               mustPGUUID(uuid.New()),
			PlanID:           planID,
			UserID:           input.UserID,
			TaskID:           taskID,
			Title:            block.Title,
			Category:         block.Category,
			StartAt:          timestamptz(block.StartAt),
			EndAt:            timestamptz(block.EndAt),
			Source:           block.Source,
			Locked:           block.Locked,
			CompletionStatus: block.CompletionStatus,
			RationaleText:    text(block.RationaleText),
		})
		if err != nil {
			return db.Plan{}, nil, err
		}

		blocks = append(blocks, createdBlock)
	}

	for taskID := range scheduledTaskIDs {
		if err := qtx.UpdateTaskStatus(ctx, db.UpdateTaskStatusParams{
			ID:     mustPGUUID(taskID),
			Status: domain.TaskStatusScheduled,
		}); err != nil {
			return db.Plan{}, nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return db.Plan{}, nil, err
	}

	return planRecord, blocks, nil
}

func (s *Store) GetCurrentPlanWithBlocks(ctx context.Context, userID pgtype.UUID, weekStartDate time.Time) (db.Plan, []db.PlanBlock, error) {
	planRecord, err := s.Queries.GetCurrentWeekPlan(ctx, db.GetCurrentWeekPlanParams{
		UserID:        userID,
		WeekStartDate: dateToPG(weekStartDate),
	})
	if err != nil {
		return db.Plan{}, nil, err
	}

	blocks, err := s.Queries.ListPlanBlocksByPlan(ctx, planRecord.ID)
	if err != nil {
		return db.Plan{}, nil, err
	}

	return planRecord, blocks, nil
}

func (s *Store) GetPlanWithBlocks(ctx context.Context, planID pgtype.UUID) (db.Plan, []db.PlanBlock, error) {
	planRecord, err := s.Queries.GetPlan(ctx, planID)
	if err != nil {
		return db.Plan{}, nil, err
	}

	blocks, err := s.Queries.ListPlanBlocksByPlan(ctx, planID)
	if err != nil {
		return db.Plan{}, nil, err
	}

	return planRecord, blocks, nil
}

func (s *Store) UpdatePlanBlockStatusWithCheckin(ctx context.Context, blockID pgtype.UUID, status string, note *string) (db.PlanBlock, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return db.PlanBlock{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.Queries.WithTx(tx)
	block, err := qtx.GetPlanBlock(ctx, blockID)
	if err != nil {
		return db.PlanBlock{}, err
	}

	if block.CompletionStatus == status {
		if err := tx.Commit(ctx); err != nil {
			return db.PlanBlock{}, err
		}
		return block, nil
	}

	updatedBlock, err := qtx.UpdatePlanBlockStatus(ctx, db.UpdatePlanBlockStatusParams{
		ID:               blockID,
		CompletionStatus: status,
	})
	if err != nil {
		return db.PlanBlock{}, err
	}

	if _, err := qtx.CreateCheckin(ctx, db.CreateCheckinParams{
		ID:          mustPGUUID(uuid.New()),
		UserID:      updatedBlock.UserID,
		PlanBlockID: updatedBlock.ID,
		Status:      status,
		Note:        textPointer(note),
		CheckedInAt: timestamptz(time.Now().UTC()),
	}); err != nil {
		return db.PlanBlock{}, err
	}

	if updatedBlock.TaskID.Valid {
		nextTaskStatus := domain.TaskStatusOpen
		if status == domain.PlanBlockStatusCompleted {
			nextTaskStatus = domain.TaskStatusDone
		}
		if err := qtx.UpdateTaskStatus(ctx, db.UpdateTaskStatusParams{
			ID:     updatedBlock.TaskID,
			Status: nextTaskStatus,
		}); err != nil {
			return db.PlanBlock{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return db.PlanBlock{}, err
	}

	return updatedBlock, nil
}

func PlannerDraftsFromResult(result planner.Result) []PlanBlockDraft {
	blocks := make([]PlanBlockDraft, 0, len(result.Blocks))
	for _, block := range result.Blocks {
		blocks = append(blocks, PlanBlockDraft{
			TaskID:           block.TaskID,
			Title:            block.Title,
			Category:         block.Category,
			StartAt:          block.StartAt,
			EndAt:            block.EndAt,
			Source:           block.Source,
			Locked:           block.Locked,
			CompletionStatus: block.CompletionStatus,
			RationaleText:    block.RationaleText,
		})
	}

	return blocks
}

func dateToPG(value time.Time) pgtype.Date {
	year, month, day := value.Date()
	return pgtype.Date{
		Time:  time.Date(year, month, day, 0, 0, 0, 0, time.UTC),
		Valid: true,
	}
}

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{
		Time:  value.UTC(),
		Valid: true,
	}
}

func text(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}

	return pgtype.Text{
		String: value,
		Valid:  true,
	}
}

func textPointer(value *string) pgtype.Text {
	if value == nil || *value == "" {
		return pgtype.Text{}
	}

	return pgtype.Text{
		String: *value,
		Valid:  true,
	}
}

func mustPGUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: id,
		Valid: true,
	}
}
