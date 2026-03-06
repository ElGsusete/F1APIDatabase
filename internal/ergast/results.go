package ergast

import (
	"encoding/json"
	"sort"
	"strconv"
)

// DriverResults fetches all race results for a driver (all seasons), with pagination.
func (c *Client) DriverResults(driverID string, fn func([]Result) bool) error {
	path := "/drivers/" + driverID + "/results"
	limit := 1000
	offset := 0
	for {
		body, err := c.Get(path, limit, offset)
		if err != nil {
			return err
		}
		var data struct {
			RaceTable struct {
				Races []struct {
					Season  string   `json:"season"`
					Round   string   `json:"round"`
					Results []Result `json:"Results"`
				} `json:"Races"`
			} `json:"RaceTable"`
		}
		if err := json.Unmarshal(body, &data); err != nil {
			return err
		}
		var results []Result
		for _, r := range data.RaceTable.Races {
			for i := range r.Results {
				r.Results[i].Race.Season = r.Season
				r.Results[i].Race.Round = r.Round
				results = append(results, r.Results[i])
			}
		}
		if len(results) == 0 {
			break
		}
		if !fn(results) {
			break
		}
		offset += len(results)
		if len(results) < limit {
			break
		}
	}
	return nil
}

// DriverResultsAll returns all results for a driver, ordered by season and round.
func (c *Client) DriverResultsAll(driverID string) ([]Result, error) {
	var all []Result
	err := c.DriverResults(driverID, func(batch []Result) bool {
		all = append(all, batch...)
		return true
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(all, func(i, j int) bool {
		yi, _ := strconv.Atoi(all[i].Race.Season)
		yj, _ := strconv.Atoi(all[j].Race.Season)
		if yi != yj {
			return yi < yj
		}
		ri, _ := strconv.Atoi(all[i].Race.Round)
		rj, _ := strconv.Atoi(all[j].Race.Round)
		return ri < rj
	})
	return all, nil
}

// StatsFromResults computes races, wins, podiums, debut year, first and last constructor from results.
func StatsFromResults(results []Result, constructorNames map[string]string) (races, wins, podiums, debutYear int, firstTeam, lastTeam string) {
	if len(results) == 0 {
		return 0, 0, 0, 0, "", ""
	}
	debutYear, _ = strconv.Atoi(results[0].Race.Season)
	firstTeam = constructorNames[results[0].Constructor.ConstructorID]
	lastTeam = constructorNames[results[len(results)-1].Constructor.ConstructorID]
	for _, r := range results {
		races++
		pos, _ := strconv.Atoi(r.Position)
		if pos >= 1 && pos <= 3 {
			podiums++
		}
		if pos == 1 {
			wins++
		}
	}
	return races, wins, podiums, debutYear, firstTeam, lastTeam
}

