package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"med_analyses/services/data-service/internal/models"
)

type PatientRepository interface {
	Create(ctx context.Context, p *models.Patient) error
	GetByID(ctx context.Context, id int64) (*models.Patient, error)
}

type AnalysisRepository interface {
	Create(ctx context.Context, a *models.Analysis) error
	GetByID(ctx context.Context, id int64) (*models.Analysis, error)
	GetByPatientID(ctx context.Context, patientID int64) ([]*models.Analysis, error)
	UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error
	GetPending(ctx context.Context) ([]*models.Analysis, error)
}

type patientRepo struct {
	db *sql.DB
}

func NewPatientRepository(db *sql.DB) PatientRepository {
	return &patientRepo{db: db}
}

func (r *patientRepo) Create(ctx context.Context, p *models.Patient) error {
	query := `INSERT INTO patients (full_name, birth_date, gender, created_at) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	return r.db.QueryRowContext(ctx, query, p.FullName, p.BirthDate, p.Gender, time.Now()).Scan(&p.ID, &p.CreatedAt)
}

func (r *patientRepo) GetByID(ctx context.Context, id int64) (*models.Patient, error) {
	query := `SELECT id, full_name, birth_date, gender, created_at FROM patients WHERE id = $1`
	p := &models.Patient{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&p.ID, &p.FullName, &p.BirthDate, &p.Gender, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("patient not found")
	}
	return p, err
}

type analysisRepo struct {
	db *sql.DB
}

func NewAnalysisRepository(db *sql.DB) AnalysisRepository {
	return &analysisRepo{db: db}
}

func (r *analysisRepo) Create(ctx context.Context, a *models.Analysis) error {
	query := `INSERT INTO analyses (patient_id, hgb, rbc, hct, mcv, plt, wbc, neut, lymph, status, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id, created_at`
	return r.db.QueryRowContext(ctx, query, a.PatientID, a.HGB, a.RBC, a.HCT, a.MCV, a.PLT, a.WBC, a.NEUT, a.LYMPH, a.Status, time.Now()).Scan(&a.ID, &a.CreatedAt)
}

func (r *analysisRepo) GetByID(ctx context.Context, id int64) (*models.Analysis, error) {
	query := `SELECT id, patient_id, hgb, rbc, hct, mcv, plt, wbc, neut, lymph, status, created_at, processed_at FROM analyses WHERE id = $1`
	a := &models.Analysis{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&a.ID, &a.PatientID, &a.HGB, &a.RBC, &a.HCT, &a.MCV, &a.PLT, &a.WBC, &a.NEUT, &a.LYMPH, &a.Status, &a.CreatedAt, &a.ProcessedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("analysis not found")
	}
	return a, err
}

func (r *analysisRepo) GetByPatientID(ctx context.Context, patientID int64) ([]*models.Analysis, error) {
	query := `SELECT id, patient_id, hgb, rbc, hct, mcv, plt, wbc, neut, lymph, status, created_at, processed_at FROM analyses WHERE patient_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analyses []*models.Analysis
	for rows.Next() {
		a := &models.Analysis{}
		if err := rows.Scan(&a.ID, &a.PatientID, &a.HGB, &a.RBC, &a.HCT, &a.MCV, &a.PLT, &a.WBC, &a.NEUT, &a.LYMPH, &a.Status, &a.CreatedAt, &a.ProcessedAt); err != nil {
			return nil, err
		}
		analyses = append(analyses, a)
	}
	return analyses, rows.Err()
}

func (r *analysisRepo) UpdateStatus(ctx context.Context, id int64, status string, processedAt *time.Time) error {
	query := `UPDATE analyses SET status = $1, processed_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, status, processedAt, id)
	return err
}

func (r *analysisRepo) GetPending(ctx context.Context) ([]*models.Analysis, error) {
	query := `SELECT id, patient_id, hgb, rbc, hct, mcv, plt, wbc, neut, lymph, status, created_at, processed_at FROM analyses WHERE status = 'PENDING' ORDER BY created_at`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analyses []*models.Analysis
	for rows.Next() {
		a := &models.Analysis{}
		if err := rows.Scan(&a.ID, &a.PatientID, &a.HGB, &a.RBC, &a.HCT, &a.MCV, &a.PLT, &a.WBC, &a.NEUT, &a.LYMPH, &a.Status, &a.CreatedAt, &a.ProcessedAt); err != nil {
			return nil, err
		}
		analyses = append(analyses, a)
	}
	return analyses, rows.Err()
}
