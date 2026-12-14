package data_service_api

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *DataServiceAPI) GetPatientAnalyses(w http.ResponseWriter, r *http.Request) {
	patientID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	list, err := h.svc.GetPatientAnalyses(r.Context(), patientID)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, list)
}
