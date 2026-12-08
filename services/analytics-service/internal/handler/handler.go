package handler

import (
	"context"
	"fmt"
	"time"

	analyticsv1 "med_analyses/api/proto/analytics/v1"
	"med_analyses/services/analytics-service/internal/service"
)

type AnalyticsHandler struct {
	analyticsv1.UnimplementedAnalyticsServiceServer
	svc service.AnalyticsServiceInterface
}

func NewAnalyticsHandler(svc service.AnalyticsServiceInterface) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

func (h *AnalyticsHandler) GetAnalysisResult(ctx context.Context, req *analyticsv1.GetAnalysisResultRequest) (*analyticsv1.GetAnalysisResultResponse, error) {
	result, status, err := h.svc.GetResult(ctx, req.AnalysisId)
	if err != nil {
		return nil, fmt.Errorf("get result: %w", err)
	}

	resp := &analyticsv1.GetAnalysisResultResponse{
		AnalysisId:       req.AnalysisId,
		ProcessingStatus: status,
	}

	if result != nil {
		resp.OverallStatus = result.OverallStatus
		resp.Summary = result.Summary
		resp.CreatedAt = result.CreatedAt.Format(time.RFC3339)
	}

	return resp, nil
}

func (h *AnalyticsHandler) HealthCheck(ctx context.Context, req *analyticsv1.HealthCheckRequest) (*analyticsv1.HealthCheckResponse, error) {
	return &analyticsv1.HealthCheckResponse{Status: "ok"}, nil
}
