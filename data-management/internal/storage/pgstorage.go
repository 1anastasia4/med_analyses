package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *PGStorage {
	return &PGStorage{db: db}
}

func (s *PGStorage) CreateAnalysis(ctx context.Context, patientID int, notes string) (int, error) {
	var id int
	err := s.db.QueryRow(ctx,
		`INSERT INTO анализы (id_пациента, дата_анализа, примечания) VALUES ($1, CURRENT_DATE, $2) RETURNING id`,
		patientID, notes).Scan(&id)
	return id, err
}

func (s *PGStorage) GetAnalytics(ctx context.Context, patientID int) (string, error) {
	var summary string
	err := s.db.QueryRow(ctx,
		`SELECT result_summary FROM analytics_results WHERE patient_id=$1 ORDER BY created_at DESC LIMIT 1`,
		patientID).Scan(&summary)
	return summary, err
}
