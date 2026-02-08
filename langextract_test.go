package langextract

import (
	"testing"
)

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	if opts.ModelID != "gemini-2.5-flash" {
		t.Errorf("expected ModelID to be 'gemini-2.5-flash', got %s", opts.ModelID)
	}
	if opts.ExtractionPasses != 1 {
		t.Errorf("expected ExtractionPasses to be 1, got %d", opts.ExtractionPasses)
	}
	if opts.BatchLength != 10 {
		t.Errorf("expected BatchLength to be 10, got %d", opts.BatchLength)
	}
	if opts.MaxWorkers != 10 {
		t.Errorf("expected MaxWorkers to be 10, got %d", opts.MaxWorkers)
	}
}
