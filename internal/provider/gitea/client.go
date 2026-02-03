package gitea

import (
	"context"

	giteaSDK "code.gitea.io/sdk/gitea"
)

type apiClient interface {
	SetContext(ctx context.Context)

	GetRepo(owner, repo string) (*giteaSDK.Repository, *giteaSDK.Response, error)
	ListUserRepos(user string, opt giteaSDK.ListReposOptions) ([]*giteaSDK.Repository, *giteaSDK.Response, error)
	ListOrgRepos(org string, opt giteaSDK.ListOrgReposOptions) ([]*giteaSDK.Repository, *giteaSDK.Response, error)
	ListMyRepos(opt giteaSDK.ListReposOptions) ([]*giteaSDK.Repository, *giteaSDK.Response, error)

	GetOrg(orgname string) (*giteaSDK.Organization, *giteaSDK.Response, error)
	CreateOrg(opt giteaSDK.CreateOrgOption) (*giteaSDK.Organization, *giteaSDK.Response, error)

	GetUserInfo(user string) (*giteaSDK.User, *giteaSDK.Response, error)
	AdminCreateUser(opt giteaSDK.CreateUserOption) (*giteaSDK.User, *giteaSDK.Response, error)

	MigrateRepo(opt giteaSDK.MigrateRepoOption) (*giteaSDK.Repository, *giteaSDK.Response, error)
	MirrorSync(owner, repo string) (*giteaSDK.Response, error)
}
