package ergast

import (
	"encoding/json"
	"strconv"
)

// ChampionshipWinners returns a map: season (year) -> driverId of the champion.
func (c *Client) ChampionshipWinners() (map[int]string, error) {
	// driverStandings/1 returns all seasons where we have position 1
	body, err := c.Get("/driverStandings/1", 100, 0)
	if err != nil {
		return nil, err
	}
	var data struct {
		StandingsTable struct {
			StandingsLists []struct {
				Season string `json:"season"`
				DriverStandings []DriverStanding `json:"DriverStandings"`
			} `json:"StandingsLists"`
		} `json:"StandingsTable"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	winners := make(map[int]string)
	for _, list := range data.StandingsTable.StandingsLists {
		year, _ := strconv.Atoi(list.Season)
		for _, s := range list.DriverStandings {
			if s.Position == "1" {
				winners[year] = s.Driver.DriverID
				break
			}
		}
	}
	return winners, nil
}
