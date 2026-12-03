package models

type Analysis struct {
	ID        int    `json:"id"`
	PatientID int    `json:"patient_id"`
	Notes     string `json:"notes"`
}

type AnalyticsResult struct {
	PatientID int    `json:"patient_id"`
	Summary   string `json:"summary"`
	Status    string `json:"status"`
}
