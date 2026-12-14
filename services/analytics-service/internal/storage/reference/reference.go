package reference

import (
	"context"
	"database/sql"
	"fmt"

	"med_analyses/analytics-service/internal/models"
)

type Repository interface {
	GetByCodeAndGender(ctx context.Context, code, gender string) (*models.ReferenceValue, error)
	GetAllByGender(ctx context.Context, gender string) ([]*models.ReferenceValue, error)
}

type repo struct {
	db *sql.DB
}

func New(db *sql.DB) Repository {
	return &repo{db: db}
}

func (r *repo) GetByCodeAndGender(ctx context.Context, code, gender string) (*models.ReferenceValue, error) {
	query := `SELECT id, code, name, unit, gender, min_value, max_value FROM indicator_reference_values WHERE code = $1 AND gender = $2`
	rv := &models.ReferenceValue{}
	err := r.db.QueryRowContext(ctx, query, code, gender).Scan(&rv.ID, &rv.Code, &rv.Name, &rv.Unit, &rv.Gender, &rv.MinValue, &rv.MaxValue)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("reference not found for %s %s", code, gender)
	}
	return rv, err
}

func (r *repo) GetAllByGender(ctx context.Context, gender string) ([]*models.ReferenceValue, error) {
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
