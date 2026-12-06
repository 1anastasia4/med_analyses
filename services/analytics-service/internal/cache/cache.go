package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"med_analyses/services/analytics-service/internal/models"
)

type RedisCache interface {
	GetResult(ctx context.Context, analysisID int64) (*models.Result, error)
	SetResult(ctx context.Context, result *models.Result, ttl time.Duration) error
	Close() error
}

type redisCache struct {
	client *redis.Client
}

func NewRedisCache(addr, password string, db int) RedisCache {
	return &redisCache{
		client: redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
		}),
	}
}

func (c *redisCache) key(analysisID int64) string {
	return fmt.Sprintf("analysis_result:%d", analysisID)
}

func (c *redisCache) GetResult(ctx context.Context, analysisID int64) (*models.Result, error) {
	data, err := c.client.Get(ctx, c.key(analysisID)).Bytes()
	if err == redis.Nil {
		return nil, nil // cache miss
	}
	if err != nil {
		return nil, fmt.Errorf("redis get: %w", err)
	}

	var res models.Result
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	return &res, nil
}

func (c *redisCache) SetResult(ctx context.Context, result *models.Result, ttl time.Duration) error {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return c.client.Set(ctx, c.key(result.AnalysisID), data, ttl).Err()
}

func (c *redisCache) Close() error {
	return c.client.Close()
}
