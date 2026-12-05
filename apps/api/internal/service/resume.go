package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrEmptyFile       = errors.New("uploaded file is empty")
	ErrNotPDF          = errors.New("only PDF files are allowed")
	ErrInvalidFilename = errors.New("invalid file name")
)

type UploadResult struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

type ResumeStorage interface {
	Save(ctx context.Context, filename string, content []byte) (string, error)
}

type ResumeService struct {
	storage   ResumeStorage
	publisher EventPublisher
}

func NewResumeService(storage ResumeStorage, publisher EventPublisher) *ResumeService {
	return &ResumeService{storage: storage, publisher: publisher}
}

func (s *ResumeService) Upload(ctx context.Context, filename string, src io.Reader) (UploadResult, error) {
	safeName, err := sanitizeFilename(filename)
	if err != nil {
		return UploadResult{}, err
	}

	content, err := io.ReadAll(src)
	if err != nil {
		return UploadResult{}, err
	}
	if len(content) == 0 {
		return UploadResult{}, ErrEmptyFile
	}

	header := content
	if len(header) > 512 {
		header = header[:512]
	}
	if http.DetectContentType(header) != "application/pdf" {
		return UploadResult{}, ErrNotPDF
	}

	if s.storage == nil || s.publisher == nil {
		return UploadResult{}, fmt.Errorf("upload resume %q: storage and publisher must be configured", safeName)
	}

	location, err := s.storage.Save(ctx, safeName, content)
	if err != nil {
		return UploadResult{}, fmt.Errorf("store resume %q: %w", safeName, err)
	}

	event := ResumeUploadedEvent{
		Filename:   safeName,
		Location:   location,
		Content:    content,
		UploadedAt: time.Now().UTC(),
	}
	if err := s.publisher.PublishResumeUploaded(ctx, event); err != nil {
		return UploadResult{}, fmt.Errorf("publish resume %q: %w", safeName, err)
	}

	return UploadResult{Filename: safeName, Size: int64(len(content))}, nil
}

func sanitizeFilename(filename string) (string, error) {
	name := filepath.Base(strings.TrimSpace(filename))
	if name == "" || name == "." || name == ".." || name == string(filepath.Separator) {
		return "", ErrInvalidFilename
	}
	return name, nil
}
