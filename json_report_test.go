package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteJSONReport(t *testing.T) {
	tempDir := t.TempDir()
	filename := filepath.Join(tempDir, "report.json")

	pages := map[string]PageData{
		"example.com/b": {
			URL:     "https://example.com/b",
			Heading: "B",
		},
		"example.com/a": {
			URL:     "https://example.com/a",
			Heading: "A",
		},
	}

	if err := writeJSONReport(pages, filename); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("unexpected error reading report: %v", err)
	}

	report := string(data)
	if !strings.Contains(report, `"url"`) {
		t.Errorf("expected report to contain json url field")
	}
	if !strings.Contains(report, `"heading"`) {
		t.Errorf("expected report to contain json heading field")
	}
	if strings.Index(report, "https://example.com/a") > strings.Index(report, "https://example.com/b") {
		t.Errorf("expected report pages to be sorted by map key")
	}
}
