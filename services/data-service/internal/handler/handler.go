package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	analyticsv1 "med_analyses/api/proto/analytics/v1"
	"med_analyses/services/data-service/internal/models"
	"med_analyses/services/data-service/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Handler struct {
	svc            service.DataServiceInterface
	grpcClient     analyticsv1.AnalyticsServiceClient
	grpcConn       *grpc.ClientConn
}

func NewHandler(svc service.DataServiceInterface, analyticsAddr string) (*Handler, error) {
	conn, err := grpc.Dial(analyticsAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}
	return &Handler{
		svc:        svc,
		grpcClient: analyticsv1.NewAnalyticsServiceClient(conn),
		grpcConn:   conn,
	}, nil
}

func (h *Handler) Close() error {
	return h.grpcConn.Close()
}

func (h *Handler) Routes() chi.Router {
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


func (h *Handler) CreatePatient(w http.ResponseWriter, r *http.Request) {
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


func (h *Handler) GetPatient(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	p, err := h.svc.GetPatient(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, p)
}

func (h *Handler) CreateAnalysis(w http.ResponseWriter, r *http.Request) {
	patientID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid patient id")
		return
	}
	var req models.AnalysisCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	a, err := h.svc.CreateAnalysis(r.Context(), patientID, req)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, a)
}


func (h *Handler) GetAnalysis(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	a, err := h.svc.GetAnalysis(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, a)
}

func (h *Handler) GetAnalysisResult(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.grpcClient.GetAnalysisResult(ctx, &analyticsv1.GetAnalysisResultRequest{AnalysisId: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("grpc error: %v", err))
		return
	}

	result := map[string]interface{}{
		"analysis_id":       resp.AnalysisId,
		"processing_status": resp.ProcessingStatus,
		"overall_status":    resp.OverallStatus,
		"summary":           resp.Summary,
		"created_at":        resp.CreatedAt,
	}
	respondJSON(w, http.StatusOK, result)
}


func (h *Handler) GetPatientAnalyses(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	analyses, err := h.svc.GetPatientAnalyses(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, analyses)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.SuccessResponse{Data: data})
}

func respondError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.ErrorResponse{Error: msg})
}
