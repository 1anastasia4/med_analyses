package services

import (
	"context"
	"fmt"
	"time"
)

type AnalyticsService struct {
	storage Storage
	cache   Cache
}

type Storage interface {
	SaveResult(ctx context.Context, patientID, analysisID int, summary string) error
	GetResult(ctx context.Context, patientID int) (string, error)
}

type Cache interface {
	Set(ctx context.Context, key, value string) error
	Get(ctx context.Context, key string) (string, error)
}

func NewAnalyticsService(s Storage, c Cache) *AnalyticsService {
	return &AnalyticsService{storage: s, cache: c}
}

func (s *AnalyticsService) Process(ctx context.Context, analysisID, patientID int) (string, error) {
	if patientID <= 0 || analysisID <= 0 {
		return "", fmt.Errorf("invalid ids")
	}

	summary := fmt.Sprintf("Analysis #%d for patient #%d processed at %s. Indicators OK (demo).",
		analysisID, patientID, time.Now().Format("2006-01-02 15:04:05"))

	if err := s.storage.SaveResult(ctx, patientID, analysisID, summary); err != nil {
		return "", err
	}

	key := fmt.Sprintf("analytics:patient:%d", patientID)
	_ = s.cache.Set(ctx, key, summary)

	return summary, nil
}

func (s *AnalyticsService) Get(ctx context.Context, patientID int) (string, error) {
	if patientID <= 0 {
		return "", fmt.Errorf("invalid patient id")
	}

	key := fmt.Sprintf("analytics:patient:%d", patientID)
	if val, err := s.cache.Get(ctx, key); err == nil && val != "" {
		return val, nil
	}

	return s.storage.GetResult(ctx, patientID)
}
