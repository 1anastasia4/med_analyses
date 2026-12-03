package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

var db *pgxpool.Pool
var kafkaW *kafka.Writer

func main() {
	var err error
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_NAME"))

	db, err = pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	kafkaW = &kafka.Writer{
		Addr:     kafka.TCP(os.Getenv("KAFKA_BROKERS")),
		Topic:    "lab-file-uploaded",
		Balancer: &kafka.LeastBytes{},
	}
	defer kafkaW.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/api/analyses", uploadAnalysis)
	r.Get("/api/patients/{id}/analytics", getAnalytics)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	r.Get("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "swagger.json") })
	r.Get("/swagger/index.html", swaggerUI)

	log.Println("Data Management Service on :8080")
	http.ListenAndServe(":8080", r)
}

func uploadAnalysis(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pid, _ := strconv.Atoi(q.Get("patient_id"))
	if pid <= 0 {
		http.Error(w, "patient_id required", 400)
		return
	}

	// Blood parameters (optional, defaults to 0)
	hgb := q.Get("hgb")
	rbc := q.Get("rbc")
	hct := q.Get("hct")
	mcv := q.Get("mcv")
	plt := q.Get("plt")
	wbc := q.Get("wbc")
	neut := q.Get("neut")
	lymph := q.Get("lymph")

	var id int
	err := db.QueryRow(context.Background(),
		`INSERT INTO анализы (id_пациента, дата_анализа, примечания) VALUES ($1, $2, $3) RETURNING id`,
		pid, time.Now().Format("2006-01-02"), "OAK upload").Scan(&id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// Save indicator values (simplified: one row per param)
	params := map[string]string{
		"HGB": hgb, "RBC": rbc, "HCT": hct, "MCV": mcv,
		"PLT": plt, "WBC": wbc, "NEUT": neut, "LYMPH": lymph,
	}
	for name, val := range params {
		if val == "" {
			continue
		}
		v, _ := strconv.ParseFloat(val, 64)
		_, _ = db.Exec(context.Background(),
			`INSERT INTO результаты (id_анализа, id_показателя, значение)
			 SELECT $1, id, $2 FROM показатели WHERE название ILIKE $3 LIMIT 1`,
			id, v, "%"+name+"%")
	}

	msg := fmt.Sprintf(`{"analysis_id":%d,"patient_id":%d,"hgb":"%s","rbc":"%s","hct":"%s","mcv":"%s","plt":"%s","wbc":"%s","neut":"%s","lymph":"%s"}`,
		id, pid, hgb, rbc, hct, mcv, plt, wbc, neut, lymph)
	_ = kafkaW.WriteMessages(context.Background(), kafka.Message{Key: []byte(strconv.Itoa(id)), Value: []byte(msg)})

	// Direct call
	go func() {
		url := fmt.Sprintf("http://%s/process?analysis_id=%d&patient_id=%d&hgb=%s&rbc=%s&hct=%s&mcv=%s&plt=%s&wbc=%s&neut=%s&lymph=%s",
			os.Getenv("ANALYTICS_ADDR"), id, pid, hgb, rbc, hct, mcv, plt, wbc, neut, lymph)
		resp, err := http.Post(url, "", nil)
		if err == nil {
			resp.Body.Close()
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"analysis_id":%d,"status":"uploaded"}`, id)
}

func getAnalytics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var summary string
	err := db.QueryRow(context.Background(),
		`SELECT result_summary FROM analytics_results WHERE patient_id=$1 ORDER BY created_at DESC LIMIT 1`, id).Scan(&summary)
	if err != nil {
		summary = "No analytics yet"
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"patient_id":%s,"summary":"%s"}`, id, summary)
}

func swaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, `<!DOCTYPE html><html><head><title>API</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head><body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>window.onload=()=>{SwaggerUIBundle({url:'/swagger/doc.json',dom_id:'#swagger-ui'})}</script></body></html>`)
}
