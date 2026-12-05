package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/config"
	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/extract"
	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/kafka"
	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/repository"
	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/service"
)

func main() {
	cfg := config.Load()

	repo := repository.NewFileResumeRepository(cfg.UploadDir)

	consumer := kafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroupID)
	defer func() {
		if err := consumer.Close(); err != nil {
			log.Printf("close kafka consumer: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("worker consuming %q from %v (group %q) into %s", cfg.KafkaTopic, cfg.KafkaBrokers, cfg.KafkaGroupID, cfg.UploadDir)

	err := consumer.Run(ctx, func(ctx context.Context, event service.ResumeUploadedEvent) error {
		size, err := repo.Save(ctx, event.Filename, bytes.NewReader(event.Content))
		if err != nil {
			return fmt.Errorf("save resume %q: %w", event.Filename, err)
		}

		log.Printf("stored resume: filename=%q size=%d uploaded_at=%s", event.Filename, size, event.UploadedAt.Format(time.RFC3339))

		text, err := extract.Text(ctx, event.Content)
		if err != nil {
			log.Printf("extract text from %q: %v", event.Filename, err)
			return nil
		}

		// create a file and save the text there
		err = os.WriteFile(event.Filename+".txt", []byte(text), 0644)
		if err != nil {
			log.Printf("error writing file: %v", err)
			return err
		}

		return nil
	})
	if err != nil {
		log.Fatalf("worker stopped: %v", err)
	}

	log.Print("worker stopped")
}
