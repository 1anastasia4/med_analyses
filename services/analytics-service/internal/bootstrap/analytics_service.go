package bootstrap

import (
	"med_analyses/analytics-service/internal/cache"
	"med_analyses/analytics-service/internal/services/analyticsService"
	"med_analyses/analytics-service/internal/storage/analysis"
	"med_analyses/analytics-service/internal/storage/reference"
	"med_analyses/analytics-service/internal/storage/result"
)

func InitAnalyticsService(
	analysisRepo analysis.Repository,
	refRepo reference.Repository,
	resultRepo result.Repository,
	c cache.RedisCache,
) analyticsService.AnalyticsServiceInterface {
	return analyticsService.NewAnalyticsService(analysisRepo, refRepo, resultRepo, c, nil)
}
