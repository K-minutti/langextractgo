package langextract

import "github.com/google/uuid"

// CharInterval represents a character span in source text [Start, End).
type CharInterval struct {
	Start int `json:"start_pos"`
	End   int `json:"end_pos"`
}

// Len returns the length of the interval.
func (c CharInterval) Len() int {
	return c.End - c.Start
}

// Extraction represents a single piece of structured information extracted
// from source text, with optional grounding back to the source.
type Extraction struct {
	Class           string           `json:"extraction_class"`
	Text            string           `json:"extraction_text"`
	CharInterval    *CharInterval    `json:"char_interval,omitempty"`
	AlignmentStatus *AlignmentStatus `json:"alignment_status,omitempty"`
	ExtractionIndex *int             `json:"extraction_index,omitempty"`
	GroupIndex      *int             `json:"group_index,omitempty"`
	Description     string           `json:"description,omitempty"`
	Attributes      map[string]any   `json:"attributes,omitempty"`
}

// Document represents an input document for extraction.
type Document struct {
	Text              string `json:"text"`
	AdditionalContext string `json:"additional_context,omitempty"`
	DocumentID        string `json:"document_id"`
}

// NewDocument creates a Document with an auto-generated UUID if id is empty.
func NewDocument(text, additionalContext, id string) Document {
	if id == "" {
		id = uuid.New().String()
	}
	return Document{
		Text:              text,
		AdditionalContext: additionalContext,
		DocumentID:        id,
	}
}

// AnnotatedDocument is the output of the extraction pipeline: the original
// document text paired with grounded extractions.
type AnnotatedDocument struct {
	Text        string       `json:"text,omitempty"`
	Extractions []Extraction `json:"extractions,omitempty"`
	DocumentID  string       `json:"document_id"`
}

// ExampleData holds a few-shot example: source text and expected extractions.
type ExampleData struct {
	Text        string       `json:"text"`
	Extractions []Extraction `json:"extractions"`
}

// Token represents a single token produced by the tokenizer.
type Token struct {
	Index                  int          `json:"index"`
	Type                   TokenType    `json:"token_type"`
	CharInterval           CharInterval `json:"char_interval"`
	FirstTokenAfterNewline bool         `json:"first_token_after_newline"`
}

// TextChunk represents a segment of a document used for batched LLM inference.
type TextChunk struct {
	TokenStart int
	TokenEnd   int
	Document   *Document
}
