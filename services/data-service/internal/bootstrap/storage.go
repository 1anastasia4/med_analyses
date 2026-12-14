package bootstrap

import (
	"database/sql"

	"med_analyses/data-service/internal/storage/analysis"
	"med_analyses/data-service/internal/storage/patient"
)

func InitPatientRepository(db *sql.DB) patient.Repository {
	return patient.New(db)
}

func InitAnalysisRepository(db *sql.DB) analysis.Repository {
	return analysis.New(db)
}
