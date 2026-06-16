package chatgpt

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// statsAcc accumulates statistics across multiple conversations.
type statsAcc struct {
	conversations     int
	messages          int
	userMessages      int
	assistantMessages int
	systemMessages    int
	toolMessages      int
	firstUnix         float64
	lastUnix          float64
	modelCounts       map[string]int
	activeDays        map[string]struct{}
}

func newStatsAcc() *statsAcc {
	return &statsAcc{
		modelCounts: make(map[string]int),
		activeDays:  make(map[string]struct{}),
	}
}

func (a *statsAcc) add(conv *Conversation) {
	a.conversations++

	// Track create_time for date range.
	if conv.CreateTime > 0 {
		if a.firstUnix == 0 || conv.CreateTime < a.firstUnix {
			a.firstUnix = conv.CreateTime
		}
		if conv.CreateTime > a.lastUnix {
			a.lastUnix = conv.CreateTime
		}
		// Active day key in UTC.
		t := UnixToTime(conv.CreateTime)
		a.activeDays[t.Format("2006-01-02")] = struct{}{}
	}

	// Count messages.
	for _, node := range conv.Mapping {
		msg := node.Message
		if msg == nil {
			continue
		}
		a.messages++
		switch msg.Author.Role {
		case "user":
			a.userMessages++
		case "assistant":
			a.assistantMessages++
			slug := msg.Metadata.ModelSlug
			if slug != "" {
				a.modelCounts[slug]++
			}
		case "system":
			a.systemMessages++
		case "tool":
			a.toolMessages++
		}
	}
}

func (a *statsAcc) build() StatsRecord {
	firstDate, lastDate := "", ""
	if a.firstUnix > 0 {
		firstDate = UnixToTime(a.firstUnix).Format(time.RFC3339)
	}
	if a.lastUnix > 0 {
		lastDate = UnixToTime(a.lastUnix).Format(time.RFC3339)
	}

	// Find top model.
	topModel := ""
	topCount := 0
	for slug, count := range a.modelCounts {
		if count > topCount || (count == topCount && slug < topModel) {
			topModel = slug
			topCount = count
		}
	}

	// Build models string: sorted by count desc, then name.
	type modelEntry struct {
		slug  string
		count int
	}
	var entries []modelEntry
	for slug, count := range a.modelCounts {
		entries = append(entries, modelEntry{slug, count})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count > entries[j].count
		}
		return entries[i].slug < entries[j].slug
	})
	parts := make([]string, len(entries))
	for i, e := range entries {
		parts[i] = fmt.Sprintf("%s:%d", e.slug, e.count)
	}
	modelsStr := strings.Join(parts, ",")

	return StatsRecord{
		Conversations:     a.conversations,
		Messages:          a.messages,
		UserMessages:      a.userMessages,
		AssistantMessages: a.assistantMessages,
		SystemMessages:    a.systemMessages,
		ToolMessages:      a.toolMessages,
		FirstDate:         firstDate,
		LastDate:          lastDate,
		DaysActive:        len(a.activeDays),
		TopModel:          topModel,
		Models:            modelsStr,
	}
}

// ComputeStats streams all conversations from r and returns aggregate stats.
func ComputeStats(r io.Reader) (StatsRecord, int, error) {
	acc := newStatsAcc()
	count := 0
	err := StreamConversations(r, func(conv *Conversation) error {
		count++
		acc.add(conv)
		return nil
	})
	if err != nil {
		return StatsRecord{}, count, err
	}
	return acc.build(), count, nil
}
