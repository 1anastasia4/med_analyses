package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"med_analyses/services/data-service/internal/models"
	"med_analyses/services/data-service/internal/producer"
	"med_analyses/services/data-service/internal/repository"
)

type DataServiceInterface interface {
	CreatePatient(ctx context.Context, req models.PatientCreateRequest) (*models.Patient, error)
	GetPatient(ctx context.Context, id int64) (*models.Patient, error)
	CreateAnalysis(ctx context.Context, patientID int64, req models.AnalysisCreateRequest) (*models.Analysis, error)
	GetAnalysis(ctx context.Context, id int64) (*models.Analysis, error)
	GetPatientAnalyses(ctx context.Context, patientID int64) ([]*models.Analysis, error)
	RetryPending(ctx context.Context) error
}

type DataService struct {
	patientRepo  repository.PatientRepository
	analysisRepo repository.AnalysisRepository
	producer     producer.KafkaProducer
}

func NewDataService(pr repository.PatientRepository, ar repository.AnalysisRepository, prod producer.KafkaProducer) DataServiceInterface {
	return &DataService{
		patientRepo:  pr,
		analysisRepo: ar,
		producer:     prod,
	}
}

func (s *DataService) CreatePatient(ctx context.Context, req models.PatientCreateRequest) (*models.Patient, error) {
	birthDate, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		return nil, fmt.Errorf("invalid birth_date format, use YYYY-MM-DD")
	}
	if req.Gender != "MALE" && req.Gender != "FEMALE" {
		return nil, fmt.Errorf("gender must be MALE or FEMALE")
	}

	p := &models.Patient{
		FullName:  req.FullName,
		BirthDate: birthDate,
		Gender:    req.Gender,
	}
	if err := s.patientRepo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("create patient: %w", err)
	}
	return p, nil
}

func (s *DataService) GetPatient(ctx context.Context, id int64) (*models.Patient, error) {
	return s.patientRepo.GetByID(ctx, id)
}

func (s *DataService) CreateAnalysis(ctx context.Context, patientID int64, req models.AnalysisCreateRequest) (*models.Analysis, error) {
	_, err := s.patientRepo.GetByID(ctx, patientID)
	if err != nil {
		return nil, fmt.Errorf("patient not found: %w", err)
	}

	// Validate all indicators > 0
	if req.HGB <= 0 || req.RBC <= 0 || req.HCT <= 0 || req.MCV <= 0 || req.PLT <= 0 || req.WBC <= 0 || req.NEUT <= 0 || req.LYMPH <= 0 {
		return nil, fmt.Errorf("all indicators must be positive numbers")
	}

	a := &models.Analysis{
		PatientID: patientID,
		HGB:       req.HGB,
		RBC:       req.RBC,
		HCT:       req.HCT,
		MCV:       req.MCV,
		PLT:       req.PLT,
		WBC:       req.WBC,
		NEUT:      req.NEUT,
		LYMPH:     req.LYMPH,
		Status:    "PENDING",
	}
	if err := s.analysisRepo.Create(ctx, a); err != nil {
		return nil, fmt.Errorf("create analysis: %w", err)
	}

	if err := s.producer.PublishAnalysisCreated(ctx, a.ID); err != nil {
		log.Printf("Warning: failed to publish Kafka event for analysis %d: %v (will be retried by background job)", a.ID, err)
	} else {
		log.Printf("Published analysis.created event for analysis %d", a.ID)
	}

	return a, nil
}

func (s *DataService) GetAnalysis(ctx context.Context, id int64) (*models.Analysis, error) {
	return s.analysisRepo.GetByID(ctx, id)
}

func (s *DataService) GetPatientAnalyses(ctx context.Context, patientID int64) ([]*models.Analysis, error) {
	_, err := s.patientRepo.GetByID(ctx, patientID)
	if err != nil {
		return nil, fmt.Errorf("patient not found")
	}
	return s.analysisRepo.GetByPatientID(ctx, patientID)
}

func (s *DataService) RetryPending(ctx context.Context) error {
	pending, err := s.analysisRepo.GetPending(ctx)
	if err != nil {
		return err
	}
	for _, a := range pending {
		if err := s.producer.PublishAnalysisCreated(ctx, a.ID); err != nil {
			fmt.Printf("Retry publish failed for %d: %v\n", a.ID, err)
		}
	}
	return nil
}
