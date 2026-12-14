package data_service_api

import (
	"encoding/json"
	"net/http"

	"med_analyses/data-service/internal/models"
)

func (h *DataServiceAPI) CreatePatient(w http.ResponseWriter, r *http.Request) {
	var req models.PatientCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.FullName == "" || req.BirthDate == "" || req.Gender == "" {
		respondError(w, http.StatusBadRequest, "full_name, birth_date, gender required")
		return
	}

	p, err := h.svc.CreatePatient(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, p)
}
