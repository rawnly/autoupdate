package httputil

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func FetchJSON(ctx context.Context, url string, value any) error {
	client := http.Client{
		Timeout: time.Second * 30,
	}

	request, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	request.Header.Add("Accept", "application/json")
	request.Header.Add("User-Agent", "rawnly/autoupdate")

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode != 200 {
		return fmt.Errorf("unexpected status code: %d", response.StatusCode)
	}

	rawjson, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	if err := json.Unmarshal(rawjson, value); err != nil {
		return fmt.Errorf("decoding json: %w", err)
	}

	return nil
}
