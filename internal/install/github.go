package install

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Asset struct {
	Digest             string `json:"digest"`
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type Release struct {
	HTMLURL    string    `json:"html_url"`
	Prerelease bool      `json:"prerelease"`
	Draft      bool      `json:"draft"`
	TagName    string    `json:"tag_name"`
	Body       string    `json:"body"`
	Assets     []ghAsset `json:"assets"`
}

type ghAsset = Asset
type ghRelease = Release

var ErrNoRelease = errors.New("no published release yet")
var httpClient = &http.Client{Timeout: 5 * time.Minute}

func LatestRelease(ctx context.Context, owner, repo string) (Release, error) {
	return fetchLatestRelease(ctx, owner, repo)
}

func fetchLatestRelease(ctx context.Context, owner, repo string) (ghRelease, error) {
	url := "https://api.github.com/repos/" + owner + "/" + repo + "/releases/latest"

	const maxAttempts = 4
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if attempt > 1 {
			backoff := time.Duration(1<<uint(attempt-2)) * time.Second
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ghRelease{}, ctx.Err()
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return ghRelease{}, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "nvimwiz")

		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode == http.StatusNotFound {
			resp.Body.Close()
			return ghRelease{}, ErrNoRelease
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {

			retryable := resp.StatusCode >= 500 || resp.StatusCode == 429
			_ = resp.Body.Close()
			lastErr = fmt.Errorf("github api error: status %d", resp.StatusCode)
			if retryable {
				continue
			}
			return ghRelease{}, lastErr
		}

		var rel ghRelease
		err = json.NewDecoder(resp.Body).Decode(&rel)
		_ = resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		return rel, nil
	}
	if lastErr == nil {
		lastErr = errors.New("github api error")
	}
	return ghRelease{}, lastErr
}

func findAsset(rel ghRelease, fn func(a ghAsset) bool) (ghAsset, bool) {
	for _, a := range rel.Assets {
		if fn(a) {
			return a, true
		}
	}
	return ghAsset{}, false
}
