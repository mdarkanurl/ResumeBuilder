package service

import (
	"context"
	"time"
)

type ResumeUploadedEvent struct {
	Filename   string    `json:"filename"`
	Size       int64     `json:"size"`
	UploadedAt time.Time `json:"uploaded_at"`
}

type EventPublisher interface {
	PublishResumeUploaded(ctx context.Context, event ResumeUploadedEvent) error
}
