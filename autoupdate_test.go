package autoupdate_test

import (
	"context"
	"testing"

	"github.com/rawnly/autoupdate"
)

type testProvider struct {
	Version    string
	PreRelease bool
}

func (c testProvider) FetchLatestRelease(ctx context.Context) (*autoupdate.Release, error) {
	return &autoupdate.Release{
		Version:    c.Version,
		PreRelease: c.PreRelease,
	}, nil
}

func TestCheckForUpdates(t *testing.T) {
	t.Parallel()

	hasUpdates, _, err := autoupdate.CheckForUpdates(
		context.Background(),
		autoupdate.WithCurrentVersion("1.0.0"),
		autoupdate.WithProvider(testProvider{
			Version:    "2.0.0",
			PreRelease: false,
		}),
	)

	if err != nil {
		t.Error(err)
	}

	if !hasUpdates {
		t.Fatal("expected to have updates")
	}
}

func TestCheckForUpdatesSkipPreRelease(t *testing.T) {
	t.Parallel()

	hasUpdates, release, err := autoupdate.CheckForUpdates(
		context.Background(),
		autoupdate.WithCurrentVersion("1.0.0"),
		autoupdate.WithSkipPreRelease(true),
		autoupdate.WithProvider(testProvider{
			Version:    "2.0.0",
			PreRelease: true,
		}),
	)

	if err != nil {
		t.Error(err)
	}

	if release != nil && release.PreRelease && hasUpdates {
		t.Fatal("expected to skip pre-releases")
	}
}

func TestCheckForUpdatesPrefixed(t *testing.T) {
	t.Parallel()

	hasUpdates, _, err := autoupdate.CheckForUpdates(
		context.Background(),
		autoupdate.WithCurrentVersion("1.0.0"),
		autoupdate.WithProvider(testProvider{
			Version:    "v2.0.0",
			PreRelease: false,
		}),
	)

	if err != nil {
		t.Error(err)
	}

	if !hasUpdates {
		t.Fatal("expected to have updates")
	}
}

func TestCheckForUpdatesNoUpdate(t *testing.T) {
	t.Parallel()

	hasUpdates, _, err := autoupdate.CheckForUpdates(
		context.Background(),
		autoupdate.WithCurrentVersion("3.0.0"),
		autoupdate.WithProvider(testProvider{
			Version:    "v2.0.0",
			PreRelease: false,
		}),
	)

	if err != nil {
		t.Error(err)
	}

	if hasUpdates {
		t.Fatal("expected to not have updates")
	}
}
