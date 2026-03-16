package forgejo

import (
	"context"
	"fmt"
	"net/url"
	"path"

	"github.com/rawnly/autoupdate"
	"github.com/rawnly/autoupdate/internal/httputil"
)

// ReleaseProvider fetches releases from a Forgejo-compatible API.
type ReleaseProvider struct {
	BaseURL    string
	Owner      string
	Repository string
}

// FetchLatestRelease returns the most recent release.
func (g ReleaseProvider) FetchLatestRelease(ctx context.Context) (*autoupdate.Release, error) {
	baseURL, err := url.Parse(g.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base url: %w", err)
	}

	baseURL.Path = path.Join(baseURL.Path, "api/v1/repos", g.Owner, g.Repository, "releases/latest")

	var release ForgejoRelease
	if err := httputil.FetchJSON(ctx, baseURL.String(), &release); err != nil {
		return nil, err
	}

	r := release.ToRelease()

	return &r, nil
}
