package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"med_analyses/services/analytics-service/internal/models"
)

func TestGetResult_CacheMiss_DBHit(t *testing.T) {
	ar := new(mockAnalysisRepo)
	rr := new(mockRefRepo)
	resr := new(mockResultRepo)
	c := new(mockCache)
	svc := NewAnalyticsService(ar, rr, resr, c, nil)

	c.On("GetResult", mock.Anything, int64(1)).Return(nil, nil)
	resr.On("GetByAnalysisID", mock.Anything, int64(1)).Return(&models.Result{
		AnalysisID: 1, OverallStatus: "NORMAL", Summary: "ok",
	}, nil)
	c.On("SetResult", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	res, status, err := svc.GetResult(context.Background(), 1)
	assert.NoError(t, err)
	assert.Equal(t, "COMPLETED", status)
	assert.Equal(t, "NORMAL", res.OverallStatus)
}

func TestGetResult_NotReady(t *testing.T) {
	ar := new(mockAnalysisRepo)
	rr := new(mockRefRepo)
	resr := new(mockResultRepo)
	c := new(mockCache)
	svc := NewAnalyticsService(ar, rr, resr, c, nil)

	c.On("GetResult", mock.Anything, int64(1)).Return(nil, nil)
	resr.On("GetByAnalysisID", mock.Anything, int64(1)).Return(nil, assert.AnError)
	ar.On("GetStatus", mock.Anything, int64(1)).Return("PENDING", nil)

	res, status, err := svc.GetResult(context.Background(), 1)
	assert.NoError(t, err)
	assert.Nil(t, res)
	assert.Equal(t, "PENDING", status)
}

func TestProcessAnalysis_AlreadyExists(t *testing.T) {
	ar := new(mockAnalysisRepo)
	rr := new(mockRefRepo)
	resr := new(mockResultRepo)
	c := new(mockCache)
	svc := NewAnalyticsService(ar, rr, resr, c, nil)

	resr.On("Exists", mock.Anything, int64(1)).Return(true, nil)
	err := svc.ProcessAnalysis(context.Background(), 1)
	assert.NoError(t, err)
	ar.AssertNotCalled(t, "UpdateStatus")
}
