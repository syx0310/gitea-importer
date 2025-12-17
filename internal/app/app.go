package app

import (
	"fmt"
	"os"
	"strings"

	"gitea.com/gitea/importer/internal/provider/base"

	"github.com/urfave/cli/v3"
)

// Run constructs and executes the CLI application.
func Run(args []string) error {
	app := &cli.App{
		Name:  "gitea-importer",
		Usage: "Migrate repositories and organizations into Gitea",
		Commands: []*cli.Command{
			buildScanCommand(),
			buildRunCommand(),
			buildVersionCommand(),
		},
	}

	return app.Run(args)
}

func init() {
	cli.ErrWriter = os.Stderr
}

func commonProviderFlags(prefix string, requireID bool, requireAuth bool) []cli.Flag {
	title := titleCase(prefix)
	return []cli.Flag{
		&cli.StringFlag{Name: prefix + "-type", Value: defaultTypeValue(prefix), Usage: fmt.Sprintf("%s provider type (github, gitlab, gitea)", title)},
		&cli.StringFlag{Name: prefix + "-url", Usage: fmt.Sprintf("%s API base URL", title)},
		&cli.StringFlag{Name: prefix + "-auth", Usage: fmt.Sprintf("%s authentication URI (e.g. pat://TOKEN)", title)},
	}
}

func defaultTypeValue(prefix string) string {
	if prefix == "target" {
		return string(base.TypeGitea)
	}
	return string(base.TypeGitHub)
}

func titleCase(value string) string {
	if value == "" {
		return value
	}
	if len(value) == 1 {
		return strings.ToUpper(value)
	}
	return strings.ToUpper(value[:1]) + value[1:]
}
