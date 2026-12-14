package analysis

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"med_analyses/analytics-service/internal/models"
)

type Repository interface {
	GetAnalysisWithPatient(ctx context.Context, id int64) (*models.AnalysisData, error)
	UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error
	GetStatus(ctx context.Context, id int64) (string, error)
}

type repo struct {
	db *sql.DB
}

func New(db *sql.DB) Repository {
	return &repo{db: db}
}

func (r *repo) GetAnalysisWithPatient(ctx context.Context, id int64) (*models.AnalysisData, error) {
	query := `
		SELECT a.id, a.patient_id, p.gender, a.hgb, a.rbc, a.hct, a.mcv, a.plt, a.wbc, a.neut, a.lymph, a.status
		FROM analyses a
		JOIN patients p ON a.patient_id = p.id
		WHERE a.id = $1
	`
	a := &models.AnalysisData{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID, &a.PatientID, &a.Gender, &a.HGB, &a.RBC, &a.HCT, &a.MCV, &a.PLT, &a.WBC, &a.NEUT, &a.LYMPH, &a.Status,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("analysis not found")
	}
	return a, err
}

func (r *repo) UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error {
	query := `UPDATE analyses SET status = $1, processed_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, status, processedAt, id)
	return err
}

func (r *repo) GetStatus(ctx context.Context, id int64) (string, error) {
	query := `SELECT status FROM analyses WHERE id = $1`
	var status string
	err := r.db.QueryRowContext(ctx, query, id).Scan(&status)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("analysis not found")
	}
	return status, err
}
