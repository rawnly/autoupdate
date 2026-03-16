package autoupdate

import vcmp "github.com/rawnly/autoupdate/pkg/versioncomparator"

// Options configures update checks.
type Options struct {
	Provider       ReleaseProvider
	SkipPreRelease bool
	CurrentVersion string
	Comparator     vcmp.VersionComparator
}

// Option applies a configuration change to Options.
type Option = func(*Options)

// WithSkipPreRelease ignores pre-release versions when true.
func WithSkipPreRelease(skip bool) Option {
	return func(o *Options) {
		o.SkipPreRelease = skip
	}
}

// WithProvider sets a custom backend.
//
// Prefer autoupdate.WithProvider(github.NewProvider(...)) over package-level
// helpers to avoid import cycles in custom providers.
func WithProvider(provider ReleaseProvider) Option {
	return func(opt *Options) {
		opt.Provider = provider
	}
}

// WithCurrentVersion sets the current version to compare against.
func WithCurrentVersion(currentVersion string) Option {
	return func(o *Options) {
		o.CurrentVersion = currentVersion
	}
}

// WithComparator overrides version comparison behavior.
func WithComparator(comparator vcmp.VersionComparator) Option {
	return func(o *Options) {
		o.Comparator = comparator
	}
}

func defaultOptions() Options {
	return Options{
		SkipPreRelease: false,
		CurrentVersion: "0.0.0",
		Provider:       nil,
		Comparator:     vcmp.Semver{},
	}
}
