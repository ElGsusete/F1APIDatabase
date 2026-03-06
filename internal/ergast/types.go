package ergast

// Ergast driver as returned by the API.
type Driver struct {
	DriverID        string `json:"driverId"`
	Code            string `json:"code"`
	URL             string `json:"url"`
	PermanentNumber string `json:"permanentNumber"`
	GivenName       string `json:"givenName"`
	FamilyName      string `json:"familyName"`
	DateOfBirth     string `json:"dateOfBirth"`
	Nationality     string `json:"nationality"`
}

// Constructor (team) as returned by the API.
type Constructor struct {
	ConstructorID string `json:"constructorId"`
	URL          string `json:"url"`
	Name         string `json:"name"`
	Nationality  string `json:"nationality"`
}

// Race result row for a driver.
type Result struct {
	Number       string       `json:"number"`
	Position     string       `json:"position"`
	PositionText string       `json:"positionText"`
	Points       string       `json:"points"`
	Driver       Driver       `json:"Driver"`
	Constructor  Constructor  `json:"Constructor"`
	Grid         string       `json:"grid"`
	Laps         string       `json:"laps"`
	Status       string       `json:"status"`
	Time         *ResultTime  `json:"Time,omitempty"`
	FastestLap   *FastestLap  `json:"FastestLap,omitempty"`
	Race         RaceInfo     `json:"Race"`
}

type ResultTime struct {
	Millis string `json:"millis"`
	Time   string `json:"time"`
}

type FastestLap struct {
	Rank         string `json:"rank"`
	Lap          string `json:"lap"`
	Time         string `json:"time"`
	AverageSpeed struct {
		Units string `json:"units"`
		Speed string `json:"speed"`
	} `json:"AverageSpeed"`
}

type RaceInfo struct {
	Season string `json:"season"`
	Round  string `json:"round"`
	URL    string `json:"url"`
	Name   string `json:"name"`
	Date   string `json:"date"`
	Time   string `json:"time"`
}

// Driver standing row (e.g. champion for position 1).
type DriverStanding struct {
	Position     string `json:"position"`
	PositionText string `json:"positionText"`
	Points       string `json:"points"`
	Wins         string `json:"wins"`
	Driver       Driver `json:"Driver"`
}
