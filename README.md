# autoupdate

Tiny open-source Go library to check whether a newer release is available for your app.

## Install

```bash
go get github.com/rawnly/autoupdate
```

## Usage

```go
package main

import (
    "context"
    "fmt"

    "github.com/rawnly/autoupdate"
    "github.com/rawnly/autoupdate/pkg/backend/github"
)

func main() {
    ctx := context.Background()

    hasUpdate, release, err := autoupdate.CheckForUpdates(
        ctx,
        autoupdate.WithProvider(github.NewProvider("owner", "repo")),
        autoupdate.WithCurrentVersion("1.2.3"),
        autoupdate.WithSkipPreRelease(true),
    )
    if err != nil {
        panic(err)
    }

    if hasUpdate {
        fmt.Println("new version:", release.Version)
    }
}
```

## Providers

- GitHub: `github.NewProvider(owner, repo)`
- Gitea: `gitea.NewProvider(baseURL, owner, repo)`
- Codeberg: `codeberg.NewProvider(owner, repo)`

Use any of the providers above with `autoupdate.WithProvider(...)`.

## Bring your own provider

Implement `autoupdate.ReleaseProvider` and pass it to `autoupdate.WithProvider`.

```go
package main

import (
    "context"

    "github.com/rawnly/autoupdate"
)

type CustomProvider struct{}

func (CustomProvider) FetchLatestRelease(ctx context.Context) (*autoupdate.Release, error) {
    return &autoupdate.Release{
        Version:    "1.2.3",
        PreRelease: false,
    }, nil
}

func main() {
    _, _, _ = autoupdate.CheckForUpdates(
        context.Background(),
        autoupdate.WithProvider(CustomProvider{}),
        autoupdate.WithCurrentVersion("1.0.0"),
    )
}
```


## Version comparison

The default comparator is `versioncomparator.Semver`, which uses
`golang.org/x/mod/semver`. You can override it with your own implementation via
`autoupdate.WithComparator`.

## Options

- `WithCurrentVersion(version)` sets the version to compare against.
- `WithSkipPreRelease(true)` ignores pre-release versions.
- `WithProvider(provider)` sets a custom backend.

## License

MIT
