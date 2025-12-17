package provider

import (
	"fmt"

	base "gitea.com/gitea/importer/internal/provider/base"
	giteaprovider "gitea.com/gitea/importer/internal/provider/gitea"
	gitlabprovider "gitea.com/gitea/importer/internal/provider/gitlab"
	githubprovider "gitea.com/gitea/importer/internal/provider/github"
)

func New(tp base.Type, url, auth string) (base.Provider, error) {
	switch tp {
	case base.TypeGitHub:
		return githubprovider.New(url, auth)
	case base.TypeGitLab:
		return gitlabprovider.New(url, auth)
	case base.TypeGitea:
		return giteaprovider.New(url, auth)
	default:
		return nil, fmt.Errorf("unknown provider type %q", tp)
	}
}
