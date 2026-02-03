package gitea

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	giteaSDK "code.gitea.io/sdk/gitea"

	"gitea.com/gitea/importer/internal/provider/base"
)

// Provider implements migration into a Gitea instance using the official SDK.
type Provider struct {
	baseURL string
	token   string
	client  apiClient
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
	case base.ScopeOwner:
		return p.scanOwner(ctx, req)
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
	ownerTypes := make(map[string]base.OwnerType)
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
		ownerType, ok := ownerTypes[r.Owner.UserName]
		if !ok {
			_, resp, err := p.client.GetOrg(r.Owner.UserName)
			if err != nil {
				if resp.StatusCode != 404 {
					return nil, fmt.Errorf("get organization %q: %w", r.Owner.UserName, err)
				}
				ownerType = base.OwnerTypeUser
			} else {
				ownerType = base.OwnerTypeOrg
			}
			ownerTypes[r.Owner.UserName] = ownerType
		}
		returnedRepos = append(returnedRepos, convertRepos(ownerType, []*giteaSDK.Repository{r})...)
	}
	return returnedRepos, nil
}

func convertRepos(ownerType base.OwnerType, repos []*giteaSDK.Repository) []base.Repository {
	var result []base.Repository
	for _, r := range repos {
		result = append(result, base.Repository{
			ID:          fmt.Sprintf("%d", r.ID),
			Owner:       r.Owner.UserName,
			OwnerType:   ownerType,
			Name:        r.Name,
			URL:         r.CloneURL,
			CloneURL:    r.CloneURL,
			Description: r.Description,
			Private:     r.Private,
		})
	}
	return result
}

