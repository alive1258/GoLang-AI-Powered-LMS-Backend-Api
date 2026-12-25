package rag

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// ExtractText is a minimal extractor. In production use:
// - github.com/ledongthuc/pdf for PDF
// - go-docx for docx
// - plain text for txt/md
func ExtractText(contentType string, r io.Reader) (string, error) {
	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, r); err != nil {
		return "", err
	}
	switch contentType {
	case "text/plain", "text/markdown", "":
		return buf.String(), nil
	case "application/pdf":
		// Placeholder — plug pdf library here.
		return "", fmt.Errorf("pdf extraction not wired; add library")
	default:
		// Fallback: try as UTF-8 text
		if s := strings.TrimSpace(buf.String()); s != "" {
			return s, nil
		}
		return "", fmt.Errorf("unsupported content type: %s", contentType)
	}
}