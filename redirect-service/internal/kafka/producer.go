package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/IBM/sarama"

	"github.com/jayaram/url-shortener/redirect-service/internal/models"
)

type ClickProducer struct {
	producer sarama.AsyncProducer
	topic    string
}

func NewClickProducer(brokers []string, topic string) (*ClickProducer, error) {
	cfg := sarama.NewConfig()
	cfg.Producer.Return.Successes = false
	cfg.Producer.Return.Errors = true
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Idempotent = true
	cfg.Producer.Retry.Max = 5
	cfg.Producer.Retry.Backoff = 200 * time.Millisecond
	cfg.Net.MaxOpenRequests = 1
	cfg.Producer.Partitioner = sarama.NewHashPartitioner
	cfg.Version = sarama.V3_6_0_0

	prod, err := sarama.NewAsyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}

	cp := &ClickProducer{producer: prod, topic: topic}
	go cp.logErrors()
	return cp, nil
}

func (p *ClickProducer) PublishClick(ctx context.Context, event models.ClickEvent) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("failed to marshal click event: %v", err)
		return
	}

	msg := &sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(event.ShortCode),
		Value: sarama.ByteEncoder(payload),
	}

	select {
	case p.producer.Input() <- msg:
	case <-ctx.Done():
		log.Printf("dropped click event: %v", ctx.Err())
	default:
		log.Printf("dropped click event: producer input channel full")
	}
}

func (p *ClickProducer) Close() error {
	return p.producer.Close()
}

func (p *ClickProducer) logErrors() {
	for err := range p.producer.Errors() {
		log.Printf("kafka publish error: %v", err)
	}
}
