package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/config"
	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/kafka"
	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/service"
)

func main() {
	cfg := config.Load()

	consumer := kafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroupID)
	defer func() {
		if err := consumer.Close(); err != nil {
			log.Printf("close kafka consumer: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("worker consuming %q from %v (group %q)", cfg.KafkaTopic, cfg.KafkaBrokers, cfg.KafkaGroupID)

	err := consumer.Run(ctx, func(_ context.Context, event service.ResumeUploadedEvent) error {
		log.Printf("resume uploaded: filename=%q size=%d uploaded_at=%s", event.Filename, event.Size, event.UploadedAt.Format(time.RFC3339))
		return nil
	})
	if err != nil {
		log.Fatalf("worker stopped: %v", err)
	}

	log.Print("worker stopped")
}
