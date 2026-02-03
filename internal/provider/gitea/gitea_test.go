package gitea

import (
	"context"
	"net/http"
	"testing"
	"time"

	giteaSDK "code.gitea.io/sdk/gitea"

	"gitea.com/gitea/importer/internal/provider/base"
)

type fakeClient struct {
	migrateCalled    bool
	mirrorSyncCalled bool
	getRepoCalls     int

	repoToReturn *giteaSDK.Repository
	migrateErr   error
	mirrorErr    error
	getRepoErr   error
}

func (*fakeClient) SetContext(context.Context) {}

func (f *fakeClient) GetRepo(owner, repo string) (*giteaSDK.Repository, *giteaSDK.Response, error) {
	f.getRepoCalls++
	return f.repoToReturn, &giteaSDK.Response{Response: &http.Response{StatusCode: http.StatusOK}}, f.getRepoErr
}

func (*fakeClient) ListUserRepos(string, giteaSDK.ListReposOptions) ([]*giteaSDK.Repository, *giteaSDK.Response, error) {
	return nil, nil, nil
}

func (*fakeClient) ListOrgRepos(string, giteaSDK.ListOrgReposOptions) ([]*giteaSDK.Repository, *giteaSDK.Response, error) {
	return nil, nil, nil
}

func (*fakeClient) ListMyRepos(giteaSDK.ListReposOptions) ([]*giteaSDK.Repository, *giteaSDK.Response, error) {
	return nil, nil, nil
}

func (*fakeClient) GetOrg(string) (*giteaSDK.Organization, *giteaSDK.Response, error) {
	return &giteaSDK.Organization{}, &giteaSDK.Response{Response: &http.Response{StatusCode: http.StatusOK}}, nil
}

func (*fakeClient) CreateOrg(giteaSDK.CreateOrgOption) (*giteaSDK.Organization, *giteaSDK.Response, error) {
	return nil, nil, nil
}

func (*fakeClient) GetUserInfo(string) (*giteaSDK.User, *giteaSDK.Response, error) {
	return nil, &giteaSDK.Response{Response: &http.Response{StatusCode: http.StatusNotFound}}, nil
}

func (*fakeClient) AdminCreateUser(giteaSDK.CreateUserOption) (*giteaSDK.User, *giteaSDK.Response, error) {
	return nil, nil, nil
}

func (f *fakeClient) MigrateRepo(giteaSDK.MigrateRepoOption) (*giteaSDK.Repository, *giteaSDK.Response, error) {
	f.migrateCalled = true
	return &giteaSDK.Repository{}, &giteaSDK.Response{Response: &http.Response{StatusCode: http.StatusCreated}}, f.migrateErr
}

func (f *fakeClient) MirrorSync(string, string) (*giteaSDK.Response, error) {
	f.mirrorSyncCalled = true
	return &giteaSDK.Response{Response: &http.Response{StatusCode: http.StatusAccepted}}, f.mirrorErr
}

func TestImport_MirrorWaitTriggersSyncAndWaits(t *testing.T) {
	fc := &fakeClient{
		repoToReturn: &giteaSDK.Repository{MirrorUpdated: time.Now().Add(1 * time.Minute)},
	}

	p := &Provider{
		baseURL: "https://gitea.example.com",
		token:   "token",
		client:  fc,
	}

	ctx := context.Background()
	req := base.ImportRequest{
		TargetRepo: base.Repository{
			Owner:     "dest",
			OwnerType: base.OwnerTypeOrg,
			Name:      "repo",
		},
		Source: base.ProviderRef{
			Type: base.TypeGitHub,
			Auth: "src-token",
		},
		SourceCloneURL:    "https://example.com/repo.git",
		Mirror:            true,
		MirrorWait:        true,
		MirrorWaitTimeout: 50 * time.Millisecond,
		MirrorWaitPoll:    1 * time.Millisecond,
	}

	if err := p.Import(ctx, req); err != nil {
		t.Fatal(err)
	}
	if !fc.migrateCalled {
		t.Fatalf("expected MigrateRepo to be called")
	}
	if !fc.mirrorSyncCalled {
		t.Fatalf("expected MirrorSync to be called")
	}
}

func TestImport_MirrorWaitTimeout(t *testing.T) {
	fc := &fakeClient{
		repoToReturn: &giteaSDK.Repository{},
	}

	p := &Provider{
		baseURL: "https://gitea.example.com",
		token:   "token",
		client:  fc,
	}

	ctx := context.Background()
	req := base.ImportRequest{
		TargetRepo: base.Repository{
			Owner:     "dest",
			OwnerType: base.OwnerTypeOrg,
			Name:      "repo",
		},
		Source: base.ProviderRef{
			Type: base.TypeGitHub,
			Auth: "src-token",
		},
		SourceCloneURL:    "https://example.com/repo.git",
		Mirror:            true,
		MirrorWait:        true,
		MirrorWaitTimeout: 10 * time.Millisecond,
		MirrorWaitPoll:    2 * time.Millisecond,
	}

	if err := p.Import(ctx, req); err == nil {
		t.Fatalf("expected timeout error, got nil")
	}
	if !fc.mirrorSyncCalled {
		t.Fatalf("expected MirrorSync to be called")
	}
}

func TestImport_MirrorWithoutWaitDoesNotSync(t *testing.T) {
	fc := &fakeClient{
		repoToReturn: &giteaSDK.Repository{MirrorUpdated: time.Now().Add(1 * time.Minute)},
	}

	p := &Provider{
		baseURL: "https://gitea.example.com",
		token:   "token",
		client:  fc,
	}

	ctx := context.Background()
	req := base.ImportRequest{
		TargetRepo: base.Repository{
			Owner:     "dest",
			OwnerType: base.OwnerTypeOrg,
			Name:      "repo",
		},
		Source: base.ProviderRef{
			Type: base.TypeGitHub,
			Auth: "src-token",
		},
		SourceCloneURL: "https://example.com/repo.git",
		Mirror:         true,
		MirrorWait:     false,
	}

	if err := p.Import(ctx, req); err != nil {
		t.Fatal(err)
	}
	if fc.mirrorSyncCalled {
		t.Fatalf("expected MirrorSync not to be called")
	}
}
