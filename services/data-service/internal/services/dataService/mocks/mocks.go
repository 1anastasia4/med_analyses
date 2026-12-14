package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
	"med_analyses/data-service/internal/models"
)

type PatientRepository struct {
	mock.Mock
}

func (m *PatientRepository) Create(ctx context.Context, p *models.Patient) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *PatientRepository) GetByID(ctx context.Context, id int64) (*models.Patient, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Patient), args.Error(1)
}

type AnalysisRepository struct {
	mock.Mock
}

func (m *AnalysisRepository) Create(ctx context.Context, a *models.Analysis) error {
	args := m.Called(ctx, a)
	return args.Error(0)
}

func (m *AnalysisRepository) GetByID(ctx context.Context, id int64) (*models.Analysis, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Analysis), args.Error(1)
}

func (m *AnalysisRepository) GetByPatientID(ctx context.Context, patientID int64) ([]*models.Analysis, error) {
	args := m.Called(ctx, patientID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Analysis), args.Error(1)
}

func (m *AnalysisRepository) UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error {
	args := m.Called(ctx, id, status, processedAt)
	return args.Error(0)
}

func (m *AnalysisRepository) GetPending(ctx context.Context) ([]*models.Analysis, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Analysis), args.Error(1)
}

type KafkaProducer struct {
	mock.Mock
}

func (m *KafkaProducer) PublishAnalysisCreated(ctx context.Context, analysisID int64) error {
	args := m.Called(ctx, analysisID)
	return args.Error(0)
}

func (m *KafkaProducer) Close() error {
	return nil
}
