package forgejo_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rawnly/autoupdate/pkg/backend/forgejo"
)

func TestFetchLatestRelease(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Header().Add("Content-Type", "application/json")

				if r.URL.Path != "/api/v1/repos/owner/repo/releases/latest" {
					t.Fatalf("unexpected path: %s", r.URL.Path)
				}

				data, _ := json.Marshal(forgejo.ForgejoRelease{
					PreRelease: false,
					TagName:    "2.0.0",
				})
				_, _ = w.Write(data)
			},
		),
	)

	t.Cleanup(srv.Close)

	provider := forgejo.ReleaseProvider{
		BaseURL:    srv.URL,
		Owner:      "owner",
		Repository: "repo",
	}

	r, err := provider.FetchLatestRelease(context.Background())

	if err != nil {
		t.Fatal(err.Error())
	}

	if r == nil {
		t.Fatal("release is nil")
	}
}
