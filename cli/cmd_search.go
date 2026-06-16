package cli

import (
	"context"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/chatgpt-cli/chatgpt"
)

type searchCmd struct {
	out      outputFlags
	role     string
	wordBound bool
	context  int
	model    string
	limit    int
}

func newSearchCmd() kit.Command {
	c := &searchCmd{}
	return kit.Command{
		Use:   "search <file> <query>",
		Short: "Search message content in a ChatGPT export",
		Long: `Search all message content in a ChatGPT export for a query string.

Performs case-insensitive substring search by default. Use --word for
whole-word matching. Emits one result record per matching message.

Examples:
  chatgpt search conversations.json "goroutine"
  chatgpt search ~/Downloads/export.zip "context.Context" --role user --limit 20
  chatgpt search conversations.json "GPT-4" --word -o csv`,
		Args:  kit.ExactArgs(2),
		Flags: c.flags,
		Run:   c.run,
	}
}

func (c *searchCmd) flags(f *kit.FlagSet) {
	f.StringVarP(&c.out.format, "output", "o", "jsonl", "Output format: table|json|jsonl|csv|tsv|raw")
	f.StringSliceVar(&c.out.fields, "fields", nil, "Select and reorder output columns")
	f.BoolVar(&c.out.noHeader, "no-header", false, "Suppress header row")
	f.StringVar(&c.out.tmpl, "template", "", "Go text/template applied per record")
	f.IntVar(&c.limit, "limit", 0, "Max results (0 = all)")
	f.StringVar(&c.role, "role", "", "Restrict search to messages from this role (user|assistant|system|tool)")
	f.BoolVar(&c.wordBound, "word", false, "Require whole-word match")
	f.IntVar(&c.context, "context", 0, "Characters of surrounding context to include")
	f.StringVar(&c.model, "model", "", "Only search within conversations that include this model")
}

func (c *searchCmd) run(_ context.Context, args []string) error {
	file, query := args[0], args[1]

	opts := chatgpt.SearchOptions{
		Role:      c.role,
		WordBound: c.wordBound,
		Context:   c.context,
		Model:     c.model,
	}

	rc, err := chatgpt.Open(file)
	if err != nil {
		return fatalf(1, "%v", err)
	}
	defer rc.Close()

	rend := c.out.renderer("jsonl")
	emitted := 0

	err = chatgpt.StreamConversations(rc, func(conv *chatgpt.Conversation) error {
		results := chatgpt.SearchConversation(conv, query, opts)
		for _, r := range results {
			if err := rend.Render(r); err != nil {
				return err
			}
			emitted++
			if c.limit > 0 && emitted >= c.limit {
				return limitErr{}
			}
		}
		return nil
	})
	if err != nil {
		if _, ok := err.(limitErr); ok {
			return nil
		}
		return fatalf(1, "%v", err)
	}
	return nil
}

type limitErr struct{}

func (limitErr) Error() string { return "limit reached" }
