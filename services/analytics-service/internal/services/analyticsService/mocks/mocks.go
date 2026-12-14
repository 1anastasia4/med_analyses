package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
	"med_analyses/analytics-service/internal/models"
)

type AnalysisRepository struct {
	mock.Mock
}

func (m *AnalysisRepository) GetAnalysisWithPatient(ctx context.Context, id int64) (*models.AnalysisData, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.AnalysisData), args.Error(1)
}

func (m *AnalysisRepository) UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error {
	args := m.Called(ctx, id, status, processedAt)
	return args.Error(0)
}

func (m *AnalysisRepository) GetStatus(ctx context.Context, id int64) (string, error) {
	args := m.Called(ctx, id)
	return args.String(0), args.Error(1)
}

type ReferenceRepository struct {
	mock.Mock
}

func (m *ReferenceRepository) GetByCodeAndGender(ctx context.Context, code, gender string) (*models.ReferenceValue, error) {
	args := m.Called(ctx, code, gender)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ReferenceValue), args.Error(1)
}

func (m *ReferenceRepository) GetAllByGender(ctx context.Context, gender string) ([]*models.ReferenceValue, error) {
	args := m.Called(ctx, gender)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.ReferenceValue), args.Error(1)
}

type ResultRepository struct {
	mock.Mock
}

func (m *ResultRepository) Create(ctx context.Context, r *models.Result) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *ResultRepository) GetByAnalysisID(ctx context.Context, analysisID int64) (*models.Result, error) {
	args := m.Called(ctx, analysisID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Result), args.Error(1)
}

func (m *ResultRepository) Exists(ctx context.Context, analysisID int64) (bool, error) {
	args := m.Called(ctx, analysisID)
	return args.Bool(0), args.Error(1)
}

type RedisCache struct {
	mock.Mock
}

func (m *RedisCache) GetResult(ctx context.Context, analysisID int64) (*models.Result, error) {
	args := m.Called(ctx, analysisID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Result), args.Error(1)
}

func (m *RedisCache) SetResult(ctx context.Context, result *models.Result, ttl time.Duration) error {
	args := m.Called(ctx, result, ttl)
	return args.Error(0)
}

func (m *RedisCache) Close() error {
	return nil
}
