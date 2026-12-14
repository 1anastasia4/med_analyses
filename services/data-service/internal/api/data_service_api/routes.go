package data_service_api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	analyticsv1 "med_analyses/data-service/internal/pb/analytics/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func (h *DataServiceAPI) GetAnalysisResult(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	conn, err := grpc.Dial("analytics-service:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		respondError(w, http.StatusInternalServerError, "grpc dial failed")
		return
	}
	defer conn.Close()

	client := analyticsv1.NewAnalyticsServiceClient(conn)
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	resp, err := client.GetAnalysisResult(ctx, &analyticsv1.GetAnalysisResultRequest{AnalysisId: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	out := map[string]interface{}{
		"analysis_id":       resp.AnalysisId,
		"processing_status": resp.ProcessingStatus,
		"overall_status":    resp.OverallStatus,
		"summary":           resp.Summary,
		"created_at":        resp.CreatedAt,
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"data": out})
}

func (h *DataServiceAPI) Health(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *DataServiceAPI) Routes() http.Handler {
	r := chi.NewRouter()
	r.Post("/api/v1/patients", h.CreatePatient)
	r.Get("/api/v1/patients/{id}", h.GetPatient)
	r.Post("/api/v1/patients/{id}/analyses", h.CreateAnalysis)
	r.Get("/api/v1/analyses/{id}", h.GetAnalysis)
	r.Get("/api/v1/analyses/{id}/result", h.GetAnalysisResult)
	r.Get("/api/v1/patients/{id}/analyses", h.GetPatientAnalyses)
	r.Get("/health", h.Health)
	return r
}
