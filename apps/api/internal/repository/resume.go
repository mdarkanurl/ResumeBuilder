package repository

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var ErrInvalidFilename = errors.New("invalid file name")

type FileResumeRepository struct {
	dir string
}

func NewFileResumeRepository(dir string) *FileResumeRepository {
	return &FileResumeRepository{dir: dir}
}

func (r *FileResumeRepository) Save(ctx context.Context, filename string, src io.Reader) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	name := filepath.Base(strings.TrimSpace(filename))
	if name == "" || name == "." || name == string(filepath.Separator) {
		return 0, ErrInvalidFilename
	}

	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return 0, fmt.Errorf("create upload directory: %w", err)
	}

	dst, err := os.Create(filepath.Join(r.dir, name))
	if err != nil {
		return 0, fmt.Errorf("create file: %w", err)
	}

	written, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()

	if copyErr != nil {
		return written, fmt.Errorf("write file: %w", copyErr)
	}
	if closeErr != nil {
		return written, fmt.Errorf("close file: %w", closeErr)
	}
	return written, nil
}
