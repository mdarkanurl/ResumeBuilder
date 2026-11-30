package service

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log"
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

type ResumeRepository interface {
	Save(ctx context.Context, filename string, src io.Reader) (int64, error)
}

type UploadResult struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

type ResumeService struct {
	repo      ResumeRepository
	publisher EventPublisher
}

func NewResumeService(repo ResumeRepository, publisher EventPublisher) *ResumeService {
	return &ResumeService{repo: repo, publisher: publisher}
}

func (s *ResumeService) Upload(ctx context.Context, filename string, src io.Reader) (UploadResult, error) {
	safeName, err := sanitizeFilename(filename)
	if err != nil {
		return UploadResult{}, err
	}

	reader := bufio.NewReader(src)
	header, err := reader.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		return UploadResult{}, err
	}
	if len(header) == 0 {
		return UploadResult{}, ErrEmptyFile
	}
	if http.DetectContentType(header) != "application/pdf" {
		return UploadResult{}, ErrNotPDF
	}

	size, err := s.repo.Save(ctx, safeName, reader)
	if err != nil {
		return UploadResult{}, err
	}

	if s.publisher != nil {
		event := ResumeUploadedEvent{
			Filename:   safeName,
			Size:       size,
			UploadedAt: time.Now().UTC(),
		}
		if err := s.publisher.PublishResumeUploaded(ctx, event); err != nil {
			log.Printf("publish resume-uploaded event for %q: %v", safeName, err)
		}
	}

	return UploadResult{Filename: safeName, Size: size}, nil
}

func sanitizeFilename(filename string) (string, error) {
	name := filepath.Base(strings.TrimSpace(filename))
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "", ErrInvalidFilename
	}
	return name, nil
}
