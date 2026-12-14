package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type KafkaProducer interface {
	PublishAnalysisCreated(ctx context.Context, analysisID int64) error
	Close() error
}

type kafkaProducer struct {
	writer *kafka.Writer
	topic  string
}

func NewKafkaProducer(brokers []string, topic string) KafkaProducer {
	log.Printf("Kafka producer initialized, brokers=%v, topic=%s", brokers, topic)
	return &kafkaProducer{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  topic,
			Balancer:               &kafka.LeastBytes{},
			RequiredAcks:           kafka.RequireOne,
			Async:                  false,
			AllowAutoTopicCreation: true,
			BatchTimeout:           10 * time.Millisecond,
		},
		topic: topic,
	}
}

func (p *kafkaProducer) PublishAnalysisCreated(ctx context.Context, analysisID int64) error {
	event := map[string]interface{}{
		"event_id":    uuid.New().String(),
		"event_type":  "analysis.created",
		"analysis_id": analysisID,
		"created_at":  time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(fmt.Sprintf("%d", analysisID)),
		Value: data,
	}

	// Short timeout so the HTTP request doesn't hang
	pubCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := p.writer.WriteMessages(pubCtx, msg); err != nil {
		return fmt.Errorf("kafka write: %w", err)
	}
	log.Printf("Successfully published analysis.created for analysis_id=%d", analysisID)
	return nil
}

func (p *kafkaProducer) Close() error {
	return p.writer.Close()
}