package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"med_analyses/services/analytics-service/internal/models"
)

type mockAnalysisRepo struct{ mock.Mock }
type mockRefRepo struct{ mock.Mock }
type mockResultRepo struct{ mock.Mock }
type mockCache struct{ mock.Mock }

func (m *mockAnalysisRepo) GetAnalysisWithPatient(ctx context.Context, id int64) (*models.AnalysisData, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.AnalysisData), args.Error(1)
}
func (m *mockAnalysisRepo) UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error {
	args := m.Called(ctx, id, status, processedAt)
	return args.Error(0)
}
func (m *mockAnalysisRepo) GetStatus(ctx context.Context, id int64) (string, error) {
	args := m.Called(ctx, id)
	return args.String(0), args.Error(1)
}

func (m *mockRefRepo) GetByCodeAndGender(ctx context.Context, code, gender string) (*models.ReferenceValue, error) {
	args := m.Called(ctx, code, gender)
	return args.Get(0).(*models.ReferenceValue), args.Error(1)
}
func (m *mockRefRepo) GetAllByGender(ctx context.Context, gender string) ([]*models.ReferenceValue, error) {
	args := m.Called(ctx, gender)
	return args.Get(0).([]*models.ReferenceValue), args.Error(1)
}

func (m *mockResultRepo) Create(ctx context.Context, r *models.Result) error {
	args := m.Called(ctx, r)
	r.ID = 1
	r.CreatedAt = time.Now()
	return args.Error(0)
}
func (m *mockResultRepo) GetByAnalysisID(ctx context.Context, analysisID int64) (*models.Result, error) {
	args := m.Called(ctx, analysisID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Result), args.Error(1)
}
func (m *mockResultRepo) Exists(ctx context.Context, analysisID int64) (bool, error) {
	args := m.Called(ctx, analysisID)
	return args.Bool(0), args.Error(1)
}

func (m *mockCache) GetResult(ctx context.Context, analysisID int64) (*models.Result, error) {
	args := m.Called(ctx, analysisID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Result), args.Error(1)
}
func (m *mockCache) SetResult(ctx context.Context, result *models.Result, ttl time.Duration) error {
	args := m.Called(ctx, result, ttl)
	return args.Error(0)
}
func (m *mockCache) Close() error { return nil }

func TestProcessAnalysis_Normal(t *testing.T) {
	ar := new(mockAnalysisRepo)
	rr := new(mockRefRepo)
	resr := new(mockResultRepo)
	c := new(mockCache)
	svc := NewAnalyticsService(ar, rr, resr, c, nil)

	resr.On("Exists", mock.Anything, int64(1)).Return(false, nil)
	ar.On("UpdateStatus", mock.Anything, int64(1), "PROCESSING", (*time.Time)(nil)).Return(nil)
	ar.On("GetAnalysisWithPatient", mock.Anything, int64(1)).Return(&models.AnalysisData{
		ID: 1, Gender: "MALE", HGB: 140, RBC: 4.5, HCT: 45, MCV: 90, PLT: 250, WBC: 6, NEUT: 60, LYMPH: 30,
	}, nil)
	rr.On("GetAllByGender", mock.Anything, "MALE").Return([]*models.ReferenceValue{
		{Code: "HGB", MinValue: 130, MaxValue: 170, Unit: "г/л"},
		{Code: "RBC", MinValue: 4, MaxValue: 5.5, Unit: "10¹²/л"},
		{Code: "HCT", MinValue: 40, MaxValue: 50, Unit: "%"},
		{Code: "MCV", MinValue: 80, MaxValue: 100, Unit: "фл"},
		{Code: "PLT", MinValue: 150, MaxValue: 400, Unit: "10⁹/л"},
		{Code: "WBC", MinValue: 4, MaxValue: 9, Unit: "10⁹/л"},
		{Code: "NEUT", MinValue: 45, MaxValue: 75, Unit: "%"},
		{Code: "LYMPH", MinValue: 20, MaxValue: 45, Unit: "%"},
	}, nil)
	resr.On("Create", mock.Anything, mock.AnythingOfType("*models.Result")).Return(nil)
	ar.On("UpdateStatus", mock.Anything, int64(1), "COMPLETED", mock.AnythingOfType("*time.Time")).Return(nil)
	c.On("SetResult", mock.Anything, mock.AnythingOfType("*models.Result"), mock.Anything).Return(nil)

	err := svc.ProcessAnalysis(context.Background(), 1)
	assert.NoError(t, err)
	resr.AssertCalled(t, "Create", mock.Anything, mock.AnythingOfType("*models.Result"))
}

func TestGetResult_CacheHit(t *testing.T) {
	ar := new(mockAnalysisRepo)
	rr := new(mockRefRepo)
	resr := new(mockResultRepo)
	c := new(mockCache)
	svc := NewAnalyticsService(ar, rr, resr, c, nil)

	cached := &models.Result{AnalysisID: 1, OverallStatus: "NORMAL", Summary: "ok"}
	c.On("GetResult", mock.Anything, int64(1)).Return(cached, nil)

	res, status, err := svc.GetResult(context.Background(), 1)
	assert.NoError(t, err)
	assert.Equal(t, "COMPLETED", status)
	assert.Equal(t, "NORMAL", res.OverallStatus)
}
