package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"med_analyses/services/analytics-service/internal/models"
)

type AnalysisRepository interface {
	GetAnalysisWithPatient(ctx context.Context, id int64) (*models.AnalysisData, error)
	UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error
	GetStatus(ctx context.Context, id int64) (string, error)
}

type ReferenceRepository interface {
	GetByCodeAndGender(ctx context.Context, code, gender string) (*models.ReferenceValue, error)
	GetAllByGender(ctx context.Context, gender string) ([]*models.ReferenceValue, error)
}

type ResultRepository interface {
	Create(ctx context.Context, r *models.Result) error
	GetByAnalysisID(ctx context.Context, analysisID int64) (*models.Result, error)
	Exists(ctx context.Context, analysisID int64) (bool, error)
}

type analysisRepo struct {
	db *sql.DB
}

func NewAnalysisRepository(db *sql.DB) AnalysisRepository {
	return &analysisRepo{db: db}
}

func (r *analysisRepo) GetAnalysisWithPatient(ctx context.Context, id int64) (*models.AnalysisData, error) {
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

func (r *analysisRepo) UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error {
	query := `UPDATE analyses SET status = $1, processed_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, status, processedAt, id)
	return err
}

func (r *analysisRepo) GetStatus(ctx context.Context, id int64) (string, error) {
	query := `SELECT status FROM analyses WHERE id = $1`
	var status string
	err := r.db.QueryRowContext(ctx, query, id).Scan(&status)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("analysis not found")
	}
	return status, err
}

type referenceRepo struct {
	db *sql.DB
}

func NewReferenceRepository(db *sql.DB) ReferenceRepository {
	return &referenceRepo{db: db}
}

func (r *referenceRepo) GetByCodeAndGender(ctx context.Context, code, gender string) (*models.ReferenceValue, error) {
	query := `SELECT id, code, name, unit, gender, min_value, max_value FROM indicator_reference_values WHERE code = $1 AND gender = $2`
	rv := &models.ReferenceValue{}
	err := r.db.QueryRowContext(ctx, query, code, gender).Scan(&rv.ID, &rv.Code, &rv.Name, &rv.Unit, &rv.Gender, &rv.MinValue, &rv.MaxValue)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("reference not found for %s %s", code, gender)
	}
	return rv, err
}

func (r *referenceRepo) GetAllByGender(ctx context.Context, gender string) ([]*models.ReferenceValue, error) {
	query := `SELECT id, code, name, unit, gender, min_value, max_value FROM indicator_reference_values WHERE gender = $1`
	rows, err := r.db.QueryContext(ctx, query, gender)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refs []*models.ReferenceValue
	for rows.Next() {
		rv := &models.ReferenceValue{}
		if err := rows.Scan(&rv.ID, &rv.Code, &rv.Name, &rv.Unit, &rv.Gender, &rv.MinValue, &rv.MaxValue); err != nil {
			return nil, err
		}
		refs = append(refs, rv)
	}
	return refs, rows.Err()
}

type resultRepo struct {
	db *sql.DB
}

func NewResultRepository(db *sql.DB) ResultRepository {
	return &resultRepo{db: db}
}

func (r *resultRepo) Create(ctx context.Context, res *models.Result) error {
	query := `INSERT INTO results (analysis_id, overall_status, summary, created_at) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	return r.db.QueryRowContext(ctx, query, res.AnalysisID, res.OverallStatus, res.Summary, time.Now()).Scan(&res.ID, &res.CreatedAt)
}

func (r *resultRepo) GetByAnalysisID(ctx context.Context, analysisID int64) (*models.Result, error) {
	query := `SELECT id, analysis_id, overall_status, summary, created_at FROM results WHERE analysis_id = $1`
	res := &models.Result{}
	err := r.db.QueryRowContext(ctx, query, analysisID).Scan(&res.ID, &res.AnalysisID, &res.OverallStatus, &res.Summary, &res.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("result not found")
	}
	return res, err
}

func (r *resultRepo) Exists(ctx context.Context, analysisID int64) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM results WHERE analysis_id = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, analysisID).Scan(&exists)
	return exists, err
}
