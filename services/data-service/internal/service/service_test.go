package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"med_analyses/services/data-service/internal/models"
)

type mockPatientRepo struct{ mock.Mock }
type mockAnalysisRepo struct{ mock.Mock }
type mockProducer struct{ mock.Mock }

func (m *mockPatientRepo) Create(ctx context.Context, p *models.Patient) error {
	args := m.Called(ctx, p)
	p.ID = 1
	p.CreatedAt = time.Now()
	return args.Error(0)
}
func (m *mockPatientRepo) GetByID(ctx context.Context, id int64) (*models.Patient, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Patient), args.Error(1)
}

func (m *mockAnalysisRepo) Create(ctx context.Context, a *models.Analysis) error {
	args := m.Called(ctx, a)
	a.ID = 100
	a.CreatedAt = time.Now()
	return args.Error(0)
}
func (m *mockAnalysisRepo) GetByID(ctx context.Context, id int64) (*models.Analysis, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Analysis), args.Error(1)
}
func (m *mockAnalysisRepo) GetByPatientID(ctx context.Context, patientID int64) ([]*models.Analysis, error) {
	args := m.Called(ctx, patientID)
	return args.Get(0).([]*models.Analysis), args.Error(1)
}
func (m *mockAnalysisRepo) UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error {
	return nil
}
func (m *mockAnalysisRepo) GetPending(ctx context.Context) ([]*models.Analysis, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Analysis), args.Error(1)
}

func (m *mockProducer) PublishAnalysisCreated(ctx context.Context, analysisID int64) error {
	args := m.Called(ctx, analysisID)
	return args.Error(0)
}
func (m *mockProducer) Close() error { return nil }

func TestCreatePatient_Success(t *testing.T) {
	pr := new(mockPatientRepo)
	ar := new(mockAnalysisRepo)
	prod := new(mockProducer)
	svc := NewDataService(pr, ar, prod)

	pr.On("Create", mock.Anything, mock.AnythingOfType("*models.Patient")).Return(nil)

	req := models.PatientCreateRequest{FullName: "Иван", BirthDate: "1990-01-01", Gender: "MALE"}
	p, err := svc.CreatePatient(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), p.ID)
}

func TestCreatePatient_InvalidDate(t *testing.T) {
	pr := new(mockPatientRepo)
	ar := new(mockAnalysisRepo)
	prod := new(mockProducer)
	svc := NewDataService(pr, ar, prod)

	req := models.PatientCreateRequest{FullName: "Иван", BirthDate: "bad", Gender: "MALE"}
	_, err := svc.CreatePatient(context.Background(), req)
	assert.Error(t, err)
}

func TestCreateAnalysis_Valid(t *testing.T) {
	pr := new(mockPatientRepo)
	ar := new(mockAnalysisRepo)
	prod := new(mockProducer)
	svc := NewDataService(pr, ar, prod)

	pr.On("GetByID", mock.Anything, int64(1)).Return(&models.Patient{ID: 1}, nil)
	ar.On("Create", mock.Anything, mock.AnythingOfType("*models.Analysis")).Return(nil)
	prod.On("PublishAnalysisCreated", mock.Anything, int64(100)).Return(nil)

	req := models.AnalysisCreateRequest{HGB: 140, RBC: 4.5, HCT: 45, MCV: 90, PLT: 250, WBC: 6, NEUT: 60, LYMPH: 30}
	a, err := svc.CreateAnalysis(context.Background(), 1, req)
	assert.NoError(t, err)
	assert.Equal(t, int64(100), a.ID)
	assert.Equal(t, "PENDING", a.Status)
}

func TestCreateAnalysis_InvalidIndicators(t *testing.T) {
	pr := new(mockPatientRepo)
	ar := new(mockAnalysisRepo)
	prod := new(mockProducer)
	svc := NewDataService(pr, ar, prod)

	pr.On("GetByID", mock.Anything, int64(1)).Return(&models.Patient{ID: 1}, nil)
	req := models.AnalysisCreateRequest{HGB: -1}
	_, err := svc.CreateAnalysis(context.Background(), 1, req)
	assert.Error(t, err)
}

func TestGetPatient_NotFound(t *testing.T) {
	pr := new(mockPatientRepo)
	ar := new(mockAnalysisRepo)
	prod := new(mockProducer)
	svc := NewDataService(pr, ar, prod)

	pr.On("GetByID", mock.Anything, int64(99)).Return(nil, assert.AnError)
	_, err := svc.GetPatient(context.Background(), 99)
	assert.Error(t, err)
}

func TestRetryPending(t *testing.T) {
	pr := new(mockPatientRepo)
	ar := new(mockAnalysisRepo)
	prod := new(mockProducer)
	svc := NewDataService(pr, ar, prod)

	ar.On("GetPending", mock.Anything).Return([]*models.Analysis{{ID: 1}, {ID: 2}}, nil)
	prod.On("PublishAnalysisCreated", mock.Anything, mock.Anything).Return(nil)

	err := svc.RetryPending(context.Background())
	assert.NoError(t, err)
	prod.AssertNumberOfCalls(t, "PublishAnalysisCreated", 2)
}
