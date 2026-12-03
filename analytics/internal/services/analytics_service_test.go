package services

import (
	"context"
	"strings"
	"testing"
)

type stubStorage struct {
	saveErr error
	getResult string
	getErr error
}

func (s *stubStorage) SaveResult(ctx context.Context, patientID, analysisID int, summary string) error {
	return s.saveErr
}
func (s *stubStorage) GetResult(ctx context.Context, patientID int) (string, error) {
	return s.getResult, s.getErr
}

type stubCache struct {
	val string
	err error
}

func (s *stubCache) Set(ctx context.Context, key, value string) error { return nil }
func (s *stubCache) Get(ctx context.Context, key string) (string, error) {
	return s.val, s.err
}

func TestProcess_Success(t *testing.T) {
	st := &stubStorage{}
	ca := &stubCache{}
	svc := NewAnalyticsService(st, ca)
	summary, err := svc.Process(context.Background(), 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(summary, "Analysis #10") {
		t.Fatalf("unexpected summary: %s", summary)
	}
}

func TestGet_FromCache(t *testing.T) {
	ca := &stubCache{val: "cached result"}
	svc := NewAnalyticsService(nil, ca)
	res, err := svc.Get(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if res != "cached result" {
		t.Fatalf("expected cached, got %s", res)
	}
}
