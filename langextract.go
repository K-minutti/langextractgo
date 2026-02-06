// Package langextract extracts structured information from unstructured text
// using LLMs with precise source grounding.
//
// This is a Go port of the Python langextract library
// (https://github.com/google/langextract).
package langextract

import (
	"context"

	"github.com/K-minutti/langextractgo/core"
)

// Options configures the extraction pipeline.
type Options struct {
	// ModelID selects the LLM provider and model (e.g. "gemini-2.5-flash").
	ModelID string

	// APIKey for the LLM provider. If empty, read from environment.
	APIKey string

	// FormatType controls whether LLM output is JSON or YAML.
	FormatType *core.FormatType

	// MaxCharBuffer is the maximum characters per chunk. 0 means auto.
	MaxCharBuffer int

	// Temperature for LLM sampling. nil means provider default.
	Temperature *float64

	// ExtractionPasses is the number of extraction passes for higher recall.
	ExtractionPasses int

	// BatchLength is the number of chunks per inference batch.
	BatchLength int

	// MaxWorkers is the maximum number of concurrent inference goroutines.
	MaxWorkers int

	// ContextWindowChars is the number of trailing characters from the
	// previous chunk injected for cross-chunk coreference resolution.
	ContextWindowChars int
}

// DefaultOptions returns Options with sensible defaults matching the Python library.
func DefaultOptions() Options {
	return Options{
		ModelID:          "gemini-2.5-flash",
		ExtractionPasses: 1,
		BatchLength:      10,
		MaxWorkers:       10,
	}
}

// Extract runs the extraction pipeline on the given text.
//
// promptDescription tells the LLM what to extract.
// examples provides few-shot demonstrations.
// opts configures the pipeline; nil uses DefaultOptions.
//
// This is the primary entry point, equivalent to Python's lx.extract().
func Extract(
	ctx context.Context,
	text string,
	promptDescription string,
	examples []core.ExampleData,
	opts *Options,
) (*core.AnnotatedDocument, error) {
	// TODO: implement extraction pipeline
	return nil, nil
}

// ExtractDocuments runs the extraction pipeline on multiple documents.
func ExtractDocuments(
	ctx context.Context,
	documents []core.Document,
	promptDescription string,
	examples []core.ExampleData,
	opts *Options,
) ([]core.AnnotatedDocument, error) {
	// TODO: implement extraction pipeline
	return nil, nil
}
