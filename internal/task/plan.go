package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"gitea.com/gitea/importer/internal/provider/base"
)

const (
	planFileMode = 0o600
	planDirMode  = 0o700
)

// ItemStatus represents the execution status of a plan item.
type ItemStatus string

const (
	StatusPending   ItemStatus = "pending"
	StatusRunning   ItemStatus = "running"
	StatusCompleted ItemStatus = "completed"
	StatusFailed    ItemStatus = "failed"
)

// Plan represents a persisted migration plan.
type Plan struct {
	Version   int        `json:"version"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Scope     base.Scope `json:"scope"`

	Source base.ProviderRef `json:"source"`
	Target base.ProviderRef `json:"target"`

	Items []PlanItem `json:"items"`

	Metadata map[string]any `json:"metadata,omitempty"`

	path string
}

// PlanItem is a unit of work executed during migration.
type PlanItem struct {
	ID          string         `json:"id"`
	Owner       string         `json:"owner"`
	OwnerType   base.OwnerType `json:"owner_type,omitempty"`
	Name        string         `json:"name"`
	URL         string         `json:"url,omitempty"`
	CloneURL    string         `json:"clone_url,omitempty"`
	Description string         `json:"description,omitempty"`
	Private     bool           `json:"private"`
	Status      ItemStatus     `json:"status"`
	Attempts    int            `json:"attempts"`
	LastError   string         `json:"last_error,omitempty"`
	StartedAt   time.Time      `json:"started_at,omitempty"`
	FinishedAt  time.Time      `json:"finished_at,omitempty"`
}

func NewSourcePlan(scope base.Scope, source base.ProviderRef) *Plan {
	return NewPlan(scope, source, base.ProviderRef{})
}

// NewPlan constructs a new plan with the provided scope and provider references.
func NewPlan(scope base.Scope, source base.ProviderRef, target base.ProviderRef) *Plan {
	now := time.Now().UTC()
	return &Plan{
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
		Scope:     scope,
		Source:    source,
		Target:    target,
		Items:     []PlanItem{},
		Metadata:  map[string]any{},
	}
}

// AddRepository appends a new repository item to the plan.
func (p *Plan) AddRepository(repo base.Repository) {
	item := PlanItem{
		ID:          repo.ID,
		Owner:       repo.Owner,
		OwnerType:   repo.OwnerType,
		Name:        repo.Name,
		URL:         repo.URL,
		CloneURL:    repo.CloneURL,
		Description: repo.Description,
		Private:     repo.Private,
		Status:      StatusPending,
	}

	p.Items = append(p.Items, item)
	p.Touch()
}

// Path returns the on-disk path associated with the plan, if any.
func (p *Plan) Path() string {
	return p.path
}

// SetPath updates the on-disk path metadata.
func (p *Plan) SetPath(path string) {
	p.path = path
}

// Touch refreshes the updated timestamp.
func (p *Plan) Touch() {
	p.UpdatedAt = time.Now().UTC()
}

// Save persists the plan to disk in JSON format.
func (p *Plan) Save(ctx context.Context, path string) error {
	if path == "" {
		return errors.New("plan path is required")
	}

	if deadline, ok := ctx.Deadline(); ok && time.Now().After(deadline) {
		return context.DeadlineExceeded
	}

	if err := os.MkdirAll(filepath.Dir(path), planDirMode); err != nil {
		return fmt.Errorf("create plan directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, planFileMode)
	if err != nil {
		return fmt.Errorf("open plan file: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	p.Touch()
	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		return fmt.Errorf("encode plan: %w", err)
	}

	p.path = path
	return nil
}

// LoadPlan reads a plan from disk.
func LoadPlan(ctx context.Context, path string) (*Plan, error) {
	if path == "" {
		return nil, errors.New("plan path is required")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open plan file: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read plan file: %w", err)
	}

	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, fmt.Errorf("decode plan: %w", err)
	}

	plan.path = path
	return &plan, nil
}

// UpdateItemStatus mutates the status of a single plan item.
func (p *Plan) UpdateItemStatus(id string, status ItemStatus, err error) {
	for idx := range p.Items {
		item := &p.Items[idx]
		if item.ID != id {
			continue
		}

		switch status {
		case StatusRunning:
			item.StartedAt = time.Now().UTC()
			item.FinishedAt = time.Time{}
		case StatusCompleted:
			item.FinishedAt = time.Now().UTC()
			item.LastError = ""
		case StatusFailed:
			item.FinishedAt = time.Now().UTC()
			if err != nil {
				item.LastError = err.Error()
			}
		}

		if status == StatusFailed {
			item.Attempts++
		}

		item.Status = status
		p.Touch()
		return
	}
}
