package gitea

import (
	"context"
	"errors"
	"fmt"
	"strings"

	giteaSDK "code.gitea.io/sdk/gitea"

	"gitea.com/gitea/importer/internal/provider/base"
)

// Provider implements migration into a Gitea instance using the official SDK.
type Provider struct {
	baseURL string
	token   string
	client  *giteaSDK.Client
}

var _ base.Provider = (*Provider)(nil)

// New constructs a new Gitea provider using token authentication.
func New(baseURL, auth string) (*Provider, error) {
	token := parseToken(auth)
	if token == "" {
		return nil, errors.New("gitea provider requires a token (pat://TOKEN)")
	}

	url := strings.TrimRight(baseURL, "/")
	if url == "" {
		url = "https://gitea.example.com"
	}

	client, err := giteaSDK.NewClient(url, giteaSDK.SetToken(token))
	if err != nil {
		return nil, fmt.Errorf("create gitea client: %w", err)
	}

	return &Provider{baseURL: url, token: token, client: client}, nil
}

// Type returns the provider type.
func (p *Provider) Type() base.Type { return base.TypeGitea }

// Credentials returns the token used for the Gitea API.
func (p *Provider) Reference() base.ProviderRef {
	return base.ProviderRef{
		Type: base.TypeGitea,
		URL:  p.baseURL,
		Auth: p.token,
	}
}

// Scan is not supported for the Gitea target.
func (p *Provider) Scan(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	switch req.Scope {
	case base.ScopeRepo:
		return p.scanRepo(ctx, req)
	case base.ScopeOrg:
		return p.scanOrg(ctx, req)
	case base.ScopeInstance:
		return p.scanInstance(ctx, req)
	default:
		return nil, fmt.Errorf("invalid scope %q for gitea target", req.Scope)
	}
}

func (p *Provider) scanRepo(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	repos := strings.Split(req.Reference, ",")
	if len(repos) < 1 {
		return nil, errors.New("no repository specified for scanning")
	}
	var returnedRepos []base.Repository
	for _, repo := range repos {
		repo = strings.TrimSpace(repo)
		if repo == "" {
			continue
		}
		owner, reponame, ok := strings.Cut(repo, "/")
		if !ok {
			return nil, fmt.Errorf("invalid repository name %q", repo)
		}
		r, _, err := p.client.GetRepo(owner, reponame)
		if err != nil {
			return nil, fmt.Errorf("get repository %q: %w", repo, err)
		}
		returnedRepos = append(returnedRepos, convertRepos([]*giteaSDK.Repository{r})...)
	}
	return returnedRepos, nil
}

func convertRepos(repos []*giteaSDK.Repository) []base.Repository {
	var result []base.Repository
	for _, r := range repos {
		result = append(result, base.Repository{
			ID:          fmt.Sprintf("%d", r.ID),
			Owner:       r.Owner.UserName,
			Name:        r.Name,
			URL:         r.CloneURL,
			CloneURL:    r.CloneURL,
			Description: r.Description,
			Private:     r.Private,
		})
	}
	return result
}

func (p *Provider) scanOrg(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	orgs := strings.Split(req.Reference, ",")
	if len(orgs) < 1 {
		return nil, errors.New("no organization specified for scanning")
	}
	var returnedRepos []base.Repository
	for _, org := range orgs {
		org = strings.TrimSpace(org)
		if org == "" {
			continue
		}

		page := 1
		const pageSize = 100
		for {
			repos, _, err := p.client.ListOrgRepos(org, giteaSDK.ListOrgReposOptions{
				ListOptions: giteaSDK.ListOptions{
					Page:     page,
					PageSize: pageSize,
				},
			})
			if err != nil {
				return nil, fmt.Errorf("list repos for org %q: %w", org, err)
			}
			returnedRepos = append(returnedRepos, convertRepos(repos)...)
			if len(repos) == 0 {
				break
			}
			page++
		}
	}

	return returnedRepos, nil
}

func (p *Provider) scanInstance(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	var returnedRepos []base.Repository
	page := 1
	for {
		repos, _, err := p.client.ListMyRepos(giteaSDK.ListReposOptions{
			ListOptions: giteaSDK.ListOptions{
				Page:     page,
				PageSize: 100,
			},
		})
		if err != nil {
			return nil, fmt.Errorf("list instance repos: %w", err)
		}
		if len(repos) == 0 {
			break
		}
		page++
		returnedRepos = append(returnedRepos, convertRepos(repos)...)
	}

	return returnedRepos, nil
}

// Import uses Gitea's migration API to import a repository.
func (p *Provider) Import(ctx context.Context, req base.ImportRequest) error {
	cloneAddr := req.SourceCloneURL
	if cloneAddr == "" {
		return errors.New("repository clone address is required")
	}

	opt := giteaSDK.MigrateRepoOption{
		RepoName:     req.TargetRepo.Name,
		RepoOwner:    req.TargetRepo.Owner,
		CloneAddr:    cloneAddr,
		Service:      mapService(req.Source.Type),
		Private:      req.TargetRepo.Private,
		Description:  req.TargetRepo.Description,
		Wiki:         true,
		Milestones:   true,
		Labels:       true,
		Issues:       true,
		PullRequests: true,
		Releases:     true,
		LFS:          true,
		AuthToken:    req.Source.Auth,
	}

	p.client.SetContext(ctx)
	if _, _, err := p.client.MigrateRepo(opt); err != nil {
		return fmt.Errorf("gitea migrate repo: %w", err)
	}

	return nil
}

func mapService(t base.Type) giteaSDK.GitServiceType {
	switch t {
	case base.TypeGitHub:
		return giteaSDK.GitServiceGithub
	case base.TypeGitea:
		return giteaSDK.GitServiceGitea
	default:
		return giteaSDK.GitServicePlain
	}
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
