// Package chatgpt parses ChatGPT local conversation exports.
// No network access is needed; all operations work on local ZIP or JSON files.
package chatgpt

import "encoding/json"

// Conversation is the top-level element in conversations.json.
type Conversation struct {
	ID                     string           `json:"id"`
	Title                  string           `json:"title"`
	CreateTime             float64          `json:"create_time"`
	UpdateTime             float64          `json:"update_time"`
	Mapping                map[string]*Node `json:"mapping"`
	CurrentNode            string           `json:"current_node"`
	IsArchived             bool             `json:"is_archived"`
	GizmoID                *string          `json:"gizmo_id"`
	ConversationTemplateID *string          `json:"conversation_template_id"`
	PluginIDs              []string         `json:"plugin_ids"`
	SafeURLs               []string         `json:"safe_urls"`
}

// Node is one vertex in the conversation tree.
type Node struct {
	ID       string   `json:"id"`
	Parent   *string  `json:"parent"`
	Children []string `json:"children"`
	Message  *Message `json:"message"`
}

// Message is the content payload of a node.
type Message struct {
	ID         string          `json:"id"`
	Author     Author          `json:"author"`
	CreateTime *float64        `json:"create_time"`
	UpdateTime *float64        `json:"update_time"`
	Content    Content         `json:"content"`
	Status     string          `json:"status"`
	EndTurn    *bool           `json:"end_turn"`
	Weight     float64         `json:"weight"`
	Metadata   MessageMetadata `json:"metadata"`
	Recipient  string          `json:"recipient"`
}

// Author identifies the sender role.
type Author struct {
	Role     string         `json:"role"`
	Name     *string        `json:"name"`
	Metadata map[string]any `json:"metadata"`
}

// Content holds the message body.
type Content struct {
	ContentType string            `json:"content_type"`
	Parts       []json.RawMessage `json:"parts"`
}

// MessageMetadata is the assistant/tool metadata envelope.
type MessageMetadata struct {
	ModelSlug   string `json:"model_slug"`
	MessageType string `json:"message_type"`
	ParentID    string `json:"parent_id"`
	IsHidden    bool   `json:"is_visually_hidden_from_conversation"`
}

// ConversationRecord is one row in the export output.
type ConversationRecord struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	CreateTime       string   `json:"create_time"`
	UpdateTime       string   `json:"update_time"`
	MessageCount     int      `json:"message_count"`
	UserCount        int      `json:"user_count"`
	AssistantCount   int      `json:"assistant_count"`
	Models           []string `json:"models"`
	FirstUserMessage string   `json:"first_user_message"`
	IsArchived       bool     `json:"is_archived"`
}

// SearchResultRecord is one search hit.
type SearchResultRecord struct {
	ConversationID         string `json:"conversation_id"`
	ConversationTitle      string `json:"conversation_title"`
	MessageID              string `json:"message_id"`
	Role                   string `json:"role"`
	Model                  string `json:"model"`
	CreateTime             string `json:"create_time"`
	Text                   string `json:"text"`
	Context                string `json:"context,omitempty"`
	ConversationCreateTime string `json:"conversation_create_time"`
}

// StatsRecord holds aggregate statistics for an entire export.
type StatsRecord struct {
	Conversations     int    `json:"conversations"`
	Messages          int    `json:"messages"`
	UserMessages      int    `json:"user_messages"`
	AssistantMessages int    `json:"assistant_messages"`
	SystemMessages    int    `json:"system_messages"`
	ToolMessages      int    `json:"tool_messages"`
	FirstDate         string `json:"first_date"`
	LastDate          string `json:"last_date"`
	DaysActive        int    `json:"days_active"`
	TopModel          string `json:"top_model"`
	Models            string `json:"models"`
}
