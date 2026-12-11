package feed

import (
	"fmt"
	"net/http"
	"time"

	"github.com/mmcdole/gofeed/v2"
)

const (
	defaultTimeout   = 30 * time.Second
	defaultUserAgent = "RSSDownloader/1.0"
)

func newClient(timeoutSeconds *int64) *http.Client {
	timeout := defaultTimeout
	if timeoutSeconds != nil {
		timeout = time.Duration(*timeoutSeconds) * time.Second
	}

	return &http.Client{Timeout: timeout}
}

func newUserAgent(userAgentOverride *string) string {
	if userAgentOverride != nil && *userAgentOverride != "" {
		return *userAgentOverride
	}
	return defaultUserAgent
}

func ParseFeed(url string, timeoutSeconds *int64, userAgentOverride *string) (*gofeed.Feed, error) {
	client := newClient(timeoutSeconds)
	ua := newUserAgent(userAgentOverride)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for %s: %w", url, err)
	}
	req.Header.Set("User-Agent", ua)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch feed at %s: %w", url, err)
	}
	defer resp.Body.Close()

	feed, err := gofeed.ParseResponse(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to parse feed at %s: %w", url, err)
	}
	return feed, nil
}

func GetClient(timeoutSeconds *int64) *http.Client {
	return newClient(timeoutSeconds)
}
