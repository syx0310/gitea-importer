package app

import (
	"flag"
	"testing"

	"github.com/urfave/cli/v3"
)

func newRunContext(t *testing.T, args ...string) (*cli.Context, error) {
	t.Helper()

	cmd := buildRunCommand()
	set := flag.NewFlagSet("run", flag.ContinueOnError)
	for _, f := range cmd.Flags {
		if err := f.Apply(set); err != nil {
			return nil, err
		}
	}
	if err := set.Parse(args); err != nil {
		return nil, err
	}
	ctx := cli.NewContext(&cli.App{}, set, nil)
	ctx.Command = cmd
	return ctx, nil
}

func TestRunOptions_MirrorRequiresNoMigAll(t *testing.T) {
	ctx, err := newRunContext(t, "--source-repos", "example/repo", "--target-mirror")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := buildRunOptions(ctx); err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestRunOptions_MirrorWithNoMigAllOK(t *testing.T) {
	ctx, err := newRunContext(t, "--source-repos", "example/repo", "--target-mirror", "--no-mig", "all")
	if err != nil {
		t.Fatal(err)
	}

	opts, err := buildRunOptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !opts.Mirror {
		t.Fatalf("expected Mirror=true")
	}
	if opts.MigrateWiki || opts.MigrateIssues || opts.MigrateLabels || opts.MigratePullRequests || opts.MigrateMilestones || opts.MigrateReleases || opts.MigrateLFS {
		t.Fatalf("expected all Migrate* flags to be false with --no-mig all")
	}
}

func TestRunOptions_MirrorWaitRequiresMirror(t *testing.T) {
	ctx, err := newRunContext(t, "--source-repos", "example/repo", "--target-mirror-wait", "--no-mig", "all")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := buildRunOptions(ctx); err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestRunOptions_MirrorWaitTimeoutRequiresMirrorWait(t *testing.T) {
	ctx, err := newRunContext(t, "--source-repos", "example/repo", "--target-mirror", "--no-mig", "all", "--target-mirror-wait-timeout", "1m")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := buildRunOptions(ctx); err == nil {
		t.Fatalf("expected error, got nil")
	}
}
