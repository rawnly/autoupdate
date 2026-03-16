package autoupdate

import "context"

// Release describes a published version.
type Release struct {
	Version    string `json:"version"`
	PreRelease bool   `json:"pre_release"`
}

// ReleaseProvider fetches release information from a source.
type ReleaseProvider interface {
	FetchLatestRelease(ctx context.Context) (*Release, error)
}
