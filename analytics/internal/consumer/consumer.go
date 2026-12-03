package consumer

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type Handler func(raw string)

type Consumer struct {
	reader  *kafka.Reader
	handler Handler
}

func New(brokers, topic, group string, h Handler) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:     []string{brokers},
			Topic:       topic,
			GroupID:     group,
			StartOffset: kafka.FirstOffset,
			MinBytes:    1,
			MaxBytes:    10e6,
		}),
		handler: h,
	}
}

func (c *Consumer) Run(ctx context.Context) {
	log.Println("Kafka consumer started")
	for {
		select {
		case <-ctx.Done():
			return
		default:
			m, err := c.reader.ReadMessage(ctx)
			if err != nil {
				time.Sleep(2 * time.Second)
				continue
			}
			log.Printf("received: %s", string(m.Value))
			c.handler(string(m.Value))
		}
	}
}

func (c *Consumer) Close() {
	c.reader.Close()
}

func ParseEvent(raw string) (analysisID, patientID int) {
	fmt.Sscanf(raw, `{"analysis_id":%d,"patient_id":%d`, &analysisID, &patientID)
	return
}