func (p *Provider) scanOwner(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	owners := strings.Split(req.Reference, ",")
	if len(owners) < 1 {
		return nil, errors.New("no organization specified for scanning")
	}
	var returnedRepos []base.Repository
	for _, owner := range owners {
		owner = strings.TrimSpace(owner)
		if owner == "" {
			continue
		}

		var ownerType base.OwnerType
		_, resp, err := p.client.GetOrg(owner)
		if err != nil {
			if resp.StatusCode != 404 {
				return nil, fmt.Errorf("get organization %q: %w", owner, err)
			}
			_, resp, err := p.client.GetUserInfo(owner)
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

		const pageSize = 100
		for page := 1; ; page++ {
			var repos []*giteaSDK.Repository
			if ownerType == "user" {
				repos, _, err = p.client.ListUserRepos(owner, giteaSDK.ListReposOptions{
					ListOptions: giteaSDK.ListOptions{
						Page:     page,
						PageSize: pageSize,
					},
				})
				if err != nil {
					return nil, fmt.Errorf("list repos for user %q: %w", owner, err)
				}
			} else {
				repos, _, err = p.client.ListOrgRepos(owner, giteaSDK.ListOrgReposOptions{
					ListOptions: giteaSDK.ListOptions{
						Page:     page,
						PageSize: pageSize,
					},
				})
				if err != nil {
					return nil, fmt.Errorf("list repos for org %q: %w", owner, err)
				}
			}
			returnedRepos = append(returnedRepos, convertRepos(ownerType, repos)...)
			if len(repos) == 0 {
				break
			}
		}
	}

	return returnedRepos, nil
}

func (p *Provider) scanInstance(ctx context.Context, req base.ScanRequest) ([]base.Repository, error) {
	var returnedRepos []base.Repository
	ownerTypes := make(map[string]base.OwnerType)
	for page := 1; ; page++ {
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
		for _, r := range repos {
			ownerType, ok := ownerTypes[r.Owner.UserName]
			if !ok {
				_, resp, err := p.client.GetOrg(r.Owner.UserName)
				if err != nil {
					if resp.StatusCode != 404 {
						return nil, fmt.Errorf("get organization %q: %w", r.Owner.UserName, err)
					}
					ownerType = "user"
				} else {
					ownerType = "org"
				}
				ownerTypes[r.Owner.UserName] = ownerType
			}
			returnedRepos = append(returnedRepos, convertRepos(ownerType, []*giteaSDK.Repository{r})...)
		}
	}

	return returnedRepos, nil
}

// randomPassword generates a random password for newly created users.
func randomPassword() string {
	const length = 16
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+[]{}|;:,.<>?/`~"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// Import uses Gitea's migration API to import a repository.
func (p *Provider) Import(ctx context.Context, req base.ImportRequest) error {
	cloneAddr := req.SourceCloneURL
	if cloneAddr == "" {
		return errors.New("repository clone address is required")
	}

	switch req.TargetRepo.OwnerType {
	case base.OwnerTypeOrg:
		_, resp, err := p.client.GetOrg(req.TargetRepo.Owner)
		if err != nil {
			if resp.StatusCode != 404 {
				return fmt.Errorf("get target organization %q: %w", req.TargetRepo.Owner, err)
			}

			_, _, err = p.client.CreateOrg(giteaSDK.CreateOrgOption{
				Name:       req.TargetRepo.Owner,
				Visibility: giteaSDK.VisibleTypePrivate, // TODO: follow the source org visibility
			})
			if err != nil {
				return fmt.Errorf("create target organization %q: %w", req.TargetRepo.Owner, err)
			}
		}
	case base.OwnerTypeUser:
		_, resp, err := p.client.GetUserInfo(req.TargetRepo.Owner)
		if err != nil {
			if resp.StatusCode != 404 {
				return fmt.Errorf("get target user %q: %w", req.TargetRepo.Owner, err)
			}

			visibility := giteaSDK.VisibleTypePrivate
			_, _, err = p.client.AdminCreateUser(giteaSDK.CreateUserOption{
				LoginName:  req.TargetRepo.Owner,
				Username:   req.TargetRepo.Owner,
				Password:   randomPassword(),                                    // TODO: generate a secure random password and communicate it to the user
				Email:      fmt.Sprintf("%s@example.com", req.TargetRepo.Owner), // TODO: get real email from source if possible
				Visibility: &visibility,                                         // TODO: follow the source user visibility
			})
			if err != nil {
				return fmt.Errorf("create target user %q: %w", req.TargetRepo.Owner, err)
			}
		}
	default:
		return fmt.Errorf("unknown owner type %q for owner %q", req.TargetRepo.OwnerType, req.TargetRepo.Owner)
	}

	mirrorInterval := ""
	if req.Mirror {
		mirrorInterval = req.MirrorInterval
	}

	opt := giteaSDK.MigrateRepoOption{
		RepoName:       req.TargetRepo.Name,
		RepoOwner:      req.TargetRepo.Owner,
		CloneAddr:      cloneAddr,
		Service:        mapService(req.Source.Type),
		Private:        req.TargetRepo.Private,
		Description:    req.TargetRepo.Description,
		Mirror:         req.Mirror,
		MirrorInterval: mirrorInterval,
		Wiki:           req.MigrateWiki,
		Milestones:     req.MigrateMilestones,
		Labels:         req.MigrateLabels,
		Issues:         req.MigrateIssues,
		PullRequests:   req.MigratePullRequests,
		Releases:       req.MigrateReleases,
		LFS:            req.MigrateLFS,
		AuthToken:      req.Source.Auth,
	}

	p.client.SetContext(ctx)
	if _, _, err := p.client.MigrateRepo(opt); err != nil {
		return fmt.Errorf("gitea migrate repo: %w", err)
	}

	if req.Mirror && req.MirrorWait {
		startedAt := time.Now().UTC()

		if _, err := p.client.MirrorSync(req.TargetRepo.Owner, req.TargetRepo.Name); err != nil {
			return fmt.Errorf("gitea mirror sync %s/%s: %w", req.TargetRepo.Owner, req.TargetRepo.Name, err)
		}

		deadline := time.Now().Add(req.MirrorWaitTimeout)
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("timeout waiting for mirror sync on %s/%s after %s", req.TargetRepo.Owner, req.TargetRepo.Name, req.MirrorWaitTimeout)
			}

			repo, _, err := p.client.GetRepo(req.TargetRepo.Owner, req.TargetRepo.Name)
			if err != nil {
				return fmt.Errorf("get repo %s/%s: %w", req.TargetRepo.Owner, req.TargetRepo.Name, err)
			}

			if !repo.MirrorUpdated.IsZero() && repo.MirrorUpdated.After(startedAt) {
				break
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(req.MirrorWaitPoll):
			}
		}
	}

	return nil
}

func mapService(t base.Type) giteaSDK.GitServiceType {
	switch t {
	case base.TypeGitHub:
		return giteaSDK.GitServiceGithub
	case base.TypeGitLab:
		return giteaSDK.GitServiceGitlab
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
