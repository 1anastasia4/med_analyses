package result

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"med_analyses/analytics-service/internal/models"
)

type Repository interface {
	Create(ctx context.Context, r *models.Result) error
	GetByAnalysisID(ctx context.Context, analysisID int64) (*models.Result, error)
	Exists(ctx context.Context, analysisID int64) (bool, error)
}

type repo struct {
	db *sql.DB
}

func New(db *sql.DB) Repository {
	return &repo{db: db}
}

func (r *repo) Create(ctx context.Context, res *models.Result) error {
	query := `INSERT INTO results (analysis_id, overall_status, summary, created_at) VALUES ($1, $2, $3, $4) RETURNING id`
	return r.db.QueryRowContext(ctx, query, res.AnalysisID, res.OverallStatus, res.Summary, time.Now()).Scan(&res.ID)
}

func (r *repo) GetByAnalysisID(ctx context.Context, analysisID int64) (*models.Result, error) {
	query := `SELECT id, analysis_id, overall_status, summary, created_at FROM results WHERE analysis_id = $1`
	res := &models.Result{}
	err := r.db.QueryRowContext(ctx, query, analysisID).Scan(&res.ID, &res.AnalysisID, &res.OverallStatus, &res.Summary, &res.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("result not found")
	}
	return res, err
}

func (r *repo) Exists(ctx context.Context, analysisID int64) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM results WHERE analysis_id = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, analysisID).Scan(&exists)
	return exists, err
}
