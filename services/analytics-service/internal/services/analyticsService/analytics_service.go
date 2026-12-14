package analyticsService

import (
	"context"
	"fmt"
	"log"
	"time"

	"med_analyses/analytics-service/internal/cache"
	"med_analyses/analytics-service/internal/models"
	"med_analyses/analytics-service/internal/storage/analysis"
	"med_analyses/analytics-service/internal/storage/reference"
	"med_analyses/analytics-service/internal/storage/result"
)

type AnalyticsServiceInterface interface {
	ProcessAnalysis(ctx context.Context, analysisID int64) error
	GetResult(ctx context.Context, analysisID int64) (*models.Result, string, error)
}

type MLAnalyzer interface {
	Analyze(gender string, indicators map[string]float64, references map[string]*models.ReferenceValue) (string, string)
}

type AnalyticsService struct {
	analysisRepo analysis.Repository
	refRepo      reference.Repository
	resultRepo   result.Repository
	cache        cache.RedisCache
	ml           MLAnalyzer
	cacheTTL     time.Duration
}

func NewAnalyticsService(
	ar analysis.Repository,
	rr reference.Repository,
	resRepo result.Repository,
	c cache.RedisCache,
	ml MLAnalyzer,
) AnalyticsServiceInterface {
	if ml == nil {
		ml = NewMLSimulator()
	}
	return &AnalyticsService{
		analysisRepo: ar,
		refRepo:      rr,
		resultRepo:   resRepo,
		cache:        c,
		ml:           ml,
		cacheTTL:     24 * time.Hour,
	}
}

func (s *AnalyticsService) ProcessAnalysis(ctx context.Context, analysisID int64) error {
	exists, err := s.resultRepo.Exists(ctx, analysisID)
	if err != nil {
		return fmt.Errorf("check exists: %w", err)
	}
	if exists {
		log.Printf("Analysis %d already processed, skipping", analysisID)
		return nil
	}

	if err := s.analysisRepo.UpdateStatus(ctx, analysisID, "PROCESSING", nil); err != nil {
		return fmt.Errorf("set processing: %w", err)
	}

	data, err := s.analysisRepo.GetAnalysisWithPatient(ctx, analysisID)
	if err != nil {
		s.analysisRepo.UpdateStatus(ctx, analysisID, "FAILED", nil)
		return fmt.Errorf("load analysis: %w", err)
	}

	refs, err := s.refRepo.GetAllByGender(ctx, data.Gender)
	if err != nil {
		s.analysisRepo.UpdateStatus(ctx, analysisID, "FAILED", nil)
		return fmt.Errorf("load refs: %w", err)
	}
	refMap := make(map[string]*models.ReferenceValue)
	for _, r := range refs {
		refMap[r.Code] = r
	}

	indicators := map[string]float64{
		"HGB":   data.HGB,
		"RBC":   data.RBC,
		"HCT":   data.HCT,
		"MCV":   data.MCV,
		"PLT":   data.PLT,
		"WBC":   data.WBC,
		"NEUT":  data.NEUT,
		"LYMPH": data.LYMPH,
	}

	overall, summary := s.ml.Analyze(data.Gender, indicators, refMap)

	result := &models.Result{
		AnalysisID:    analysisID,
		OverallStatus: overall,
		Summary:       summary,
	}
	if err := s.resultRepo.Create(ctx, result); err != nil {
		s.analysisRepo.UpdateStatus(ctx, analysisID, "FAILED", nil)
		return fmt.Errorf("save result: %w", err)
	}

	now := time.Now()
	if err := s.analysisRepo.UpdateStatus(ctx, analysisID, "COMPLETED", &now); err != nil {
		return fmt.Errorf("update status: %w", err)
	}

	if err := s.cache.SetResult(ctx, result, s.cacheTTL); err != nil {
		log.Printf("cache set failed (non-critical): %v", err)
	}

	log.Printf("Analysis %d processed: %s", analysisID, overall)
	return nil
}

func (s *AnalyticsService) GetResult(ctx context.Context, analysisID int64) (*models.Result, string, error) {
	cached, err := s.cache.GetResult(ctx, analysisID)
	if err != nil {
		log.Printf("cache get error (fallback): %v", err)
	}
	if cached != nil {
		return cached, "COMPLETED", nil
	}

	result, err := s.resultRepo.GetByAnalysisID(ctx, analysisID)
	if err == nil {
		_ = s.cache.SetResult(ctx, result, s.cacheTTL)
		return result, "COMPLETED", nil
	}

	status, err := s.analysisRepo.GetStatus(ctx, analysisID)
	if err != nil {
		return nil, "", err
	}
	return nil, status, nil
}
