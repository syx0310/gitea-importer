package app

import (
	"fmt"

	"gitea.com/gitea/importer/internal/task"

	"github.com/urfave/cli/v3"
)

func buildRunOptions(c *cli.Context) (*task.RunOptions, error) {
	scanOpts, err := buildScanOptions(c)
	if err != nil {
		return nil, err
	}

	return &task.RunOptions{
		ScanOptions:     *scanOpts,
		TargetType:      c.String("target-type"),
		TargetURL:       c.String("target-url"),
		TargetAuth:      c.String("target-auth"),
		TargetReference: c.String("target-owners"),
	}, nil
}

func buildRunCommand() *cli.Command {
	flags := append([]cli.Flag{}, commonProviderFlags("source", false, false)...)
	flags = append(flags, commonProviderFlags("target", false, true)...)
	flags = append(flags, []cli.Flag{
		&cli.StringFlag{Name: "plan", Usage: "Path to an existing plan file"},
		&cli.StringFlag{Name: "source-repos", Usage: "Comma-separated list of repository full names (owner/name) to scan"},
		&cli.StringFlag{Name: "source-owners", Usage: "Comma-separated list of organizations or users to scan"},
		&cli.BoolFlag{Name: "instance", Usage: "Scan the entire instance"},
		&cli.StringFlag{Name: "target-repos", Usage: "Target repositories on destination"},
		&cli.StringFlag{Name: "target-owners", Usage: "Target owner or organization on destination"},
		&cli.BoolFlag{Name: "resume", Usage: "Resume from last completed item"},
	}...)

	return &cli.Command{
		Name:  "run",
		Usage: "Execute scan and migration or replay an existing plan",
		Flags: flags,
		Action: func(c *cli.Context) error {
			opts, err := buildRunOptions(c)
			if err != nil {
				return err
			}

			plan, err := task.Run(c.Context, *opts)
			if err != nil {
				return err
			}

			printPlan(plan)

			fmt.Println("Migration completed successfully.")
			return nil
		},
	}
}
