package f1api

import (
	"encoding/json"
	"strconv"
)

// DriversForYear returns all drivers who participated in the given year (paginated).
func (c *Client) DriversForYear(year int, limit, offset int) ([]DriverInfo, int, error) {
	path := "/api/" + strconv.Itoa(year) + "/drivers"
	body, err := c.Get(path, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	var data struct {
		Drivers []DriverInfo `json:"drivers"`
		Total   int          `json:"total"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, 0, err
	}
	return data.Drivers, data.Total, nil
}

// DriverYears builds a map: driverId -> list of years they participated.
// Also returns the best-known driver info (name, surname, etc.) per driverId.
func (c *Client) DriverYears(seasons []int) (map[string][]int, map[string]DriverInfo, error) {
	byID := make(map[string][]int)
	info := make(map[string]DriverInfo)
	for _, year := range seasons {
		offset := 0
		limit := 50
		for {
			drivers, total, err := c.DriversForYear(year, limit, offset)
			if err != nil {
				return nil, nil, err
			}
			for _, d := range drivers {
				byID[d.DriverID] = append(byID[d.DriverID], year)
				if _, ok := info[d.DriverID]; !ok {
					info[d.DriverID] = d
				}
			}
			offset += len(drivers)
			if offset >= total || len(drivers) == 0 {
				break
			}
		}
	}
	return byID, info, nil
}
