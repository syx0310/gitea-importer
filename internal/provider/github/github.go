package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"gitea.com/gitea/importer/internal/provider/base"
	github "github.com/google/go-github/v63/github"
)

const defaultGitHubAPI = "https://api.github.com"

// Provider implements repository discovery for GitHub.
type Provider struct {
	baseURL string
	token   string
	client  *github.Client
}

var _ base.Provider = (*Provider)(nil)

// New constructs a GitHub provider backed by the go-github SDK.
func New(baseURL string, auth string) (*Provider, error) {
	token := parseToken(auth)
	apiBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if apiBase == "" || apiBase == "https://github.com" {
		apiBase = defaultGitHubAPI
	}

	client := github.NewClient(nil)

	// Configure enterprise URLs when a custom base is provided.
	if !isDefaultAPI(apiBase) {
		upload := deriveUploadURL(apiBase)
		enterpriseClient, err := client.WithEnterpriseURLs(apiBase, upload)
		if err != nil {
			return nil, fmt.Errorf("configure enterprise client: %w", err)
		}
		client = enterpriseClient
	}

	if token != "" {
		client = client.WithAuthToken(token)
	}

	return &Provider{
		baseURL: apiBase,
		token:   token,
		client:  client,
	}, nil
}

// Type returns the provider type.
func (p *Provider) Type() base.Type {
	return base.TypeGitHub
}

// Reference returns the provider reference including type, URL, and token.
func (p *Provider) Reference() base.ProviderRef {
	return base.ProviderRef{
		Type: base.TypeGitHub,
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

// Import is not supported for GitHub since it acts as a source provider.
func (p *Provider) Import(ctx context.Context, req base.ImportRequest) error {
	return errors.New("github provider cannot migrate into gitea; configure a gitea target provider")
}

func convertRepo(ownerType base.OwnerType, ghRepo *github.Repository) base.Repository {
	return base.Repository{
		ID:          fmt.Sprintf("%d", ghRepo.GetID()),
		Owner:       ownerLogin(ghRepo),
		OwnerType:   ownerType,
		Name:        ghRepo.GetName(),
		URL:         ghRepo.GetHTMLURL(),
		CloneURL:    ghRepo.GetCloneURL(),
		Description: ghRepo.GetDescription(),
		Private:     ghRepo.GetPrivate(),
	}
}

func (p *Provider) scanRepo(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	var returnedRepos []base.Repository
	for _, repo := range strings.Split(req.Reference, ",") {
		repo = strings.TrimSpace(repo)
		if repo == "" {
			continue
		}
		owner, repoName, err := splitFullName(repo)
		if err != nil {
			return nil, err
		}

		ghRepo, _, err := p.client.Repositories.Get(ctx, owner, repoName)
		if err != nil {
			if respErr, ok := err.(*github.ErrorResponse); ok && respErr.Response != nil && respErr.Response.StatusCode == http.StatusNotFound {
				return nil, fmt.Errorf("repository %s/%s not found", owner, repo)
			}
			return nil, fmt.Errorf("query repository: %w", err)
		}
		tp := ghRepo.Owner.GetType()
		var ownerType base.OwnerType
		switch tp {
		case "Organization":
			ownerType = base.OwnerTypeOrg
		case "User":
			ownerType = base.OwnerTypeUser
		default:
			return nil, fmt.Errorf("unknown owner type %q for repository %s/%s", tp, owner, repo)
		}
		returnedRepos = append(returnedRepos, convertRepo(ownerType, ghRepo))
	}

	return returnedRepos, nil
}

func (p *Provider) scanOwner(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	owners := strings.Split(req.Reference, ",")
	if len(owners) < 1 {
		return nil, errors.New("no organization or user specified for scanning")
	}

	orgOpt := &github.RepositoryListByOrgOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}
	userOpt := &github.RepositoryListByUserOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}

	var allRepos []base.Repository
	for _, owner := range owners {
		var ownerType base.OwnerType
		_, resp, err := p.client.Organizations.Get(ctx, owner)
		if err != nil {
			if resp.StatusCode != 404 {
				return nil, fmt.Errorf("get organization %q: %w", owner, err)
			}
			_, resp, err := p.client.Users.Get(ctx, owner)
			if err != nil {
				if resp.StatusCode != 404 {
					return nil, fmt.Errorf("get user %q: %w", owner, err)
				}
				return nil, fmt.Errorf("organization or user %q not found", owner)
			}
			ownerType = base.OwnerTypeUser
		} else {
			ownerType = base.OwnerTypeOrg
		}

		for {
			var ghRepos []*github.Repository
			var resp *github.Response
			var err error
			if ownerType == base.OwnerTypeUser {
				ghRepos, resp, err = p.client.Repositories.ListByUser(ctx, owner, userOpt)
				if err != nil {
					return nil, fmt.Errorf("list user repositories: %w", err)
				}
			} else {
				ghRepos, resp, err = p.client.Repositories.ListByOrg(ctx, owner, orgOpt)
				if err != nil {
					return nil, fmt.Errorf("list organization repositories: %w", err)
				}
			}

			for _, ghRepo := range ghRepos {
				allRepos = append(allRepos, convertRepo(ownerType, ghRepo))
			}

			if resp.NextPage == 0 {
				break
			}
			if ownerType == base.OwnerTypeUser {
				userOpt.Page = resp.NextPage
			} else {
				orgOpt.Page = resp.NextPage
			}
		}
	}

	return allRepos, nil
}

