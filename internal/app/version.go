package app

import (
	"fmt"

	"github.com/urfave/cli/v3"
)

var Version = "dev"

func buildVersionCommand() *cli.Command {
	return &cli.Command{
		Name:  "version",
		Usage: "Print the version number of gitea-importer",
		Action: func(c *cli.Context) error {
			fmt.Printf("gitea-importer version %s\n", Version)
			return nil
		},
	}
}
