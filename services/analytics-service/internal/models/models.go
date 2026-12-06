package models

import "time"

type ReferenceValue struct {
	ID       int64   `json:"id"`
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Unit     string  `json:"unit"`
	Gender   string  `json:"gender"`
	MinValue float64 `json:"min_value"`
	MaxValue float64 `json:"max_value"`
}

type AnalysisData struct {
	ID        int64   `json:"id"`
	PatientID int64   `json:"patient_id"`
	Gender    string  `json:"gender"`
	HGB       float64 `json:"hgb"`
	RBC       float64 `json:"rbc"`
	HCT       float64 `json:"hct"`
	MCV       float64 `json:"mcv"`
	PLT       float64 `json:"plt"`
	WBC       float64 `json:"wbc"`
	NEUT      float64 `json:"neut"`
	LYMPH     float64 `json:"lymph"`
	Status    string  `json:"status"`
}

type Result struct {
	ID            int64     `json:"id"`
	AnalysisID    int64     `json:"analysis_id"`
	OverallStatus string    `json:"overall_status"`
	Summary       string    `json:"summary"`
	CreatedAt     time.Time `json:"created_at"`
}

type KafkaEvent struct {
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	AnalysisID int64     `json:"analysis_id"`
	CreatedAt  time.Time `json:"created_at"`
}
