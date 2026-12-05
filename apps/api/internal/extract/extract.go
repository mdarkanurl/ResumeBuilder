package extract

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/giraffesyo/pdf"
)

func Text(ctx context.Context, content []byte) (string, error) {
	doc, err := pdf.Extract(ctx, bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return "", fmt.Errorf("parse pdf: %w", err)
	}
	return strings.TrimSpace(doc.Text()), nil
}
