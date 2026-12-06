package consumer

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
	"med_analyses/services/analytics-service/internal/models"
	"med_analyses/services/analytics-service/internal/service"
)

type KafkaConsumer struct {
	reader  *kafka.Reader
	service *service.AnalyticsService
	brokers []string
	topic   string
}

func NewKafkaConsumer(brokers []string, topic, groupID string, svc *service.AnalyticsService) *KafkaConsumer {
	log.Printf("[Kafka] Initializing consumer brokers=%v topic=%s group=%s", brokers, topic, groupID)

	// Try to create topic (ignore error if exists)
	if len(brokers) > 0 {
		conn, err := kafka.Dial("tcp", brokers[0])
		if err != nil {
			log.Printf("[Kafka] Dial warning: %v", err)
		} else {
			err = conn.CreateTopics(kafka.TopicConfig{
				Topic:             topic,
				NumPartitions:     1,
				ReplicationFactor: 1,
			})
			conn.Close()
			if err != nil {
				log.Printf("[Kafka] CreateTopics: %v (may already exist)", err)
			} else {
				log.Printf("[Kafka] Topic %s created/ensured", topic)
			}
		}
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       1,
		MaxBytes:       10e6,
		StartOffset:    kafka.FirstOffset,
		MaxWait:        2 * time.Second,
		CommitInterval: time.Second,
	})

	return &KafkaConsumer{
		reader:  r,
		service: svc,
		brokers: brokers,
		topic:   topic,
	}
}

func (c *KafkaConsumer) Start(ctx context.Context) {
	log.Println("[Kafka] Consumer loop started")
	for {
		select {
		case <-ctx.Done():
			log.Println("[Kafka] Consumer stopping")
			return
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("[Kafka] Fetch error: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}

			log.Printf("[Kafka] Got message offset=%d key=%s value=%s", msg.Offset, string(msg.Key), string(msg.Value))

			var event models.KafkaEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Printf("[Kafka] Unmarshal error: %v", err)
				_ = c.reader.CommitMessages(ctx, msg)
				continue
			}

			log.Printf("[Kafka] Processing analysis_id=%d", event.AnalysisID)
			if err := c.service.ProcessAnalysis(ctx, event.AnalysisID); err != nil {
				log.Printf("[Kafka] Process error for %d: %v", event.AnalysisID, err)
			} else {
				log.Printf("[Kafka] Done analysis_id=%d", event.AnalysisID)
			}

			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				log.Printf("[Kafka] Commit error: %v", err)
			}
		}
	}
}

func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}
