package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/service"
)

const (
	publishAttempts = 3
	publishBackoff  = 200 * time.Millisecond
)

var _ service.EventPublisher = (*Producer)(nil)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string, topic string) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  topic,
			Balancer:               &kafka.Hash{},
			RequiredAcks:           kafka.RequireAll,
			MaxAttempts:            1,
			BatchBytes:             maxMessageBytes,
			BatchTimeout:           10 * time.Millisecond,
			WriteTimeout:           10 * time.Second,
			AllowAutoTopicCreation: false,
		},
	}
}

func (p *Producer) PublishResumeUploaded(ctx context.Context, event service.ResumeUploadedEvent) error {
	if len(event.Content) == 0 {
		return fmt.Errorf("marshal resume-uploaded event: empty pdf payload")
	}

	backoff := publishBackoff
	var lastErr error
	for attempt := 1; attempt <= publishAttempts; attempt++ {
		lastErr = p.writer.WriteMessages(ctx, encodeMessage(event))
		if lastErr == nil {
			return nil
		}
		if attempt == publishAttempts {
			break
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("publish resume-uploaded event: %w", ctx.Err())
		case <-time.After(backoff):
			backoff *= 2
		}
	}

	return fmt.Errorf("publish resume-uploaded event after %d attempts: %w", publishAttempts, lastErr)
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
