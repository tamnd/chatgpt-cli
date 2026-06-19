package chatgpt

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
)

// CanonicalMessages returns the messages on the canonical branch of a
// conversation (root → current_node), skipping null-message nodes.
func CanonicalMessages(conv *Conversation) []*Message {
	if conv.CurrentNode == "" || len(conv.Mapping) == 0 {
		return nil
	}

	// Walk from current_node up to root, collecting node IDs.
	var path []string
	cur := conv.CurrentNode
	for cur != "" {
		path = append(path, cur)
		node, ok := conv.Mapping[cur]
		if !ok || node.Parent == nil {
			break
		}
		// Stop if parent is not in the mapping (i.e., we've hit the root).
		if _, exists := conv.Mapping[*node.Parent]; !exists {
			break
		}
		cur = *node.Parent
	}

	// Reverse to get root→leaf order.
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	// Collect non-null messages.
	var msgs []*Message
	for _, id := range path {
		node, ok := conv.Mapping[id]
		if !ok || node.Message == nil {
			continue
		}
		msgs = append(msgs, node.Message)
	}
	return msgs
}

// AllMessages returns all messages in a conversation regardless of branch,
// useful for search.
func AllMessages(conv *Conversation) []*Message {
	var msgs []*Message
	for _, node := range conv.Mapping {
		if node.Message != nil {
			msgs = append(msgs, node.Message)
		}
	}
	return msgs
}

// ExtractText extracts the plain text from a message's content parts.
// Non-string parts (images, tool outputs, etc.) are silently skipped.
func ExtractText(content Content) string {
	var parts []string
	for _, raw := range content.Parts {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n")
}

// ConversationModels returns the sorted, unique model slugs used in a
// conversation (from assistant message metadata).
func ConversationModels(conv *Conversation) []string {
	seen := map[string]struct{}{}
	var models []string
	for _, node := range conv.Mapping {
		if node.Message == nil || node.Message.Author.Role != "assistant" {
			continue
		}
		slug := node.Message.Metadata.ModelSlug
		if slug == "" {
			continue
		}
		if _, ok := seen[slug]; !ok {
			seen[slug] = struct{}{}
			models = append(models, slug)
		}
	}
	sort.Strings(models)
	return models
}

// UnixToTime converts a float64 Unix timestamp to time.Time.
// Returns zero time if f is zero or negative.
func UnixToTime(f float64) time.Time {
	if f <= 0 {
		return time.Time{}
	}
	sec := int64(f)
	nsec := int64((f - float64(sec)) * 1e9)
	return time.Unix(sec, nsec).UTC()
}
