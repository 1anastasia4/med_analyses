package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"os"
	"strings"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"

	analyticsv1 "med_analyses/api/proto/analytics/v1"
	"med_analyses/services/analytics-service/internal/cache"
	"med_analyses/services/analytics-service/internal/consumer"
	"med_analyses/services/analytics-service/internal/handler"
	"med_analyses/services/analytics-service/internal/repository"
	"med_analyses/services/analytics-service/internal/service"
)

func main() {
	dbHost := getEnv("POSTGRES_HOST", "localhost")
	dbPort := getEnv("POSTGRES_PORT", "5432")
	dbUser := getEnv("POSTGRES_USER", "postgres")
	dbPass := getEnv("POSTGRES_PASSWORD", "postgres")
	dbName := getEnv("POSTGRES_DB", "labcontrol")
	kafkaBrokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
	kafkaTopic := getEnv("KAFKA_TOPIC", "analysis.created")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPass := getEnv("REDIS_PASSWORD", "")
	grpcPort := getEnv("ANALYTICS_GRPC_PORT", "50051")

	dsn := "host=" + dbHost + " port=" + dbPort + " user=" + dbUser + " password=" + dbPass + " dbname=" + dbName + " sslmode=disable"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal("db ping: ", err)
	}

	analysisRepo := repository.NewAnalysisRepository(db)
	refRepo := repository.NewReferenceRepository(db)
	resultRepo := repository.NewResultRepository(db)

	redisCache := cache.NewRedisCache(redisAddr, redisPass, 0)
	defer redisCache.Close()

	svc := service.NewAnalyticsService(analysisRepo, refRepo, resultRepo, redisCache, nil)

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := grpc.NewServer()
	h := handler.NewAnalyticsHandler(svc)
	analyticsv1.RegisterAnalyticsServiceServer(grpcServer, h)

	go func() {
		log.Printf("Analytics gRPC listening on :%s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal(err)
		}
	}()

	cons := consumer.NewKafkaConsumer(kafkaBrokers, kafkaTopic, "analytics-v3", svc)
	defer cons.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go cons.Start(ctx)

	select {}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
