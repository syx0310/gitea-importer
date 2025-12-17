package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"gitea.com/gitea/importer/internal/provider/base"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

const defaultGitLabBase = "https://gitlab.com"

// Provider implements repository discovery for GitLab.
type Provider struct {
	baseURL string
	token   string
	client  *gitlab.Client
}

var _ base.Provider = (*Provider)(nil)

// New constructs a GitLab provider backed by the official go-gitlab SDK.
func New(baseURL, auth string) (*Provider, error) {
	token := parseToken(auth)
	url := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if url == "" {
		url = defaultGitLabBase
	}

	client, err := gitlab.NewClient(token, gitlab.WithBaseURL(ensureAPIURL(url)))
	if err != nil {
		return nil, fmt.Errorf("create gitlab client: %w", err)
	}

	return &Provider{baseURL: url, token: token, client: client}, nil
}

// Type returns the provider type.
func (p *Provider) Type() base.Type {
	return base.TypeGitLab
}

// Reference returns the provider reference including type, URL, and token.
func (p *Provider) Reference() base.ProviderRef {
	return base.ProviderRef{
		Type: base.TypeGitLab,
		URL:  p.baseURL,
		Auth: p.token,
	}
}

// Scan discovers repositories for the requested scope.
func (p *Provider) Scan(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	switch req.Scope {
	case base.ScopeRepo:
		return p.scanRepo(ctx, req)
	case base.ScopeOwner:
		return p.scanOwner(ctx, req)
	case base.ScopeInstance:
		return p.scanInstance(ctx, req)
	default:
		return nil, fmt.Errorf("unsupported scope %q", req.Scope)
	}
}

// Import is not supported for GitLab since it acts as a source provider.
func (p *Provider) Import(ctx context.Context, req base.ImportRequest) error {
	return errors.New("gitlab provider cannot migrate into gitea; configure a gitea target provider")
}

func (p *Provider) scanRepo(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	var repos []base.Repository
	for _, ref := range strings.Split(req.Reference, ",") {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			continue
		}
		project, _, err := p.client.Projects.GetProject(ref, nil, gitlab.WithContext(ctx))
		if err != nil {
			return nil, fmt.Errorf("get project %q: %w", ref, err)
		}
		repos = append(repos, convertProject(project))
	}

	return repos, nil
}

func (p *Provider) scanOwner(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	var allRepos []base.Repository
	for _, owner := range strings.Split(req.Reference, ",") {
		owner = strings.TrimSpace(owner)
		if owner == "" {
			continue
		}

		repos, err := p.listGroupProjects(ctx, owner)
		if err == nil {
			allRepos = append(allRepos, repos...)
			continue
		}
		if !isNotFound(err) {
			return nil, err
		}

		repos, err = p.listUserProjects(ctx, owner)
		if err != nil {
			return nil, err
		}
		allRepos = append(allRepos, repos...)
	}

	return allRepos, nil
}

