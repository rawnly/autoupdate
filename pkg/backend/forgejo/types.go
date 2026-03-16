package forgejo

import "github.com/rawnly/autoupdate"

// ForgejoRelease represents the Forgejo API response for a release.
type ForgejoRelease struct {
	TagName    string `json:"tag_name"`
	PreRelease bool   `json:"prerelease"`
}

// ToRelease maps the Forgejo release into a common release.
func (fr ForgejoRelease) ToRelease() autoupdate.Release {
	return autoupdate.Release{
		Version:    fr.TagName,
		PreRelease: fr.PreRelease,
	}
}
