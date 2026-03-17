package httputil_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rawnly/autoupdate/internal/httputil"
)

const TestID string = "243d9233-8e53-4fdb-9787-48f461cfa06f"

func TestFetchJSON(t *testing.T) {
	type jsonResponse struct {
		ID string `json:"id"`
	}

	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		data, _ := json.Marshal(jsonResponse{
			ID: TestID,
		})

		_, _ = w.Write(data)
	}))

	t.Cleanup(srv.Close)

	var res jsonResponse
	err := httputil.FetchJSON(context.Background(), srv.URL, &res)

	if err != nil {
		t.Error(err)
	}

	if res.ID != TestID {
		t.Error("id is not valid")
	}
}
