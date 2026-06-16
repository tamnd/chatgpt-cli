package chatgpt

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// Open opens a ChatGPT export file (ZIP or raw JSON) and returns a reader
// positioned at the start of conversations.json content. The caller must close
// the returned ReadCloser when done.
func Open(path string) (io.ReadCloser, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// Detect ZIP by magic bytes PK\x03\x04
	if len(data) >= 4 && data[0] == 0x50 && data[1] == 0x4B && data[2] == 0x03 && data[3] == 0x04 {
		return openZIP(data)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func openZIP(data []byte) (io.ReadCloser, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("zip: %w", err)
	}
	for _, f := range r.File {
		if f.Name == "conversations.json" {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("zip open conversations.json: %w", err)
			}
			// Read into memory so the zip reader can be GC'd.
			buf, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return nil, fmt.Errorf("zip read conversations.json: %w", err)
			}
			return io.NopCloser(bytes.NewReader(buf)), nil
		}
	}
	names := make([]string, len(r.File))
	for i, f := range r.File {
		names[i] = f.Name
	}
	return nil, fmt.Errorf("conversations.json not found in ZIP; contents: %s",
		strings.Join(names, ", "))
}

// StreamConversations reads a JSON array from r and calls fn for each
// Conversation. Streaming keeps memory usage bounded to one conversation at a time.
func StreamConversations(r io.Reader, fn func(*Conversation) error) error {
	dec := json.NewDecoder(r)
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("read JSON: %w", err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		return fmt.Errorf("expected JSON array, got %v", tok)
	}
	for dec.More() {
		var conv Conversation
		if err := dec.Decode(&conv); err != nil {
			return fmt.Errorf("decode conversation: %w", err)
		}
		if err := fn(&conv); err != nil {
			return err
		}
	}
	return nil
}
