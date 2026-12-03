package services

import (
	"context"
	"testing"
)

type stubStorage struct {
	createID int
	createErr error
	getResult string
	getErr error
}

func (s *stubStorage) CreateAnalysis(ctx context.Context, patientID int, notes string) (int, error) {
	return s.createID, s.createErr
}
func (s *stubStorage) GetAnalytics(ctx context.Context, patientID int) (string, error) {
	return s.getResult, s.getErr
}

type stubPublisher struct{ err error }
func (s *stubPublisher) PublishFileUploaded(ctx context.Context, analysisID, patientID int) error { return s.err }

type stubAnalytics struct{ err error }
func (s *stubAnalytics) Process(ctx context.Context, analysisID, patientID int) error { return s.err }

func TestUploadAnalysis_Success(t *testing.T) {
	st := &stubStorage{createID: 42}
	svc := NewAnalysisService(st, &stubPublisher{}, &stubAnalytics{})
	id, err := svc.UploadAnalysis(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if id != 42 {
		t.Fatalf("expected 42, got %d", id)
	}
}

func TestUploadAnalysis_InvalidPatient(t *testing.T) {
	svc := NewAnalysisService(nil, nil, nil)
	_, err := svc.UploadAnalysis(context.Background(), 0)
	if err == nil {
		t.Fatal("expected error")
	}
}
