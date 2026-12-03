package bootstrap

import (
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labcontrol/data-management/internal/config"
	"github.com/labcontrol/data-management/internal/storage"
)

func InitDB(cfg *config.Config) *pgxpool.Pool {
	db, err := pgxpool.New(nil, cfg.DSN())
	if err != nil {
		log.Fatal("db init failed:", err)
	}
	return db
}

func InitStorage(db *pgxpool.Pool) *storage.PGStorage {
	return storage.New(db)
}
