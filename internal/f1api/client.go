package f1api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const baseURL = "https://f1api.dev"

// Client calls the F1 API (f1api.dev) with optional disk cache and rate limiting.
type Client struct {
	httpClient *http.Client
	delay      time.Duration
	// CacheDir: if set, GET responses are stored under this directory and reused on next run.
	// Set via F1API_CACHE_DIR (e.g. "f1api_cache" or absolute path). Use same dir to resume.
	CacheDir string
	// Log: if set, called for each request: Log("cache hit", url) or Log("fetch", url).
	Log func(msg string, url string)
}

// NewClient creates an F1 API client. delay is the pause between requests (only when fetching, not when using cache).
// Each HTTP request is limited to 10s; if it takes longer it is cancelled and retried.
func NewClient(delay time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		delay:      delay,
	}
}

func (c *Client) log(msg string, full string) {
	if c.Log != nil {
		c.Log(msg, full)
	}
}

func cacheKey(fullURL string) string {
	h := sha256.Sum256([]byte(fullURL))
	return hex.EncodeToString(h[:])[:16]
}

// Get performs a GET and returns the response body. Path should start with /api/ (e.g. /api/seasons).
// limit and offset can be 0 to omit.
// If CacheDir is set, responses are read from/written to disk so the next run skips API calls for same URL.
// On 429 Too Many Requests, waits (Retry-After or 10s) and retries up to 3 times.
func (c *Client) Get(path string, limit, offset int) ([]byte, error) {
	full := baseURL + path
	if limit > 0 || offset > 0 {
		v := url.Values{}
		if limit > 0 {
			v.Set("limit", fmt.Sprintf("%d", limit))
		}
		if offset > 0 {
			v.Set("offset", fmt.Sprintf("%d", offset))
		}
		full += "?" + v.Encode()
	}

	if c.CacheDir != "" {
		key := cacheKey(full)
		cachePath := filepath.Join(c.CacheDir, key+".json")
		if b, err := os.ReadFile(cachePath); err == nil {
			c.log("cache hit", full)
			return b, nil
		}
	}

	c.log("fetch", full)
	var lastErr error
	maxAttempts := 3
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			backoff := 10 * time.Second
			time.Sleep(backoff)
		}
		if c.delay > 0 {
			time.Sleep(c.delay)
		}
		req, err := http.NewRequest(http.MethodGet, full, nil)
		if err != nil {
			lastErr = err
			continue
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			wait := 10 * time.Second
			if s := resp.Header.Get("Retry-After"); s != "" {
				if sec, err := strconv.Atoi(s); err == nil && sec > 0 {
					wait = time.Duration(sec) * time.Second
				}
			}
			resp.Body.Close()
			lastErr = fmt.Errorf("%s: %s", full, resp.Status)
			if attempt < maxAttempts-1 {
				time.Sleep(wait)
			}
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("%s: %s", full, resp.Status)
			if resp.StatusCode >= 500 {
				continue
			}
			return nil, lastErr
		}
		var raw json.RawMessage
		if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()
		body := []byte(raw)
		if c.CacheDir != "" {
			_ = os.MkdirAll(c.CacheDir, 0755)
			cachePath := filepath.Join(c.CacheDir, cacheKey(full)+".json")
			_ = os.WriteFile(cachePath, body, 0644)
		}
		return body, nil
	}
	return nil, lastErr
}