func (p *Provider) scanInstance(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	opt := &gitlab.ListProjectsOptions{
		ListOptions: gitlab.ListOptions{PerPage: 100, Page: 1},
		Membership:  gitlab.Ptr(true),
	}

	var repos []base.Repository
	for {
		projects, resp, err := p.client.Projects.ListProjects(opt, gitlab.WithContext(ctx))
		if err != nil {
			return nil, fmt.Errorf("list instance projects: %w", err)
		}
		for _, project := range projects {
			repos = append(repos, convertProject(project))
		}
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	return repos, nil
}

func (p *Provider) listGroupProjects(ctx context.Context, groupRef string) ([]base.Repository, error) {
	group, _, err := p.client.Groups.GetGroup(groupRef, nil, gitlab.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("get group %q: %w", groupRef, err)
	}

	opt := &gitlab.ListGroupProjectsOptions{
		ListOptions:      gitlab.ListOptions{PerPage: 100, Page: 1},
		IncludeSubGroups: gitlab.Ptr(true),
		WithShared:       gitlab.Ptr(true),
	}

	var repos []base.Repository
	for {
		projects, resp, err := p.client.Groups.ListGroupProjects(group.ID, opt, gitlab.WithContext(ctx))
		if err != nil {
			return nil, fmt.Errorf("list group %q projects: %w", groupRef, err)
		}
		for _, project := range projects {
			repos = append(repos, convertProject(project))
		}
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	return repos, nil
}

func (p *Provider) listUserProjects(ctx context.Context, username string) ([]base.Repository, error) {
	user, err := p.lookupUser(ctx, username)
	if err != nil {
		return nil, err
	}

	opt := &gitlab.ListProjectsOptions{
		ListOptions: gitlab.ListOptions{PerPage: 100, Page: 1},
	}

	var repos []base.Repository
	for {
		projects, resp, err := p.client.Projects.ListUserProjects(user.ID, opt, gitlab.WithContext(ctx))
		if err != nil {
			return nil, fmt.Errorf("list user %q projects: %w", username, err)
		}
		for _, project := range projects {
			repos = append(repos, convertProject(project))
		}
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	return repos, nil
}

func (p *Provider) lookupUser(ctx context.Context, username string) (*gitlab.User, error) {
	opt := &gitlab.ListUsersOptions{Username: gitlab.Ptr(username)}
	users, _, err := p.client.Users.ListUsers(opt, gitlab.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("find user %q: %w", username, err)
	}
	for _, user := range users {
		if strings.EqualFold(user.Username, username) {
			return user, nil
		}
	}
	if len(users) > 0 {
		return users[0], nil
	}
	return nil, fmt.Errorf("user %q not found", username)
}

func convertProject(project *gitlab.Project) base.Repository {
	owner, ownerType := ownerFromProject(project)
	private := project.Visibility == gitlab.PrivateVisibility || project.Visibility == gitlab.InternalVisibility

	return base.Repository{
		ID:          fmt.Sprintf("%d", project.ID),
		Owner:       owner,
		OwnerType:   ownerType,
		Name:        project.Path,
		URL:         project.WebURL,
		CloneURL:    project.HTTPURLToRepo,
		Description: project.Description,
		Private:     private,
	}
}

func ownerFromProject(project *gitlab.Project) (string, base.OwnerType) {
	if project == nil {
		return "", base.OwnerTypeOrg
	}

	if project.Namespace != nil {
		kind := strings.ToLower(project.Namespace.Kind)
		ownerType := base.OwnerTypeOrg
		if kind == "user" {
			ownerType = base.OwnerTypeUser
		}
		if ownerType == base.OwnerTypeOrg {
			if project.Namespace.FullPath != "" {
				parts := strings.Split(project.Namespace.FullPath, "/")
				for _, part := range parts {
					part = strings.TrimSpace(part)
					if part != "" {
						return part, ownerType
					}
				}
			}
			if project.Namespace.Path != "" {
				return project.Namespace.Path, ownerType
			}
		} else {
			if project.Namespace.FullPath != "" {
				return project.Namespace.FullPath, ownerType
			}
			if project.Namespace.Path != "" {
				return project.Namespace.Path, ownerType
			}
		}
	}

	if project.Owner != nil && project.Owner.Username != "" {
		return project.Owner.Username, base.OwnerTypeUser
	}

	return "", base.OwnerTypeUser
}

func ensureAPIURL(baseURL string) string {
	trimmed := strings.TrimRight(baseURL, "/")
	if strings.HasSuffix(strings.ToLower(trimmed), "/api/v4") {
		return trimmed
	}
	return trimmed + "/api/v4"
}

func parseToken(auth string) string {
	if auth == "" {
		return ""
	}
	const prefix = "pat://"
	if strings.HasPrefix(strings.ToLower(auth), prefix) {
		return auth[len(prefix):]
	}
	return auth
}

func isNotFound(err error) bool {
	var respErr *gitlab.ErrorResponse
	if errors.As(err, &respErr) && respErr.Response != nil {
		return respErr.Response.StatusCode == http.StatusNotFound
	}
	return false
}
