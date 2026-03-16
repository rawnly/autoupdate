package github

import "github.com/rawnly/autoupdate"

// GithubRelease represents the GitHub API response for a release.
type GithubRelease struct {
	TagName    string `json:"tag_name"`
	PreRelease bool   `json:"prerelease"`
}

// ToRelease maps the GitHub release into a common release.
func (gr GithubRelease) ToRelease() autoupdate.Release {
	return autoupdate.Release{
		Version:    gr.TagName,
		PreRelease: gr.PreRelease,
	}
}
