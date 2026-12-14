package dataService

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"med_analyses/data-service/internal/models"
	"med_analyses/data-service/internal/services/dataService/mocks"
)

type DataServiceSuite struct {
	suite.Suite
	ctx          context.Context
	patientRepo  *mocks.PatientRepository
	analysisRepo *mocks.AnalysisRepository
	producer     *mocks.KafkaProducer
	svc          DataServiceInterface
}

func (s *DataServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.patientRepo = new(mocks.PatientRepository)
	s.analysisRepo = new(mocks.AnalysisRepository)
	s.producer = new(mocks.KafkaProducer)
	s.svc = NewDataService(s.patientRepo, s.analysisRepo, s.producer)
}

func (s *DataServiceSuite) TestCreatePatient_Success() {
	s.patientRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Patient")).Return(nil)

	req := models.PatientCreateRequest{
		FullName:  "Иван Иванов",
		BirthDate: "1990-01-15",
		Gender:    "MALE",
	}

	p, err := s.svc.CreatePatient(s.ctx, req)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), "Иван Иванов", p.FullName)
	s.patientRepo.AssertExpectations(s.T())
}

func (s *DataServiceSuite) TestCreatePatient_InvalidGender() {
	req := models.PatientCreateRequest{
		FullName:  "Test",
		BirthDate: "1990-01-15",
		Gender:    "UNKNOWN",
	}
	_, err := s.svc.CreatePatient(s.ctx, req)
	assert.Error(s.T(), err)
}

func (s *DataServiceSuite) TestCreateAnalysis_Success() {
	s.patientRepo.On("GetByID", mock.Anything, int64(1)).Return(&models.Patient{ID: 1}, nil)
	s.analysisRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Analysis")).Return(nil)
	s.producer.On("PublishAnalysisCreated", mock.Anything, mock.AnythingOfType("int64")).Return(nil)

	req := models.AnalysisCreateRequest{
		HGB: 140, RBC: 4.5, HCT: 42, MCV: 90,
		PLT: 250, WBC: 6.5, NEUT: 55, LYMPH: 30,
	}

	a, err := s.svc.CreateAnalysis(s.ctx, 1, req)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), "PENDING", a.Status)
	s.patientRepo.AssertExpectations(s.T())
	s.analysisRepo.AssertExpectations(s.T())
	s.producer.AssertExpectations(s.T())
}

func (s *DataServiceSuite) TestRetryPending() {
	pending := []*models.Analysis{{ID: 1}, {ID: 2}}
	s.analysisRepo.On("GetPending", mock.Anything).Return(pending, nil)
	s.producer.On("PublishAnalysisCreated", mock.Anything, int64(1)).Return(nil)
	s.producer.On("PublishAnalysisCreated", mock.Anything, int64(2)).Return(nil)

	err := s.svc.RetryPending(s.ctx)
	assert.NoError(s.T(), err)
	s.analysisRepo.AssertExpectations(s.T())
	s.producer.AssertExpectations(s.T())
}

func TestDataServiceSuite(t *testing.T) {
	suite.Run(t, new(DataServiceSuite))
}
