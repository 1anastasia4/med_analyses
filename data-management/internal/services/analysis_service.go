package services

import (
	"context"
	"fmt"
	"time"
)

type AnalysisService struct {
	storage Storage
	publisher Publisher
	analyticsClient AnalyticsClient
}

type Storage interface {
	CreateAnalysis(ctx context.Context, patientID int, notes string) (int, error)
	GetAnalytics(ctx context.Context, patientID int) (string, error)
}

type Publisher interface {
	PublishFileUploaded(ctx context.Context, analysisID, patientID int) error
}

type AnalyticsClient interface {
	Process(ctx context.Context, analysisID, patientID int) error
}

func NewAnalysisService(s Storage, p Publisher, a AnalyticsClient) *AnalysisService {
	return &AnalysisService{storage: s, publisher: p, analyticsClient: a}
}

func (s *AnalysisService) UploadAnalysis(ctx context.Context, patientID int) (int, error) {
	if patientID <= 0 {
		return 0, fmt.Errorf("invalid patient id")
	}

	notes := fmt.Sprintf("uploaded at %s", time.Now().Format(time.RFC3339))
	analysisID, err := s.storage.CreateAnalysis(ctx, patientID, notes)
	if err != nil {
		return 0, err
	}

	// Async publish + process
	go func() {
		_ = s.publisher.PublishFileUploaded(context.Background(), analysisID, patientID)
		_ = s.analyticsClient.Process(context.Background(), analysisID, patientID)
	}()

	return analysisID, nil
}

func (s *AnalysisService) GetAnalytics(ctx context.Context, patientID int) (string, error) {
	if patientID <= 0 {
		return "", fmt.Errorf("invalid patient id")
	}
	return s.storage.GetAnalytics(ctx, patientID)
}
