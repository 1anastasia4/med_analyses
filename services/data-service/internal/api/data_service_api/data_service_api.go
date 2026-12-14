package data_service_api

import (
	"context"

	"med_analyses/data-service/internal/models"
)

type dataService interface {
	CreatePatient(ctx context.Context, req models.PatientCreateRequest) (*models.Patient, error)
	GetPatient(ctx context.Context, id int64) (*models.Patient, error)
	CreateAnalysis(ctx context.Context, patientID int64, req models.AnalysisCreateRequest) (*models.Analysis, error)
	GetAnalysis(ctx context.Context, id int64) (*models.Analysis, error)
	GetPatientAnalyses(ctx context.Context, patientID int64) ([]*models.Analysis, error)
	RetryPending(ctx context.Context) error
}

type DataServiceAPI struct {
	svc dataService
}

func NewDataServiceAPI(svc dataService) *DataServiceAPI {
	return &DataServiceAPI{svc: svc}
}
