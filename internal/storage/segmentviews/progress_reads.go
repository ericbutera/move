package segmentviews

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	segmentrow "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/ent/segmentsummary"
	"github.com/google/uuid"
)

func (repository *Repository) Progress(ctx context.Context, owner uuid.UUID, request models.SegmentProgressRequest) (models.SegmentProgressPage, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.SegmentProgressPage{}, err
	}

	result, err := (&Repository{client: tx.Client()}).progress(ctx, owner, request)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) progress(ctx context.Context, owner uuid.UUID, request models.SegmentProgressRequest) (models.SegmentProgressPage, error) {
	window := request.Window()

	result := models.SegmentProgressPage{
		Points: []models.SegmentProgressPoint{}, Range: request.Range,
		Grain: window.Grain, Date: window.Date, From: window.FromDate, Through: window.ThroughDate,
		PreviousDate: window.PreviousDate, NextDate: window.NextDate, Page: request.Page, PerPage: yearlyPageSize,
	}
	if request.Range == "all" {
		return repository.progressYears(ctx, owner, request, result)
	}

	summary, err := repository.progressSummary(ctx, owner, request.ID)
	if err != nil || summary.CalculatedAt.IsZero() {
		return result, err
	}

	result.ContextCalculatedAt = summary.ProgressContextCalculatedAt

	if window.Grain != "effort" {
		result.CalculatedAt = summary.ProgressCalculatedAt
		if result.CalculatedAt == nil {
			return result, nil
		}

		return repository.progressPeriods(ctx, owner, request, result)
	}

	result.CalculatedAt = &summary.CalculatedAt

	return repository.progressEfforts(ctx, owner, request, result)
}

func (repository *Repository) progressSummary(ctx context.Context, owner, id uuid.UUID) (ent.SegmentSummary, error) {
	found, err := repository.client.Segment.Query().Where(segmentrow.IDEQ(id), segmentrow.UserPidEQ(owner)).Exist(ctx)
	if err != nil {
		return ent.SegmentSummary{}, err
	}

	if !found {
		return ent.SegmentSummary{}, segment.ErrNotFound
	}

	value, err := repository.client.SegmentSummary.Query().Where(segmentsummary.IDEQ(id), segmentsummary.UserPidEQ(owner)).Only(ctx)
	if ent.IsNotFound(err) {
		return ent.SegmentSummary{}, nil
	}

	if err != nil {
		return ent.SegmentSummary{}, err
	}

	return *value, nil
}

func (repository *Repository) progressYears(ctx context.Context, owner uuid.UUID, request models.SegmentProgressRequest, result models.SegmentProgressPage) (models.SegmentProgressPage, error) {
	years, err := repository.yearlyBests(ctx, owner, models.SegmentYearlyRequest{ID: request.ID, Page: request.Page})
	if err != nil {
		return result, err
	}

	summary, err := repository.progressSummary(ctx, owner, request.ID)
	if err != nil {
		return result, err
	}

	result.ContextCalculatedAt = summary.ProgressContextCalculatedAt
	result.Total, result.CalculatedAt = years.Total, years.CalculatedAt

	for _, best := range years.Years {
		period := time.Date(best.Year, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
		result.Points = append(result.Points, models.SegmentProgressPoint{
			Period: period, EffortID: best.EffortID, Percentile: best.Percentile,
			ActivityID: best.ActivityID, Title: best.Title, StartedAt: best.StartedAt, DurationSeconds: best.DurationSeconds,
			ImprovementPreviousSeconds: best.ImprovementPreviousSeconds, ImprovementFirstSeconds: &best.ImprovementFirstSeconds,
		})
	}

	return result, nil
}
