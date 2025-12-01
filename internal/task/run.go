package task

import (
	"context"
	"fmt"
	"strings"

	"gitea.com/gitea/importer/internal/provider"
	"gitea.com/gitea/importer/internal/provider/base"
)

// RunOptions configures the combined scan + migrate execution.
type RunOptions struct {
	ScanOptions
	TargetType      string
	TargetURL       string
	TargetAuth      string
	TargetReference string
	Resume          bool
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
	orgsMapping := make(map[string]string)
	if opts.TargetReference != "" {
		switch plan.Scope {
		case base.ScopeRepo:
			orgName = opts.TargetReference
		case base.ScopeOrg:
			sourceOrgs := strings.Split(opts.Reference, ",")
			targetOrgs := strings.Split(opts.TargetReference, ",")
			if len(sourceOrgs) != len(targetOrgs) {
				return nil, fmt.Errorf("number of source and target organizations must match")
			}
			for i := 0; i < len(sourceOrgs); i++ {
				orgsMapping[sourceOrgs[i]] = targetOrgs[i]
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
		} else if mappedOrg, ok := orgsMapping[item.Owner]; ok {
			owner = mappedOrg
		} else {
			owner = item.Owner
		}

		targetRepo := base.Repository{
			ID:          item.ID,
			Owner:       owner,
			Name:        item.Name,
			URL:         item.URL,
			CloneURL:    item.CloneURL,
			Description: item.Description,
			Private:     item.Private,
		}

		req := base.ImportRequest{
			PlanID:         plan.Path(),
			TargetRepo:     targetRepo,
			Source:         source.Reference(),
			SourceCloneURL: item.CloneURL,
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
