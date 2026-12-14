package patient

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"med_analyses/data-service/internal/models"
)

type Repository interface {
	Create(ctx context.Context, p *models.Patient) error
	GetByID(ctx context.Context, id int64) (*models.Patient, error)
}

type repo struct {
	db *sql.DB
}

func New(db *sql.DB) Repository {
	return &repo{db: db}
}

func (r *repo) Create(ctx context.Context, p *models.Patient) error {
	query := `INSERT INTO patients (full_name, birth_date, gender, created_at) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	return r.db.QueryRowContext(ctx, query, p.FullName, p.BirthDate, p.Gender, time.Now()).Scan(&p.ID, &p.CreatedAt)
}

func (r *repo) GetByID(ctx context.Context, id int64) (*models.Patient, error) {
	query := `SELECT id, full_name, birth_date, gender, created_at FROM patients WHERE id = $1`
	p := &models.Patient{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&p.ID, &p.FullName, &p.BirthDate, &p.Gender, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("patient not found")
	}
	return p, err
}
