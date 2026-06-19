package cli

import (
	"context"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/chatgpt-cli/chatgpt"
)

type statsCmd struct {
	out outputFlags
}

func newStatsCmd() kit.Command {
	c := &statsCmd{}
	return kit.Command{
		Use:   "stats <file>",
		Short: "Print aggregate statistics for a ChatGPT export",
		Long: `Print statistics about your ChatGPT conversation history.

Reports total conversations, messages by role, date range, active days,
and model usage broken down by model slug.

Examples:
  chatgpt stats ~/Downloads/chatgpt-export.zip
  chatgpt stats conversations.json -o json | jq .top_model`,
		Args:  kit.ExactArgs(1),
		Flags: c.flags,
		Run:   c.run,
	}
}

func (c *statsCmd) flags(f *kit.FlagSet) {
	f.StringVarP(&c.out.format, "output", "o", "table", "Output format: table|json|jsonl|csv|tsv|raw")
	f.StringSliceVar(&c.out.fields, "fields", nil, "Select and reorder output columns")
	f.BoolVar(&c.out.noHeader, "no-header", false, "Suppress header row")
	f.StringVar(&c.out.tmpl, "template", "", "Go text/template applied per record")
}

func (c *statsCmd) run(_ context.Context, args []string) error {
	rc, err := chatgpt.Open(args[0])
	if err != nil {
		return fatalf(1, "%v", err)
	}
	defer rc.Close()

	stats, count, err := chatgpt.ComputeStats(rc)
	if err != nil {
		return fatalf(1, "%v", err)
	}
	if count == 0 {
		return fatalf(3, "no conversations found in %s", args[0])
	}

	rend := c.out.renderer("table")
	return rend.Render(stats)
}
