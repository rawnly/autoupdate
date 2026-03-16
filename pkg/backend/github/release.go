package github

import (
	"context"
	"fmt"
	"net/url"
	"path"

	"github.com/rawnly/autoupdate"
	"github.com/rawnly/autoupdate/internal/httputil"
)

// GithubReleaseProvider fetches releases from the GitHub API.
type GithubReleaseProvider struct {
	Owner      string
	Repository string
}

// NewProvider returns a GitHub backend for the provided owner and repository.
func NewProvider(owner string, repository string) GithubReleaseProvider {
	return GithubReleaseProvider{
		Owner:      owner,
		Repository: repository,
	}
}

// FetchLatestRelease returns the most recent release.
func (g GithubReleaseProvider) FetchLatestRelease(ctx context.Context) (*autoupdate.Release, error) {
	requestURL, err := url.Parse("https://api.github.com")
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}
	requestURL.Path = path.Join(requestURL.Path, "api/v1/repos", g.Owner, g.Repository, "releases/latest")

	var release GithubRelease
	if err := httputil.FetchJSON(ctx, requestURL.String(), &release); err != nil {
		return nil, err
	}

	r := release.ToRelease()

	return &r, nil
}
