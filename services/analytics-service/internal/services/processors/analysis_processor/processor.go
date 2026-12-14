package analysis_processor

import (
	"context"
	"log"

	"med_analyses/analytics-service/internal/services/analyticsService"
)

type Processor struct {
	svc analyticsService.AnalyticsServiceInterface
}

func New(svc analyticsService.AnalyticsServiceInterface) *Processor {
	return &Processor{svc: svc}
}

func (p *Processor) Handle(ctx context.Context, analysisID int64) error {
	log.Printf("[processor] handling analysis_id=%d", analysisID)
	return p.svc.ProcessAnalysis(ctx, analysisID)
}
