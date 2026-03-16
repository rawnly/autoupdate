package gitea

import "github.com/rawnly/autoupdate/pkg/backend/forgejo"

// ReleaseBackend is an alias to the Forgejo-compatible backend.
type ReleaseBackend = forgejo.ReleaseProvider

// NewProvider returns a Gitea backend for the provided base URL.
func NewProvider(baseURL string, owner string, repository string) ReleaseBackend {
	return ReleaseBackend{
		BaseURL:    baseURL,
		Owner:      owner,
		Repository: repository,
	}
}
