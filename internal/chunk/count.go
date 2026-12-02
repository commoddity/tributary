// Package chunk splits a normalized document into ordered, citation-sized
// chunks with a deterministic header, an approximate token count and a
// content hash.
package chunk

import (
	"errors"
	"sync"

	"github.com/weaviate/tiktoken-go"
)

var (
	encOnce sync.Once
	enc     *tiktoken.Tiktoken
	encErr  error
	encMu   sync.Mutex
)

// Count returns the approximate cl100k_base token count of text.
func Count(text string) (int, error) {
	if text == "" {
		return 0, nil
	}
	encOnce.Do(func() {
		enc, encErr = tiktoken.GetEncoding("cl100k_base")
	})
	if encErr != nil {
		return 0, encErr
	}
	encMu.Lock()
	defer encMu.Unlock()
	return len(enc.EncodeOrdinary(text)), nil
}

// Prefix returns text unchanged when it fits maxTokens, otherwise the leading tokens.
func Prefix(text string, maxTokens int) (string, error) {
	if maxTokens < 1 {
		return "", errors.New("chunk: invalid token cap")
	}
	if text == "" {
		return "", nil
	}
	encOnce.Do(func() {
		enc, encErr = tiktoken.GetEncoding("cl100k_base")
	})
	if encErr != nil {
		return "", encErr
	}
	encMu.Lock()
	defer encMu.Unlock()
	tokens := enc.EncodeOrdinary(text)
	if len(tokens) <= maxTokens {
		return text, nil
	}
	return enc.Decode(tokens[:maxTokens]), nil
}
