package f1api

import (
	"encoding/json"
	"strconv"
)

// ChampionshipWinners returns map: year -> driverId of the champion.
func (c *Client) ChampionshipWinners(seasons []int) (map[int]string, error) {
	winners := make(map[int]string)
	for _, year := range seasons {
		path := "/api/" + strconv.Itoa(year) + "/drivers-championship"
		body, err := c.Get(path, 100, 0)
		if err != nil {
			return nil, err
		}
		var data struct {
			DriversChampionship []ChampionshipEntry `json:"drivers_championship"`
		}
		if err := json.Unmarshal(body, &data); err != nil {
			return nil, err
		}
		for _, e := range data.DriversChampionship {
			if e.Position == 1 {
				winners[year] = e.DriverID
				break
			}
		}
	}
	return winners, nil
}
