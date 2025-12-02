package app

import (
	"fmt"

	"github.com/urfave/cli/v3"

	"gitea.com/gitea/importer/internal/provider/base"
	"gitea.com/gitea/importer/internal/task"
)

func buildScanOptions(c *cli.Context) (*task.ScanOptions, error) {
	var scope base.Scope
	var reference string

	switch {
	case c.String("source-repos") != "":
		scope = base.ScopeRepo
		reference = c.String("source-repos")
	case c.String("source-owners") != "":
		scope = base.ScopeOwner
		reference = c.String("source-owners")
	case c.Bool("instance"):
		scope = base.ScopeInstance
	default:
		return nil, cli.Exit("no scope specified", 1)
	}

	return &task.ScanOptions{
		Type:      c.String("source-type"),
		URL:       c.String("source-url"),
		Auth:      c.String("source-auth"),
		Scope:     scope,
		Reference: reference,
		PlanPath:  c.String("plan"),
	}, nil
}

func buildScanCommand() *cli.Command {
	flags := append([]cli.Flag{}, commonProviderFlags("source", true, false)...)
	flags = append(flags, commonProviderFlags("target", true, true)...)
	flags = append(flags, []cli.Flag{
		&cli.StringFlag{Name: "source-repos", Usage: "Comma-separated list of repository full names (owner/name) to scan"},
		&cli.StringFlag{Name: "source-owners", Usage: "Comma-separated list of organizations or users to scan"},
		&cli.BoolFlag{Name: "instance", Usage: "Scan the entire instance"},
		&cli.StringFlag{Name: "plan", Usage: "Path to write the plan file"},
	}...)

	return &cli.Command{
		Name:  "scan",
		Usage: "Generate a migration plan for the specified scope",
		Flags: flags,
		Action: func(c *cli.Context) error {
			opts, err := buildScanOptions(c)
			if err != nil {
				return err
			}

			plan, err := task.Scan(c.Context, *opts)
			if err != nil {
				return err
			}

			printPlan(plan)

			fmt.Printf("Plan written to %s with %d item(s)\n", plan.Path(), len(plan.Items))
			return nil
		},
	}
}

func printPlan(plan *task.Plan) {
	fmt.Printf("Migration Plan:\n")
	fmt.Printf("  Scope: %s\n", plan.Scope)
	fmt.Printf("  Source: %s (type: %s)\n", plan.Source.URL, plan.Source.Type)
	fmt.Printf("  Target: %s (type: %s)\n", plan.Target.URL, plan.Target.Type)
	fmt.Printf("  Items:\n")
	for _, item := range plan.Items {
		fmt.Printf("    - %s/%s (ID: %s)\n", item.Owner, item.Name, item.ID)
	}
}
