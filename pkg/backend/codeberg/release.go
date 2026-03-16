package codeberg

import (
	"context"

	"github.com/rawnly/autoupdate"
	"github.com/rawnly/autoupdate/pkg/backend/forgejo"
)

// CodebergReleaseProvider fetches releases from the Codeberg API.
type CodebergReleaseProvider struct {
	Owner      string
	Repository string
}

// NewProvider returns a Codeberg backend for the provided owner and repository.
func NewProvider(owner string, repository string) CodebergReleaseProvider {
	return CodebergReleaseProvider{
		Owner:      owner,
		Repository: repository,
	}
}

func (c CodebergReleaseProvider) FetchLatestRelease(ctx context.Context) (*autoupdate.Release, error) {
	backend := forgejo.ReleaseProvider{
		BaseURL:    "https://codeberg.org",
		Owner:      c.Owner,
		Repository: c.Repository,
	}

	return backend.FetchLatestRelease(ctx)
}
