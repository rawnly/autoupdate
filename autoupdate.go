package autoupdate

import (
	"context"
	"errors"
	"fmt"
)

// CheckForUpdates reports whether a newer release is available.
func CheckForUpdates(ctx context.Context, opts ...Option) (bool, *Release, error) {
	options := defaultOptions()

	for _, applyOption := range opts {
		applyOption(&options)
	}

	if options.Provider == nil {
		return false, nil, errors.New("no backend provided")
	}

	latestRelease, err := options.Provider.FetchLatestRelease(ctx)

	if err != nil {
		return false, latestRelease, err
	}

	if options.SkipPreRelease && latestRelease.PreRelease {
		return false, latestRelease, nil
	}

	options.CurrentVersion = options.Comparator.Sanitize(options.CurrentVersion)
	latestRelease.Version = options.Comparator.Sanitize(latestRelease.Version)

	if !options.Comparator.IsValid(options.CurrentVersion) {
		return false, nil, fmt.Errorf("invalid version provided: '%s'", options.CurrentVersion)
	}

	if !options.Comparator.IsValid(latestRelease.Version) {
		return false, nil, fmt.Errorf("invalid version received from backend: '%s'", latestRelease.Version)
	}

	return options.Comparator.IsUpdateAvailable(latestRelease.Version, options.CurrentVersion), latestRelease, nil
}
