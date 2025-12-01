package task

import (
	"context"
	"fmt"

	"gitea.com/gitea/importer/internal/provider"
	"gitea.com/gitea/importer/internal/provider/base"
)

// ScanOptions configures a scan run.
type ScanOptions struct {
	Type      string
	URL       string
	Auth      string
	Scope     base.Scope
	Reference string
	PlanPath  string
}

func (opts ScanOptions) GetProvider() (base.Provider, error) {
	tp, err := base.ParseType(opts.Type)
	if err != nil {
		return nil, fmt.Errorf("parse provider type: %w", err)
	}
	return provider.New(tp, opts.URL, opts.Auth)
}

// Scan enumerates repositories on the source provider and persists a plan file.
func Scan(ctx context.Context, opts ScanOptions) (*Plan, error) {
	src, err := opts.GetProvider()
	if err != nil {
		return nil, fmt.Errorf("initialize source provider: %w", err)
	}

	if !opts.Scope.Valid() {
		return nil, fmt.Errorf("invalid scope %q", opts.Scope)
	}

	repos, err := src.Scan(ctx, base.ScanRequest{
		Scope:     opts.Scope,
		Reference: opts.Reference,
	})
	if err != nil {
		return nil, fmt.Errorf("scan repositories: %w", err)
	}

	plan := NewSourcePlan(opts.Scope, src.Reference())
	for _, repo := range repos {
		plan.AddRepository(repo)
	}

	path := opts.PlanPath
	if path != "" {
		if err := plan.Save(ctx, path); err != nil {
			return nil, err
		}
	}

	return plan, nil
}
