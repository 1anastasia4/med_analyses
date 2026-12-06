package models

import "time"

type Patient struct {
	ID        int64     `json:"id"`
	FullName  string    `json:"full_name"`
	BirthDate time.Time `json:"birth_date"`
	Gender    string    `json:"gender"`
	CreatedAt time.Time `json:"created_at"`
}

type Analysis struct {
	ID          int64      `json:"id"`
	PatientID   int64      `json:"patient_id"`
	HGB         float64    `json:"hgb"`
	RBC         float64    `json:"rbc"`
	HCT         float64    `json:"hct"`
	MCV         float64    `json:"mcv"`
	PLT         float64    `json:"plt"`
	WBC         float64    `json:"wbc"`
	NEUT        float64    `json:"neut"`
	LYMPH       float64    `json:"lymph"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
}

type AnalysisCreateRequest struct {
	HGB   float64 `json:"hgb" binding:"required,gt=0"`
	RBC   float64 `json:"rbc" binding:"required,gt=0"`
	HCT   float64 `json:"hct" binding:"required,gt=0"`
	MCV   float64 `json:"mcv" binding:"required,gt=0"`
	PLT   float64 `json:"plt" binding:"required,gt=0"`
	WBC   float64 `json:"wbc" binding:"required,gt=0"`
	NEUT  float64 `json:"neut" binding:"required,gt=0"`
	LYMPH float64 `json:"lymph" binding:"required,gt=0"`
}

type PatientCreateRequest struct {
	FullName  string `json:"full_name" binding:"required"`
	BirthDate string `json:"birth_date" binding:"required"`
	Gender    string `json:"gender" binding:"required,oneof=MALE FEMALE"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SuccessResponse struct {
	Data interface{} `json:"data"`
}
