package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"

	"github.com/jayaram/url-shortener/redirect-service/internal/models"
)

type ClickProducer struct {
	writer *kafka.Writer
}

func NewClickProducer(brokers []string, topic string) (*ClickProducer, error) {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &ClickProducer{writer: writer}, nil
}

func (p *ClickProducer) PublishClick(ctx context.Context, event models.ClickEvent) {
	go func() {
		payload, err := json.Marshal(event)
		if err != nil {
			log.Printf("failed to marshal click event: %v", err)
			return
		}

		msg := kafka.Message{
			Key:   []byte(event.ShortCode),
			Value: payload,
		}

		if err := p.writer.WriteMessages(ctx, msg); err != nil {
			log.Printf("kafka publish error: %v", err)
		}
	}()
}

func (p *ClickProducer) Close() error {
	return p.writer.Close()
}
