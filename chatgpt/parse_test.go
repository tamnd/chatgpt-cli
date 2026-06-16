package chatgpt

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func loadFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../testdata/sample_export.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return data
}

func streamFixture(t *testing.T) []*Conversation {
	t.Helper()
	data := loadFixture(t)
	var convs []*Conversation
	err := StreamConversations(bytes.NewReader(data), func(c *Conversation) error {
		convs = append(convs, c)
		return nil
	})
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	return convs
}

func TestOpenJSON(t *testing.T) {
	rc, err := Open("../testdata/sample_export.json")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
}

func TestStreamConversations(t *testing.T) {
	convs := streamFixture(t)
	if len(convs) != 3 {
		t.Fatalf("want 3 conversations, got %d", len(convs))
	}
	if convs[0].ID != "conv-001" {
		t.Errorf("conv[0].ID = %q, want conv-001", convs[0].ID)
	}
	if convs[1].IsArchived != true {
		t.Error("conv[1].IsArchived should be true")
	}
}

func TestStreamConversationsBadJSON(t *testing.T) {
	err := StreamConversations(strings.NewReader(`{"not": "array"}`), func(*Conversation) error { return nil })
	if err == nil {
		t.Error("expected error for non-array JSON")
	}
}

func TestCanonicalMessages(t *testing.T) {
	convs := streamFixture(t)
	conv := convs[0] // Go generics, canonical path: node-b -> node-c -> node-d
	msgs := CanonicalMessages(conv)

	// Should get node-b (user), node-c (assistant), node-d (user)
	// node-e is on the alternate branch and should NOT appear.
	if len(msgs) != 3 {
		t.Fatalf("want 3 canonical messages, got %d", len(msgs))
	}
	if msgs[0].Author.Role != "user" {
		t.Errorf("msg[0] role = %q, want user", msgs[0].Author.Role)
	}
	if msgs[1].Author.Role != "assistant" {
		t.Errorf("msg[1] role = %q, want assistant", msgs[1].Author.Role)
	}
	if msgs[2].ID != "msg-d" {
		t.Errorf("msg[2].ID = %q, want msg-d", msgs[2].ID)
	}
}

func TestCanonicalMessagesBranch(t *testing.T) {
	convs := streamFixture(t)
	conv := convs[0]
	msgs := CanonicalMessages(conv)

	// node-e (msg-e) must NOT be in canonical path.
	for _, m := range msgs {
		if m.ID == "msg-e" {
			t.Error("msg-e (alternate branch) should not be in canonical messages")
		}
	}
}

func TestExtractText(t *testing.T) {
	convs := streamFixture(t)
	msgs := CanonicalMessages(convs[0])
	text := ExtractText(msgs[0].Content)
	if text != "What is any vs interface{}?" {
		t.Errorf("extracted text = %q", text)
	}
}

func TestConversationModels(t *testing.T) {
	convs := streamFixture(t)
	models := ConversationModels(convs[0])
	if len(models) != 1 || models[0] != "gpt-4o" {
		t.Errorf("models = %v, want [gpt-4o]", models)
	}
}

func TestConversationRecord(t *testing.T) {
	convs := streamFixture(t)
	rec := BuildConversationRecord(convs[0])
	if rec.ID != "conv-001" {
		t.Errorf("ID = %q", rec.ID)
	}
	if rec.Title != "Go generics" {
		t.Errorf("Title = %q", rec.Title)
	}
	if rec.MessageCount != 3 {
		t.Errorf("MessageCount = %d, want 3", rec.MessageCount)
	}
	if rec.UserCount != 2 {
		t.Errorf("UserCount = %d, want 2", rec.UserCount)
	}
	if rec.AssistantCount != 1 {
		t.Errorf("AssistantCount = %d, want 1", rec.AssistantCount)
	}
	if rec.FirstUserMessage != "What is any vs interface{}?" {
		t.Errorf("FirstUserMessage = %q", rec.FirstUserMessage)
	}
	if rec.IsArchived {
		t.Error("IsArchived should be false for conv-001")
	}
}

func TestSearchMatch(t *testing.T) {
	convs := streamFixture(t)
	results := SearchConversation(convs[0], "generics", SearchOptions{})
	if len(results) == 0 {
		t.Error("expected at least one search result for 'generics'")
	}
}

func TestSearchCaseInsensitive(t *testing.T) {
	convs := streamFixture(t)
	results := SearchConversation(convs[0], "INTERFACE{}", SearchOptions{})
	if len(results) == 0 {
		t.Error("case-insensitive search for INTERFACE{} should find results")
	}
}

func TestSearchNoMatch(t *testing.T) {
	convs := streamFixture(t)
	results := SearchConversation(convs[0], "zzznomatch", SearchOptions{})
	if len(results) != 0 {
		t.Errorf("expected no results, got %d", len(results))
	}
}

func TestSearchRoleFilter(t *testing.T) {
	convs := streamFixture(t)
	// "any" appears in the user message; assistant says "alias"
	results := SearchConversation(convs[0], "alias", SearchOptions{Role: "user"})
	if len(results) != 0 {
		t.Errorf("role=user filter: should find no results for 'alias' (assistant word), got %d", len(results))
	}
	results = SearchConversation(convs[0], "alias", SearchOptions{Role: "assistant"})
	if len(results) == 0 {
		t.Error("role=assistant filter: should find 'alias' in assistant message")
	}
}

func TestSearchWordBoundary(t *testing.T) {
	convs := streamFixture(t)
	// "any" as whole word should match "any is an alias"
	results := SearchConversation(convs[0], "any", SearchOptions{WordBound: true})
	if len(results) == 0 {
		t.Error("word boundary search for 'any' should find results")
	}
}

func TestContextSnippet(t *testing.T) {
	ctx := contextSnippet("hello world foo bar", "world", 4)
	if ctx == "" {
		t.Error("expected non-empty context snippet")
	}
	if !strings.Contains(ctx, "world") {
		t.Errorf("context snippet should contain the query word, got %q", ctx)
	}
}

func TestStatsAccumulate(t *testing.T) {
	data := loadFixture(t)
	stats, count, err := ComputeStats(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ComputeStats: %v", err)
	}
	if count != 3 {
		t.Errorf("count = %d, want 3", count)
	}
	if stats.Conversations != 3 {
		t.Errorf("Conversations = %d, want 3", stats.Conversations)
	}
	if stats.TopModel == "" {
		t.Error("TopModel should be non-empty")
	}
	if stats.FirstDate == "" || stats.LastDate == "" {
		t.Error("FirstDate and LastDate should be set")
	}
}

func TestUnixToTime(t *testing.T) {
	t0 := UnixToTime(0)
	if !t0.IsZero() {
		t.Error("UnixToTime(0) should be zero time")
	}
	t1 := UnixToTime(1700000000.0)
	if t1.IsZero() {
		t.Error("UnixToTime(1700000000) should not be zero")
	}
}

func TestAllMessages(t *testing.T) {
	convs := streamFixture(t)
	// conv-001 has 5 nodes, 4 have messages (node-a has null message)
	msgs := AllMessages(convs[0])
	if len(msgs) != 4 {
		t.Errorf("AllMessages: want 4, got %d", len(msgs))
	}
}
