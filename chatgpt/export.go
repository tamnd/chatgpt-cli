package chatgpt

import (
	"strings"
	"time"
)

// ExportOptions controls which conversations are included in export output.
type ExportOptions struct {
	Since *time.Time
	Until *time.Time
	Model string
}

// BuildConversationRecord converts a raw Conversation into a ConversationRecord
// for output.
func BuildConversationRecord(conv *Conversation) ConversationRecord {
	msgs := CanonicalMessages(conv)
	models := ConversationModels(conv)

	var (
		userCount      int
		assistantCount int
		firstUserMsg   string
	)
	for _, m := range msgs {
		switch m.Author.Role {
		case "user":
			userCount++
			if firstUserMsg == "" {
				text := ExtractText(m.Content)
				if len(text) > 200 {
					text = text[:200] + "..."
				}
				firstUserMsg = strings.ReplaceAll(text, "\n", " ")
			}
		case "assistant":
			assistantCount++
		}
	}

	ct := UnixToTime(conv.CreateTime)
	ut := UnixToTime(conv.UpdateTime)

	var ctStr, utStr string
	if !ct.IsZero() {
		ctStr = ct.Format(time.RFC3339)
	}
	if !ut.IsZero() {
		utStr = ut.Format(time.RFC3339)
	}

	return ConversationRecord{
		ID:               conv.ID,
		Title:            conv.Title,
		CreateTime:       ctStr,
		UpdateTime:       utStr,
		MessageCount:     len(msgs),
		UserCount:        userCount,
		AssistantCount:   assistantCount,
		Models:           models,
		FirstUserMessage: firstUserMsg,
		IsArchived:       conv.IsArchived,
	}
}

// FilterConversation returns true if the conversation should be included given
// the export options.
func FilterConversation(conv *Conversation, opts ExportOptions) bool {
	ct := UnixToTime(conv.CreateTime)
	if opts.Since != nil && !ct.IsZero() && ct.Before(*opts.Since) {
		return false
	}
	if opts.Until != nil && !ct.IsZero() && ct.After(*opts.Until) {
		return false
	}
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
			return false
		}
	}
	return true
}
