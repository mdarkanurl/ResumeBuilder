package service

import (
	"context"
	"time"
)

type ResumeUploadedEvent struct {
	Filename       string
	Location       string
	JobDescription string
	Content        []byte
	UploadedAt     time.Time
}

func (e ResumeUploadedEvent) Size() int64 {
	return int64(len(e.Content))
}

type EventPublisher interface {
	PublishResumeUploaded(ctx context.Context, event ResumeUploadedEvent) error
}
