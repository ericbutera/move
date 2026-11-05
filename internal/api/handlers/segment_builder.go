package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Segments) Builder(ctx context.Context, user identity.Principal, request *models.SegmentBuilderRequest) (*models.SegmentBuilderResponse, error) {
	result, err := handler.service.Builder(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentBuilderResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Segments) CreateFromActivity(ctx context.Context, user identity.Principal, request *models.CreateSegmentFromActivityRequest) (*models.SegmentResponse, error) {
	result, err := handler.service.CreateFromActivity(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Segments) EditBuilder(ctx context.Context, user identity.Principal, request *models.SegmentRequest) (*models.SegmentBuilderResponse, error) {
	result, err := handler.service.EditBuilder(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentBuilderResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Segments) ReplaceRoute(ctx context.Context, user identity.Principal, request *models.ReplaceSegmentRouteRequest) (*models.SegmentResponse, error) {
	result, err := handler.service.ReplaceRoute(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentResponse{CacheControl: "no-store", Body: result}, nil
}
