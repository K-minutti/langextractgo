// Package core defines the fundamental types and interfaces for langextract.
package langextract

// AlignmentStatus describes how well an extraction was grounded to source text.
type AlignmentStatus int

const (
	AlignmentExact      AlignmentStatus = iota // Exact token-sequence match.
	AlignmentGreater                           // Matched span is larger than extraction text.
	AlignmentLesser                            // Matched span is smaller than extraction text.
	AlignmentFuzzyMatch                        // Fuzzy match above threshold.
)

func (a AlignmentStatus) String() string {
	switch a {
	case AlignmentExact:
		return "exact"
	case AlignmentGreater:
		return "greater"
	case AlignmentLesser:
		return "lesser"
	case AlignmentFuzzyMatch:
		return "fuzzy_match"
	default:
		return "unknown"
	}
}

// FormatType specifies the structured output format for LLM responses.
type FormatType int

const (
	FormatJSON FormatType = iota
	FormatYAML
)

func (f FormatType) String() string {
	switch f {
	case FormatJSON:
		return "json"
	case FormatYAML:
		return "yaml"
	default:
		return "unknown"
	}
}

// ScoredOutput wraps an LLM response with an optional confidence score.
type ScoredOutput struct {
	Output *string
	Score  *float64
}

// TokenType classifies a token.
type TokenType int

const (
	TokenWord        TokenType = iota // Alphabetic word.
	TokenNumber                       // Numeric token.
	TokenPunctuation                  // Punctuation character(s).
)

func (t TokenType) String() string {
	switch t {
	case TokenWord:
		return "word"
	case TokenNumber:
		return "number"
	case TokenPunctuation:
		return "punctuation"
	default:
		return "unknown"
	}
}

// ConstraintType defines the kind of constraint for controlled generation.
type ConstraintType int

const (
	ConstraintEnum ConstraintType = iota
	ConstraintRegex
)
