package cli

import (
	"fmt"
	"os"

	"github.com/tamnd/chatgpt-cli/pkg/render"
)

// outputFlags holds the shared output format flags present on every command.
type outputFlags struct {
	format   string
	fields   []string
	noHeader bool
	tmpl     string
}

// renderer builds a render.Renderer from the output flags.
func (o *outputFlags) renderer(defaultFormat string) *render.Renderer {
	f := render.Format(o.format)
	if f == "" {
		f = render.Format(defaultFormat)
	}
	if !f.Valid() {
		f = render.Format(defaultFormat)
	}
	return render.New(os.Stdout, f, o.fields, o.noHeader, o.tmpl)
}

// exitErr prints msg to stderr and returns the given exit code as an error.
type exitErr struct {
	code int
	msg  string
}

func (e *exitErr) Error() string { return e.msg }

func fatalf(code int, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(os.Stderr, "chatgpt:", msg)
	return &exitErr{code: code, msg: msg}
}
