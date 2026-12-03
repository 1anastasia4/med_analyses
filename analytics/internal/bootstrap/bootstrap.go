package bootstrap

import (
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labcontrol/analytics/internal/config"
	"github.com/labcontrol/analytics/internal/storage"
)

func InitDB(cfg *config.Config) *pgxpool.Pool {
	db, err := pgxpool.New(nil, cfg.DSN())
	if err != nil {
		log.Fatal("db init:", err)
	}
	return db
}

func InitStorage(db *pgxpool.Pool) *storage.PGStorage {
	return storage.NewPG(db)
}

func InitCache(addr string) *storage.RedisCache {
	return storage.NewRedis(addr)
}
