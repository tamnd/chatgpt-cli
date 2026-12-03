// Package cli assembles the chatgpt command tree.
package cli

import (
	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/chatgpt-cli/chatgpt"
)

// Build metadata, set via -ldflags at release time.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// NewApp assembles the kit application. The export, search, and stats commands
// are registered as kit escape-hatch commands because they operate on local
// files rather than emitting domain records over HTTP.
func NewApp() *kit.App {
	id := chatgpt.Domain{}.Info().Identity
	id.Version = Version

	app := kit.New(id)
	(chatgpt.Domain{}).Register(app)

	app.AddCommand(newExportCmd())
	app.AddCommand(newSearchCmd())
	app.AddCommand(newStatsCmd())
	app.AddCommand(newVersionCmd())

	return app
}
