package langextract

import "context"

// LanguageModel defines the interface that all LLM providers must implement.
// This is the Go equivalent of Python langextract's BaseLanguageModel ABC.
type LanguageModel interface {
	// Infer sends a batch of prompts to the model and returns scored outputs.
	// The returned slice has the same length as prompts.
	Infer(ctx context.Context, prompts []string) ([]ScoredOutput, error)

	// ModelID returns the identifier for this model (e.g. "gemini-2.5-flash").
	ModelID() string
}
