package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	_ "med_analyses/api/docs" // generated docs

	"med_analyses/services/data-service/internal/handler"
	"med_analyses/services/data-service/internal/producer"
	"med_analyses/services/data-service/internal/repository"
	"med_analyses/services/data-service/internal/service"
)

func main() {
	dbHost := getEnv("POSTGRES_HOST", "localhost")
	dbPort := getEnv("POSTGRES_PORT", "5432")
	dbUser := getEnv("POSTGRES_USER", "postgres")
	dbPass := getEnv("POSTGRES_PASSWORD", "postgres")
	dbName := getEnv("POSTGRES_DB", "labcontrol")
	kafkaBrokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
	kafkaTopic := getEnv("KAFKA_TOPIC", "analysis.created")
	grpcAddr := getEnv("GRPC_ANALYTICS_ADDR", "localhost:50051")
	httpPort := getEnv("DATA_SERVICE_PORT", "8080")

	dsn := "host=" + dbHost + " port=" + dbPort + " user=" + dbUser + " password=" + dbPass + " dbname=" + dbName + " sslmode=disable"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal("db ping: ", err)
	}

	patientRepo := repository.NewPatientRepository(db)
	analysisRepo := repository.NewAnalysisRepository(db)

	prod := producer.NewKafkaProducer(kafkaBrokers, kafkaTopic)
	defer prod.Close()

	svc := service.NewDataService(patientRepo, analysisRepo, prod)

	h, err := handler.NewHandler(svc, grpcAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer h.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Mount("/", h.Routes())

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// Background retry for pending
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if err := svc.RetryPending(context.Background()); err != nil {
				log.Printf("retry pending: %v", err)
			}
		}
	}()

	log.Printf("Data Service listening on :%s", httpPort)
	if err := http.ListenAndServe(":"+httpPort, r); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
