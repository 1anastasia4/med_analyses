package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

var db *pgxpool.Pool
var rdb *redis.Client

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

	rdb = redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS_ADDR")})
	defer rdb.Close()

	go runConsumer()

	mux := http.NewServeMux()
	mux.HandleFunc("/process", handleProcess)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	log.Println("Analytics Service on :50051")
	log.Fatal(http.ListenAndServe(":50051", mux))
}

func runConsumer() {
	time.Sleep(15 * time.Second)
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "kafka:9092"
	}
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{brokers},
		Topic:       "lab-file-uploaded",
		GroupID:     "analytics-group",
		StartOffset: kafka.FirstOffset,
		MinBytes:    1,
		MaxBytes:    10e6,
	})
	defer r.Close()
	log.Println("Kafka consumer started")
	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}
		processRaw(string(m.Value))
	}
}

func handleProcess(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	aid, _ := strconv.Atoi(q.Get("analysis_id"))
	pid, _ := strconv.Atoi(q.Get("patient_id"))
	if aid <= 0 || pid <= 0 {
		http.Error(w, "bad params", 400)
		return
	}
	vals := map[string]float64{}
	for _, k := range []string{"hgb", "rbc", "hct", "mcv", "plt", "wbc", "neut", "lymph"} {
		if v := q.Get(k); v != "" {
			vals[k], _ = strconv.ParseFloat(v, 64)
		}
	}
	summary := doProcess(aid, pid, vals)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","summary":"%s"}`, summary)
}

func processRaw(raw string) {
	// simplified: just extract ids if present
	aid, pid := 0, 0
	fmt.Sscanf(raw, `{"analysis_id":%d,"patient_id":%d`, &aid, &pid)
	if aid > 0 && pid > 0 {
		doProcess(aid, pid, nil)
	}
}

func evaluate(vals map[string]float64) (string, string) {
	// Adult male reference ranges (simplified)
	ranges := map[string][2]float64{
		"hgb":   {130, 160},
		"rbc":   {4.0, 5.5},
		"hct":   {40, 50},
		"mcv":   {80, 100},
		"plt":   {150, 400},
		"wbc":   {4.0, 9.0},
		"neut":  {1.8, 7.7},
		"lymph": {1.0, 4.0},
	}
	var issues []string
	for k, r := range ranges {
		v, ok := vals[k]
		if !ok || v == 0 {
			continue
		}
		if v < r[0] || v > r[1] {
			issues = append(issues, strings.ToUpper(k))
		}
	}
	if len(issues) == 0 {
		return "норма", "Все показатели в пределах референсных значений"
	}
	return "патология", "Отклонения: " + strings.Join(issues, ", ")
}

func doProcess(analysisID, patientID int, vals map[string]float64) string {
	verdict, details := evaluate(vals)
	summary := fmt.Sprintf("Analysis #%d patient #%d: %s. %s (%s)",
		analysisID, patientID, verdict, details, time.Now().Format("2006-01-02 15:04"))

	_, err := db.Exec(context.Background(),
		`INSERT INTO analytics_results (patient_id, analysis_id, result_summary, status) VALUES ($1,$2,$3,$4)
		 ON CONFLICT (patient_id, analysis_id) DO UPDATE SET result_summary=EXCLUDED.result_summary, status=EXCLUDED.status`,
		patientID, analysisID, summary, verdict)
	if err != nil {
		log.Println("db error:", err)
	}

	key := fmt.Sprintf("analytics:patient:%d", patientID)
	rdb.Set(context.Background(), key, summary, 24*time.Hour)

	log.Printf("Processed %d: %s", patientID, verdict)
	return summary
}
