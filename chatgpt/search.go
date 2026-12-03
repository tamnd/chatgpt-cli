package chatgpt

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// SearchOptions controls search behaviour.
type SearchOptions struct {
	Role      string // filter by author role ("user", "assistant", etc.)
	WordBound bool   // require whole-word match
	Context   int    // characters of surrounding context to include
	Model     string // filter to conversations that include this model
}

// SearchConversation searches all messages in a conversation for query and
// returns matching SearchResultRecords.
func SearchConversation(conv *Conversation, query string, opts SearchOptions) []SearchResultRecord {
	if opts.Model != "" {
		models := ConversationModels(conv)
		found := false
		for _, m := range models {
			if strings.EqualFold(m, opts.Model) {
				found = true
				break
			}
		}
		if !found {
			return nil
		}
	}

	var matcher func(text string) bool
	if opts.WordBound {
		re := regexp.MustCompile(fmt.Sprintf(`(?i)\b%s\b`, regexp.QuoteMeta(query)))
		matcher = func(text string) bool { return re.MatchString(text) }
	} else {
		lq := strings.ToLower(query)
		matcher = func(text string) bool { return strings.Contains(strings.ToLower(text), lq) }
	}

	ctStr := ""
	if ct := UnixToTime(conv.CreateTime); !ct.IsZero() {
		ctStr = ct.Format(time.RFC3339)
	}

	var results []SearchResultRecord
	for _, msg := range AllMessages(conv) {
		if msg == nil {
			continue
		}
		if opts.Role != "" && msg.Author.Role != opts.Role {
			continue
		}
		text := ExtractText(msg.Content)
		if !matcher(text) {
			continue
		}

		var msgCtStr string
		if msg.CreateTime != nil {
			if t := UnixToTime(*msg.CreateTime); !t.IsZero() {
				msgCtStr = t.Format(time.RFC3339)
			}
		}

		ctx := ""
		if opts.Context > 0 {
			ctx = contextSnippet(text, query, opts.Context)
		}

		results = append(results, SearchResultRecord{
			ConversationID:         conv.ID,
			ConversationTitle:      conv.Title,
			MessageID:              msg.ID,
			Role:                   msg.Author.Role,
			Model:                  msg.Metadata.ModelSlug,
			CreateTime:             msgCtStr,
			Text:                   truncateText(text, 500),
			Context:                ctx,
			ConversationCreateTime: ctStr,
		})
	}
	return results
}

func contextSnippet(text, query string, window int) string {
	idx := strings.Index(strings.ToLower(text), strings.ToLower(query))
	if idx < 0 {
		return ""
	}
	start := idx - window
	if start < 0 {
		start = 0
	}
	end := idx + len(query) + window
	if end > len(text) {
		end = len(text)
	}
	snippet := text[start:end]
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(text) {
		snippet = snippet + "..."
	}
	return snippet
}

func truncateText(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
