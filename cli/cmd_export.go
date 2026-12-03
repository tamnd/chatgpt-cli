package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/chatgpt-cli/chatgpt"
)

type exportCmd struct {
	out   outputFlags
	since string
	until string
	model string
	limit int
}

func newExportCmd() kit.Command {
	c := &exportCmd{}
	return kit.Command{
		Use:   "export <file>",
		Short: "Parse a ChatGPT export and print conversations as JSONL",
		Long: `Parse a ChatGPT export file (ZIP or JSON) and print one conversation per line.

The file is the conversations.json from your ChatGPT data export
(Settings -> Data Controls -> Export Data). Pass either the ZIP archive
directly or the extracted conversations.json file.

Examples:
  chatgpt export ~/Downloads/chatgpt-export.zip
  chatgpt export conversations.json -o json --limit 10
  chatgpt export conversations.json --model gpt-4o --since 2024-01-01`,
		Args:  kit.ExactArgs(1),
		Flags: c.flags,
		Run:   c.run,
	}
}

func (c *exportCmd) flags(f *kit.FlagSet) {
	f.StringVarP(&c.out.format, "output", "o", "jsonl", "Output format: table|json|jsonl|csv|tsv|raw")
	f.StringSliceVar(&c.out.fields, "fields", nil, "Select and reorder output columns")
	f.BoolVar(&c.out.noHeader, "no-header", false, "Suppress header row")
	f.StringVar(&c.out.tmpl, "template", "", "Go text/template applied per record")
	f.IntVar(&c.limit, "limit", 0, "Stop after N conversations (0 = all)")
	f.StringVar(&c.since, "since", "", "Only include conversations created on or after this date (RFC3339 or YYYY-MM-DD)")
	f.StringVar(&c.until, "until", "", "Only include conversations created on or before this date (RFC3339 or YYYY-MM-DD)")
	f.StringVar(&c.model, "model", "", "Filter to conversations that include this model slug")
}

func (c *exportCmd) run(_ context.Context, args []string) error {
	opts := chatgpt.ExportOptions{Model: c.model}

	if c.since != "" {
		t, err := parseDate(c.since)
		if err != nil {
			return fatalf(2, "--since: %v", err)
		}
		opts.Since = &t
	}
	if c.until != "" {
		t, err := parseDate(c.until)
		if err != nil {
			return fatalf(2, "--until: %v", err)
		}
		opts.Until = &t
	}

	rc, err := chatgpt.Open(args[0])
	if err != nil {
		return fatalf(1, "%v", err)
	}
	defer rc.Close()

	rend := c.out.renderer("jsonl")
	count := 0
	emitted := 0

	err = chatgpt.StreamConversations(rc, func(conv *chatgpt.Conversation) error {
		count++
		if !chatgpt.FilterConversation(conv, opts) {
			return nil
		}
		rec := chatgpt.BuildConversationRecord(conv)
		if err := rend.Render(rec); err != nil {
			return err
		}
		emitted++
		if c.limit > 0 && emitted >= c.limit {
			return fmt.Errorf("limit")
		}
		return nil
	})
	if err != nil && err.Error() != "limit" {
		return fatalf(1, "%v", err)
	}
	if count == 0 {
		return fatalf(3, "no conversations found in %s", args[0])
	}
	return nil
}

// parseDate accepts RFC3339 or YYYY-MM-DD date strings.
func parseDate(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("cannot parse %q as RFC3339 or YYYY-MM-DD", s)
}
