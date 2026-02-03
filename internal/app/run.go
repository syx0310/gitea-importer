package app

import (
	"fmt"
	"strings"
	"time"

	"gitea.com/gitea/importer/internal/task"

	"github.com/urfave/cli/v3"
)

func buildRunOptions(c *cli.Context) (*task.RunOptions, error) {
	scanOpts, err := buildScanOptions(c)
	if err != nil {
		return nil, err
	}

	mirrorInterval := c.String("target-mirror-interval")
	if mirrorInterval != "" && !c.Bool("target-mirror") {
		return nil, cli.Exit("--target-mirror-interval requires --target-mirror", 1)
	}

	mirrorWait := c.Bool("target-mirror-wait")
	if mirrorWait && !c.Bool("target-mirror") {
		return nil, cli.Exit("--target-mirror-wait requires --target-mirror", 1)
	}
	if !mirrorWait && (c.IsSet("target-mirror-wait-timeout") || c.IsSet("target-mirror-wait-poll")) {
		return nil, cli.Exit("--target-mirror-wait-timeout/--target-mirror-wait-poll require --target-mirror-wait", 1)
	}

	mirrorWaitTimeout := c.Duration("target-mirror-wait-timeout")
	mirrorWaitPoll := c.Duration("target-mirror-wait-poll")
	if mirrorWait {
		if mirrorWaitTimeout <= 0 {
			return nil, cli.Exit("--target-mirror-wait-timeout must be greater than 0", 1)
		}
		if mirrorWaitPoll <= 0 {
			return nil, cli.Exit("--target-mirror-wait-poll must be greater than 0", 1)
		}
		if mirrorWaitPoll > mirrorWaitTimeout {
			return nil, cli.Exit("--target-mirror-wait-poll must be <= --target-mirror-wait-timeout", 1)
		}
	}

	opts := &task.RunOptions{
		ScanOptions:         *scanOpts,
		TargetType:          c.String("target-type"),
		TargetURL:           c.String("target-url"),
		TargetAuth:          c.String("target-auth"),
		TargetReference:     c.String("target-owners"),
		Mirror:              c.Bool("target-mirror"),
		MirrorInterval:      mirrorInterval,
		MirrorWait:          mirrorWait,
		MirrorWaitTimeout:   mirrorWaitTimeout,
		MirrorWaitPoll:      mirrorWaitPoll,
		MigrateWiki:         true,
		MigrateIssues:       true,
		MigrateLabels:       true,
		MigratePullRequests: true,
		MigrateMilestones:   true,
		MigrateReleases:     true,
		MigrateLFS:          true,
	}

	noMig := strings.TrimSpace(c.String("no-mig"))
	if noMig != "" {
		for _, item := range strings.Split(noMig, ",") {
			switch strings.ToLower(strings.TrimSpace(item)) {
			case "":
				continue
			case "all":
				opts.MigrateWiki = false
				opts.MigrateIssues = false
				opts.MigrateLabels = false
				opts.MigratePullRequests = false
				opts.MigrateMilestones = false
				opts.MigrateReleases = false
				opts.MigrateLFS = false
			case "wiki":
				opts.MigrateWiki = false
			case "issues":
				opts.MigrateIssues = false
			case "labels":
				opts.MigrateLabels = false
			case "pulls", "prs", "pr", "pull_requests", "pullrequests":
				opts.MigratePullRequests = false
			case "milestones", "milestone":
				opts.MigrateMilestones = false
			case "releases":
				opts.MigrateReleases = false
			case "lfs":
				opts.MigrateLFS = false
			default:
				return nil, cli.Exit(fmt.Sprintf("unknown --no-mig item %q", item), 1)
			}
		}
	}

	if opts.Mirror && (opts.MigrateWiki || opts.MigrateIssues || opts.MigrateLabels || opts.MigratePullRequests || opts.MigrateMilestones || opts.MigrateReleases || opts.MigrateLFS) {
		return nil, cli.Exit("--target-mirror is git-only; use --no-mig all or disable --target-mirror", 1)
	}

	return opts, nil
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
		&cli.BoolFlag{Name: "target-mirror", Usage: "Create repositories as pull mirrors (keep syncing from the source)"},
		&cli.StringFlag{Name: "target-mirror-interval", Usage: "Mirror sync interval (e.g. 8h, 30m). Requires --target-mirror"},
		&cli.BoolFlag{Name: "target-mirror-wait", Usage: "Trigger a mirror sync and wait for the first mirror update"},
		&cli.DurationFlag{Name: "target-mirror-wait-timeout", Value: 5 * time.Minute, Usage: "Timeout for --target-mirror-wait (e.g. 5m, 30s). Requires --target-mirror-wait"},
		&cli.DurationFlag{Name: "target-mirror-wait-poll", Value: 2 * time.Second, Usage: "Polling interval for --target-mirror-wait. Requires --target-mirror-wait"},
		&cli.StringFlag{Name: "no-mig", Usage: "Comma-separated list of contents to skip migrating (all,wiki,issues,labels,pulls,milestones,releases,lfs)"},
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
