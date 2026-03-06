package ergast

import "encoding/json"

// AllDrivers fetches all drivers with pagination. Calls fn with each page of drivers;
// if fn returns false, iteration stops. Returns total count from last page.
func (c *Client) AllDrivers(fn func([]Driver) bool) error {
	limit := 1000
	offset := 0
	for {
		body, err := c.Get("/drivers", limit, offset)
		if err != nil {
			return err
		}
		var data struct {
			DriverTable struct {
				Drivers []Driver `json:"Drivers"`
			} `json:"DriverTable"`
			Total string `json:"total"`
		}
		if err := json.Unmarshal(body, &data); err != nil {
			return err
		}
		if len(data.DriverTable.Drivers) == 0 {
			break
		}
		if !fn(data.DriverTable.Drivers) {
			break
		}
		offset += len(data.DriverTable.Drivers)
		if offset >= 1000 && len(data.DriverTable.Drivers) < limit {
			break
		}
	}
	return nil
}
