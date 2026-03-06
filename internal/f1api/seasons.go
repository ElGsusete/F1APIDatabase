package f1api

import (
	"encoding/json"
	"sort"
)

// AllSeasons returns all championship years in ascending order.
func (c *Client) AllSeasons() ([]int, error) {
	var years []int
	offset := 0
	limit := 100
	for {
		body, err := c.Get("/api/seasons", limit, offset)
		if err != nil {
			return nil, err
		}
		var data struct {
			Championships []struct {
				Year int `json:"year"`
			} `json:"championships"`
		}
		if err := json.Unmarshal(body, &data); err != nil {
			return nil, err
		}
		for _, ch := range data.Championships {
			if ch.Year > 0 {
				years = append(years, ch.Year)
			}
		}
		if len(data.Championships) < limit {
			break
		}
		offset += limit
	}
	sort.Ints(years)
	return years, nil
}
