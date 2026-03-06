package ergast

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const baseURL = "https://ergast.com/api/f1"

// Client calls the Ergast F1 API with rate limiting.
type Client struct {
	httpClient *http.Client
	delay      time.Duration
}

// NewClient creates an Ergast client. delay is the pause between requests (e.g. 300ms).
func NewClient(delay time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		delay:      delay,
	}
}

// Get performs a GET and returns the raw MRData JSON fragment for callers to decode.
// Retries up to 3 times on 5xx or connection errors.
func (c *Client) Get(path string, limit, offset int) ([]byte, error) {
	v := url.Values{}
	if limit > 0 {
		v.Set("limit", fmt.Sprintf("%d", limit))
	}
	if offset > 0 {
		v.Set("offset", fmt.Sprintf("%d", offset))
	}
	u := baseURL + path + ".json"
	if len(v) > 0 {
		u += "?" + v.Encode()
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt*2) * time.Second)
		}
		if c.delay > 0 {
			time.Sleep(c.delay)
		}
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			lastErr = err
			continue
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("ergast %s: %s (intenta de nuevo más tarde si es 502)", u, resp.Status)
			if resp.StatusCode >= 500 && resp.StatusCode < 600 {
				continue
			}
			return nil, lastErr
		}
		var out struct {
			MRData json.RawMessage `json:"MRData"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()
		return out.MRData, nil
	}
	return nil, lastErr
}
