package bootstrap

import (
	"database/sql"

	"med_analyses/analytics-service/internal/cache"
	"med_analyses/analytics-service/internal/storage/analysis"
	"med_analyses/analytics-service/internal/storage/reference"
	"med_analyses/analytics-service/internal/storage/result"
)

func InitAnalysisRepository(db *sql.DB) analysis.Repository {
	return analysis.New(db)
}

func InitReferenceRepository(db *sql.DB) reference.Repository {
	return reference.New(db)
}

func InitResultRepository(db *sql.DB) result.Repository {
	return result.New(db)
}

func InitRedisCache(addr, password string) cache.RedisCache {
	return cache.NewRedisCache(addr, password, 0)
}
