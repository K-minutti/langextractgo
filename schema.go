package langextract

// Constraint represents a controlled-generation constraint for an LLM provider.
type Constraint struct {
	Type   ConstraintType
	Values []string // Enum values or regex patterns.
}

// Schema defines the interface for provider-specific schema handling.
// Providers translate extraction schemas into the format their API expects.
type Schema interface {
	// Apply configures the schema on the underlying provider.
	Apply() error

	// FormatType returns the output format this schema uses.
	FormatType() FormatType
}
