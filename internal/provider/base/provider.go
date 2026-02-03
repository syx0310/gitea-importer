package base

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Type identifies the upstream platform.
type Type string

const (
	TypeGitHub Type = "github"
	TypeGitLab Type = "gitlab"
	TypeGitea  Type = "gitea"
)

// Repository represents a repository discovered from a source provider.
type Repository struct {
	ID          string
	Owner       string
	OwnerType   OwnerType
	Name        string
	URL         string
	CloneURL    string
	Description string
	Private     bool
}

// ScanRequest captures parameters for discovering migration targets.
type ScanRequest struct {
	Scope        Scope
	Reference    string
	IncludeGlobs []string
	ExcludeGlobs []string
}

// Scanner enumerates repositories that should be imported.
type Scanner interface {
	Scan(ctx context.Context, req ScanRequest) ([]Repository, error)
}

// ImportRequest holds data required to import a single repository.
type ImportRequest struct {
	PlanID              string
	TargetRepo          Repository
	Source              ProviderRef
	SourceCloneURL      string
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
}

// Importer is capable of moving repositories into the target system.
type Importer interface {
	Import(ctx context.Context, req ImportRequest) error
}

// Provider is the common interface implemented by all source providers.
type Provider interface {
	Type() Type
	Reference() ProviderRef
	Scanner
	Importer
}

type ProviderRef struct {
	Type Type   `json:"type"`
	URL  string `json:"url"`
	Auth string `json:"auth"`
}

// ParseType converts a string into a provider Type, supporting case-insensitive values.
func ParseType(value string) (Type, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(TypeGitHub):
		return TypeGitHub, nil
	case string(TypeGitLab):
		return TypeGitLab, nil
	case string(TypeGitea):
		return TypeGitea, nil
	default:
		return "", fmt.Errorf("unknown provider type %q", value)
	}
}
