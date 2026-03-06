package f1api

import (
	"encoding/json"
	"sort"
	"strconv"
)

// DriverYearResults fetches driver + team + results for a given year (paginated results).
func (c *Client) DriverYearResults(year int, driverID string, limit, offset int) (*DriverYearResponse, error) {
	path := "/api/" + strconv.Itoa(year) + "/drivers/" + driverID
	body, err := c.Get(path, limit, offset)
	if err != nil {
		return nil, err
	}
	var data DriverYearResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// DriverYearResultsAll fetches all results for a driver in a year (paginates if needed).
func (c *Client) DriverYearResultsAll(year int, driverID string) (*DriverYearResponse, error) {
	limit := 50
	offset := 0
	var acc *DriverYearResponse
	for {
		page, err := c.DriverYearResults(year, driverID, limit, offset)
		if err != nil {
			return nil, err
		}
		if acc == nil {
			acc = page
		} else {
			acc.Results = append(acc.Results, page.Results...)
		}
		if len(page.Results) < limit {
			break
		}
		offset += limit
	}
	if acc != nil {
		sort.Slice(acc.Results, func(i, j int) bool {
			return acc.Results[i].Race.Round < acc.Results[j].Race.Round
		})
	}
	return acc, nil
}

// CareerStats aggregates firstTeam, lastTeam, races, wins, podiums, debutYear from a driver's year responses.
// yearResponses is map[year]*DriverYearResponse for this driver only.
func CareerStats(years []int, yearResponses map[int]*DriverYearResponse) (
	firstTeam, lastTeam string,
	races, wins, podiums, debutYear int,
) {
	var ordered []struct {
		year  int
		round int
		team  string
		pos   int
	}
	for _, year := range years {
		resp, ok := yearResponses[year]
		if !ok || resp == nil {
			continue
		}
		teamName := resp.Team.TeamName
		if teamName == "" {
			teamName = resp.Team.Country
		}
		for _, r := range resp.Results {
			pos := r.Result.FinishingPosition
			ordered = append(ordered, struct {
				year  int
				round int
				team  string
				pos   int
			}{year, r.Race.Round, teamName, pos})
		}
	}
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].year != ordered[j].year {
			return ordered[i].year < ordered[j].year
		}
		return ordered[i].round < ordered[j].round
	})
	if len(ordered) == 0 {
		return "", "", 0, 0, 0, 0
	}
	debutYear = ordered[0].year
	firstTeam = ordered[0].team
	lastTeam = ordered[len(ordered)-1].team
	for _, r := range ordered {
		races++
		if r.pos >= 1 && r.pos <= 3 {
			podiums++
		}
		if r.pos == 1 {
			wins++
		}
	}
	return firstTeam, lastTeam, races, wins, podiums, debutYear
}
