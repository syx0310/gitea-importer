package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gitea.com/gitea/importer/internal/provider"
	"gitea.com/gitea/importer/internal/provider/base"
)

// RunOptions configures the combined scan + migrate execution.
type RunOptions struct {
	ScanOptions
	TargetType          string
	TargetURL           string
	TargetAuth          string
	TargetReference     string
	Mirror              bool
	MirrorInterval      string
	MirrorWait          bool
	MirrorWaitTimeout   time.Duration
	MirrorWaitPoll      time.Duration
	MigrateWiki         bool
	MigrateIssues       bool
	MigrateLabels       bool
	MigratePullRequests bool
	MigrateMilestones   bool
	MigrateReleases     bool
	MigrateLFS          bool
	Resume              bool
}

func (opts RunOptions) GetTargetProvider() (base.Provider, error) {
	tp, err := base.ParseType(opts.TargetType)
	if err != nil {
		return nil, fmt.Errorf("parse destination provider type: %w", err)
	}
	return provider.New(tp, opts.TargetURL, opts.TargetAuth)
}

// Run executes a previously generated plan.
func Run(ctx context.Context, opts RunOptions) (*Plan, error) {
	var plan *Plan
	var err error
	if opts.PlanPath == "" {
		plan, err = Scan(ctx, opts.ScanOptions)
		if err != nil {
			return nil, err
		}
	} else {
		plan, err = LoadPlan(ctx, opts.PlanPath)
		if err != nil {
			return nil, err
		}
	}
	source, err := opts.GetProvider()
	if err != nil {
		return nil, fmt.Errorf("initialize source provider: %w", err)
	}
	target, err := opts.GetTargetProvider()
	if err != nil {
		return nil, fmt.Errorf("initialize destination provider: %w", err)
	}

	/*if plan.Path() == "" {
		plan.SetPath(opts.PlanPath)
	}*/
	var orgName string
	ownersMapping := make(map[string]string)
	if opts.TargetReference != "" {
		switch plan.Scope {
		case base.ScopeRepo:
			orgName = opts.TargetReference
		case base.ScopeOwner:
			sourceOwners := strings.Split(opts.Reference, ",")
			targetOwners := strings.Split(opts.TargetReference, ",")
			if len(sourceOwners) != len(targetOwners) {
				return nil, fmt.Errorf("number of source and target organizations must match")
			}
			for i := 0; i < len(sourceOwners); i++ {
				ownersMapping[sourceOwners[i]] = targetOwners[i]
			}
		}
	}

	for _, item := range plan.Items {
		if opts.Resume && item.Status == StatusCompleted {
			continue
		}

		/*plan.UpdateItemStatus(item.ID, StatusRunning, nil)
		if err := plan.Save(ctx, plan.Path()); err != nil {
			return nil, err
		}*/

		var owner string
		if orgName != "" {
			owner = orgName
		} else if mappedOwner, ok := ownersMapping[item.Owner]; ok {
			owner = mappedOwner
		} else {
			owner = item.Owner
		}

		targetRepo := base.Repository{
			ID:          item.ID,
			Owner:       owner,
			OwnerType:   item.OwnerType,
			Name:        item.Name,
			URL:         item.URL,
			CloneURL:    item.CloneURL,
			Description: item.Description,
			Private:     item.Private,
		}

		req := base.ImportRequest{
			PlanID:              plan.Path(),
			TargetRepo:          targetRepo,
			Source:              source.Reference(),
			SourceCloneURL:      item.CloneURL,
			Mirror:              opts.Mirror,
			MirrorInterval:      opts.MirrorInterval,
			MirrorWait:          opts.MirrorWait,
			MirrorWaitTimeout:   opts.MirrorWaitTimeout,
			MirrorWaitPoll:      opts.MirrorWaitPoll,
			MigrateWiki:         opts.MigrateWiki,
			MigrateIssues:       opts.MigrateIssues,
			MigrateLabels:       opts.MigrateLabels,
			MigratePullRequests: opts.MigratePullRequests,
			MigrateMilestones:   opts.MigrateMilestones,
			MigrateReleases:     opts.MigrateReleases,
			MigrateLFS:          opts.MigrateLFS,
		}

		if err := target.Import(ctx, req); err != nil {
			//plan.UpdateItemStatus(item.ID, StatusFailed, err)
			//_ = plan.Save(ctx, plan.Path())
			return nil, fmt.Errorf("import %s/%s: %w", item.Owner, item.Name, err)
		}

		/*plan.UpdateItemStatus(item.ID, StatusCompleted, nil)
		if err := plan.Save(ctx, plan.Path()); err != nil {
			return nil, err
		}*/
	}

	return plan, nil
}
