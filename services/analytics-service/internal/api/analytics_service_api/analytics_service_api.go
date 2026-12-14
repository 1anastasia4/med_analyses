package analytics_service_api

import (
	"context"

	analyticsv1 "med_analyses/analytics-service/internal/pb/analytics/v1"
	"med_analyses/analytics-service/internal/models"
)

type analyticsService interface {
	ProcessAnalysis(ctx context.Context, analysisID int64) error
	GetResult(ctx context.Context, analysisID int64) (*models.Result, string, error)
}

type AnalyticsServiceAPI struct {
	analyticsv1.UnimplementedAnalyticsServiceServer
	svc analyticsService
}

func NewAnalyticsServiceAPI(svc analyticsService) *AnalyticsServiceAPI {
	return &AnalyticsServiceAPI{svc: svc}
}
