package ai

import "strings"

const (
	chunkSize    = 2000 // approximate characters per chunk
	chunkOverlap = 200  // overlap between consecutive chunks
)

// TextChunker splits text into overlapping segments for embedding.
type TextChunker struct{}

// NewChunker creates a new text chunker.
func NewChunker() *TextChunker {
	return &TextChunker{}
}

// Chunk splits text into pieces of roughly chunkSize characters with overlap.
// It tries to break on paragraph boundaries first, then sentence boundaries.
func (c *TextChunker) Chunk(text string) []string {
	text = strings.TrimSpace(text)
	if len(text) == 0 {
		return nil
	}

	// Short text doesn't need splitting.
	if len(text) <= chunkSize {
		return []string{text}
	}

	var chunks []string
	start := 0

	for start < len(text) {
		end := start + chunkSize
		if end >= len(text) {
			chunks = append(chunks, strings.TrimSpace(text[start:]))
			break
		}

		// Try to find a paragraph break near the end of the chunk.
		breakPoint := findBreak(text, start, end)
		chunk := strings.TrimSpace(text[start:breakPoint])
		if len(chunk) > 0 {
			chunks = append(chunks, chunk)
		}

		// Move forward with overlap.
		start = breakPoint - chunkOverlap
		if start < 0 {
			start = 0
		}
		// Avoid infinite loop if break point didn't advance.
		if start <= (breakPoint - chunkSize) {
			start = breakPoint
		}
	}

	return chunks
}

// findBreak looks for the best split point near the target end position.
// Prefers paragraph breaks ("\n\n"), then sentence endings (". "), then the raw boundary.
func findBreak(text string, start, end int) int {
	// Search backward from end for a paragraph boundary.
	searchFrom := end
	searchTo := end - chunkOverlap
	if searchTo < start {
		searchTo = start
	}

	segment := text[searchTo:searchFrom]

	// Look for paragraph break.
	if idx := strings.LastIndex(segment, "\n\n"); idx != -1 {
		return searchTo + idx + 2
	}

	// Look for sentence ending.
	if idx := strings.LastIndex(segment, ". "); idx != -1 {
		return searchTo + idx + 2
	}

	// Look for newline.
	if idx := strings.LastIndex(segment, "\n"); idx != -1 {
		return searchTo + idx + 1
	}

	// Fall back to space boundary.
	if idx := strings.LastIndex(segment, " "); idx != -1 {
		return searchTo + idx + 1
	}

	// No good break found; split at the hard limit.
	return end
}
