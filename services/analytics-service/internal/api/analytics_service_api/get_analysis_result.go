package analytics_service_api

import (
	"context"
	"fmt"
	"time"

	analyticsv1 "med_analyses/analytics-service/internal/pb/analytics/v1"
)

func (h *AnalyticsServiceAPI) GetAnalysisResult(ctx context.Context, req *analyticsv1.GetAnalysisResultRequest) (*analyticsv1.GetAnalysisResultResponse, error) {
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
		if !result.CreatedAt.IsZero() {
			resp.CreatedAt = result.CreatedAt.Format(time.RFC3339)
		}
	}

	return resp, nil
}

func (h *AnalyticsServiceAPI) HealthCheck(ctx context.Context, req *analyticsv1.HealthCheckRequest) (*analyticsv1.HealthCheckResponse, error) {
	return &analyticsv1.HealthCheckResponse{Status: "ok"}, nil
}
