package httpchecker

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type HttpChecker struct {
	client *http.Client
}

func NewHttpChecker(timeout time.Duration) *HttpChecker {
	return &HttpChecker{
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *HttpChecker) Check(ctx context.Context, rawUrl string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	parsed, err := url.ParseRequestURI(rawUrl)
	if err != nil {
		return false, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LinkChecker/1.0)")
	req.Header.Set("Accept", "text/html")

	resp, err := c.client.Do(req)
	if err != nil {
		return false, err
	}

	defer resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode < 400, nil
}
