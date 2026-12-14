package analyticsService

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"med_analyses/analytics-service/internal/models"
	"med_analyses/analytics-service/internal/services/analyticsService/mocks"
)

type AnalyticsServiceSuite struct {
	suite.Suite
	ctx        context.Context
	resultRepo *mocks.ResultRepository
	cache      *mocks.RedisCache
	svc        AnalyticsServiceInterface
}

func (s *AnalyticsServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.resultRepo = new(mocks.ResultRepository)
	s.cache = new(mocks.RedisCache)
	s.svc = NewAnalyticsService(nil, nil, s.resultRepo, s.cache, nil)
}

func (s *AnalyticsServiceSuite) TestProcessAnalysis_AlreadyProcessed() {
	s.resultRepo.On("Exists", mock.Anything, int64(1)).Return(true, nil)

	err := s.svc.ProcessAnalysis(s.ctx, 1)
	assert.NoError(s.T(), err)
	s.resultRepo.AssertExpectations(s.T())
}

func (s *AnalyticsServiceSuite) TestGetResult_FromCache() {
	cached := &models.Result{AnalysisID: 1, OverallStatus: "NORMAL", Summary: "ok"}
	s.cache.On("GetResult", mock.Anything, int64(1)).Return(cached, nil)

	res, status, err := s.svc.GetResult(s.ctx, 1)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), "COMPLETED", status)
	assert.Equal(s.T(), "NORMAL", res.OverallStatus)
	s.cache.AssertExpectations(s.T())
}

func (s *AnalyticsServiceSuite) TestGetResult_FromDB() {
	s.cache.On("GetResult", mock.Anything, int64(2)).Return(nil, nil)
	dbResult := &models.Result{AnalysisID: 2, OverallStatus: "PATHOLOGY"}
	s.resultRepo.On("GetByAnalysisID", mock.Anything, int64(2)).Return(dbResult, nil)
	s.cache.On("SetResult", mock.Anything, dbResult, mock.Anything).Return(nil)

	res, status, err := s.svc.GetResult(s.ctx, 2)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), "COMPLETED", status)
	assert.Equal(s.T(), "PATHOLOGY", res.OverallStatus)
}

func TestAnalyticsServiceSuite(t *testing.T) {
	suite.Run(t, new(AnalyticsServiceSuite))
}
