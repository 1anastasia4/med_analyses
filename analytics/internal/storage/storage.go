package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func NewPG(db *pgxpool.Pool) *PGStorage {
	return &PGStorage{db: db}
}

func (s *PGStorage) SaveResult(ctx context.Context, patientID, analysisID int, summary string) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO analytics_results (patient_id, analysis_id, result_summary) VALUES ($1,$2,$3)
		 ON CONFLICT (patient_id, analysis_id) DO UPDATE SET result_summary=EXCLUDED.result_summary`,
		patientID, analysisID, summary)
	return err
}

func (s *PGStorage) GetResult(ctx context.Context, patientID int) (string, error) {
	var summary string
	err := s.db.QueryRow(ctx,
		`SELECT result_summary FROM analytics_results WHERE patient_id=$1 ORDER BY created_at DESC LIMIT 1`,
		patientID).Scan(&summary)
	return summary, err
}

type RedisCache struct {
	client *redis.Client
}

func NewRedis(addr string) *RedisCache {
	return &RedisCache{client: redis.NewClient(&redis.Options{Addr: addr})}
}

func (c *RedisCache) Set(ctx context.Context, key, value string) error {
	return c.client.Set(ctx, key, value, 0).Err()
}

func (c *RedisCache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}
