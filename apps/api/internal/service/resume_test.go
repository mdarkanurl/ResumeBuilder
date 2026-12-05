package service

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

type capturePublisher struct {
	events []ResumeUploadedEvent
	err    error
}

func (p *capturePublisher) PublishResumeUploaded(_ context.Context, event ResumeUploadedEvent) error {
	p.events = append(p.events, event)
	return p.err
}

func TestUploadPublishesPDFWithoutStoringIt(t *testing.T) {
	publisher := &capturePublisher{}
	svc := NewResumeService(publisher)
	content := []byte("%PDF-1.7\nresume bytes\n")

	result, err := svc.Upload(context.Background(), "../resume.pdf", bytes.NewReader(content))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}

	if result.Filename != "resume.pdf" {
		t.Errorf("filename = %q, want %q", result.Filename, "resume.pdf")
	}
	if result.Size != int64(len(content)) {
		t.Errorf("size = %d, want %d", result.Size, len(content))
	}
	if len(publisher.events) != 1 {
		t.Fatalf("published %d events, want 1", len(publisher.events))
	}
	if !bytes.Equal(publisher.events[0].Content, content) {
		t.Errorf("published content = %q, want %q", publisher.events[0].Content, content)
	}
}

func TestUploadRejectsNonPDF(t *testing.T) {
	publisher := &capturePublisher{}
	svc := NewResumeService(publisher)

	_, err := svc.Upload(context.Background(), "notes.txt", bytes.NewReader([]byte("hello")))
	if !errors.Is(err, ErrNotPDF) {
		t.Fatalf("Upload error = %v, want ErrNotPDF", err)
	}
	if len(publisher.events) != 0 {
		t.Errorf("published %d events for a non-PDF, want 0", len(publisher.events))
	}
}

func TestUploadFailsWhenPublishFails(t *testing.T) {
	publishErr := errors.New("kafka unavailable")
	svc := NewResumeService(&capturePublisher{err: publishErr})

	_, err := svc.Upload(context.Background(), "resume.pdf", bytes.NewReader([]byte("%PDF-1.7\n")))
	if !errors.Is(err, publishErr) {
		t.Fatalf("Upload error = %v, want %v", err, publishErr)
	}
}
