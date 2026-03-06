package ergast

import "encoding/json"

// ConstructorsMap fetches all constructors and returns a map constructorId -> name.
func (c *Client) ConstructorsMap() (map[string]string, error) {
	body, err := c.Get("/constructors", 500, 0)
	if err != nil {
		return nil, err
	}
	var data struct {
		ConstructorTable struct {
			Constructors []Constructor `json:"Constructors"`
		} `json:"ConstructorTable"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	m := make(map[string]string)
	for _, co := range data.ConstructorTable.Constructors {
		m[co.ConstructorID] = co.Name
	}
	return m, nil
}