func (p *Provider) scanInstance(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	opt := &github.RepositoryListAllOptions{
		Since: 0,
	}

	var allRepos []base.Repository
	for {
		ghRepos, _, err := p.client.Repositories.ListAll(ctx, opt)
		if err != nil {
			return nil, fmt.Errorf("list instance repositories: %w", err)
		}

		for _, ghRepo := range ghRepos {
			tp := ghRepo.Owner.GetType()
			var ownerType base.OwnerType
			switch tp {
			case "Organization":
				ownerType = base.OwnerTypeOrg
			case "User":
				ownerType = base.OwnerTypeUser
			default:
				return nil, fmt.Errorf("unknown owner type %q for repository %s/%s", tp, *ghRepo.Owner.Login, *ghRepo.Name)
			}
			allRepos = append(allRepos, convertRepo(ownerType, ghRepo))
			if ghRepo.GetID() > opt.Since {
				opt.Since = ghRepo.GetID()
			}
		}

		if len(ghRepos) == 0 {
			break
		}
	}

	return allRepos, nil
}

func parseToken(auth string) string {
	if auth == "" {
		return ""
	}
	const patPrefix = "pat://"
	if strings.HasPrefix(strings.ToLower(auth), patPrefix) {
		return auth[len(patPrefix):]
	}
	return auth
}

func splitFullName(value string) (string, string, error) {
	parts := strings.Split(value, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("expected reference in owner/name format, got %q", value)
	}
	owner := strings.TrimSpace(parts[0])
	repo := strings.TrimSpace(parts[1])
	if owner == "" || repo == "" {
		return "", "", fmt.Errorf("invalid owner or repository in reference %q", value)
	}
	return owner, repo, nil
}

func isDefaultAPI(apiBase string) bool {
	return strings.EqualFold(strings.TrimRight(apiBase, "/"), defaultGitHubAPI)
}

func deriveUploadURL(apiBase string) string {
	if apiBase == "" {
		return apiBase
	}
	trimmed := strings.TrimRight(apiBase, "/")
	if strings.Contains(trimmed, "/api/v3") {
		return strings.Replace(trimmed, "/api/v3", "/api/uploads", 1)
	}
	return trimmed
}

func ownerLogin(repo *github.Repository) string {
	if repo == nil || repo.Owner == nil {
		return ""
	}
	return repo.Owner.GetLogin()
}
