package chatgpt

import (
	"net/url"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// Domain is the chatgpt kit domain. It registers the binary identity so
// the kit version command and help text work correctly. The actual commands
// (export, search, stats) are added as raw cobra commands in cli/root.go
// because they operate on local files, not HTTP resources.
func init() { kit.Register(Domain{}) }

// Domain is the chatgpt driver.
type Domain struct{}

// Info describes the identity used for the binary's help and version output.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "chatgpt",
		Hosts:  []string{"chatgpt.com"},
		Identity: kit.Identity{
			Binary: "chatgpt",
			Short:  "Parse your ChatGPT conversation export from the terminal",
			Long: `Parse your ChatGPT conversation export from the terminal.

Export your data from chatgpt.com (Settings -> Data Controls -> Export Data),
then use these commands to explore your conversation history locally.

No network access is needed. All commands read local ZIP or JSON files.`,
			Site: "chatgpt.com",
			Repo: "https://github.com/tamnd/chatgpt-cli",
		},
	}
}

// Register installs a minimal placeholder op so kit does not complain about
// an empty domain. The real commands are plain cobra subcommands added in
// cli/root.go via app.AddCommand.
func (Domain) Register(app *kit.App) {}

// Classify turns a chatgpt.com URL into a (type, id) pair.
func (Domain) Classify(input string) (uriType, id string, err error) {
	id = refPath(input)
	if id == "" {
		return "", "", errs.Usage("unrecognized chatgpt reference: %q", input)
	}
	return "page", id, nil
}

// Locate returns the URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	if uriType != "page" {
		return "", errs.Usage("chatgpt has no resource type %q", uriType)
	}
	return "https://chatgpt.com/" + strings.Trim(id, "/"), nil
}

func refPath(input string) string {
	input = strings.TrimSpace(input)
	if u, err := url.Parse(input); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		return strings.Trim(u.Path, "/")
	}
	return strings.Trim(input, "/")
}
