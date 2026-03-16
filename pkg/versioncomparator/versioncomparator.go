package versioncomparator

import (
	"strings"

	"golang.org/x/mod/semver"
)

// VersionComparator provides hooks for version handling.
type VersionComparator interface {
	Sanitize(version string) string
	IsValid(version string) bool
	IsUpdateAvailable(latest string, current string) bool
}

// Semver provides an implementation of VersionComparator using semver package
type Semver struct{}

func (Semver) Sanitize(version string) string {
	if strings.HasPrefix("v", version) {
		return strings.ReplaceAll("v", "", version)
	}

	return version
}

func (Semver) IsValid(version string) bool {
	return semver.IsValid(version)
}

func (Semver) IsUpdateAvailable(latest string, current string) bool {
	return semver.Compare(latest, current) == 1
}
