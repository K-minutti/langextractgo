# langextractgo

`langextractgo` is a Go library for extracting structured information from unstructured text using Large Language Models (LLMs) with precise source grounding. It is a port of the Python library [`langextract`](https://github.com/google/langextract).

## Installation

```bash
go get github.com/K-minutti/langextractgo
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/K-minutti/langextractgo"
)

func main() {
	ctx := context.Background()
	text := "The quick brown fox jumps over the lazy dog."

	// Configure options (API key from env var by default)
	opts := langextract.DefaultOptions()

	// Define extraction schema via prompt description and examples (simplified)
	// In a real scenario, you would provide struct definitions or schema
	doc, err := langextract.Extract(
		ctx,
		text,
		"Extract animal actions",
		nil, // examples
		&opts,
	)
	if err != nil {
		log.Fatalf("Extraction failed: %v", err)
	}

	fmt.Printf("Extracted: %v\n", doc)
}
```

## Features

- **LLM-powered extraction**: Supports Gemini and potentially other models.
- **Source Grounding**: Aligns extracted data back to the original text.
- **Structured Output**: JSON or YAML format.
- **Chunking**: Handles large documents by processing chunks.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for details on how to contribute.

## License

Apache 2.0
