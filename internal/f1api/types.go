package f1api

import (
	"encoding/json"
	"strconv"
)

// flexString unmarshals from JSON string or number (API sometimes returns season as number).
type flexString string

func (s *flexString) UnmarshalJSON(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if data[0] == '"' {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		*s = flexString(str)
		return nil
	}
	var n int
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	*s = flexString(strconv.Itoa(n))
	return nil
}

// DriverInfo from api/drivers or api/[year]/drivers.
type DriverInfo struct {
	DriverID    string `json:"driverId"`
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	Nationality string `json:"nationality"`
	Birthday    string `json:"birthday"`
	Number      int    `json:"number"`
	ShortName   string `json:"shortName"`
	URL         string `json:"url"`
	TeamID      string `json:"teamId,omitempty"`
}

// DriverYearResponse from api/[year]/drivers/[driverId].
type DriverYearResponse struct {
	Season  flexString    `json:"season"` // API puede devolver string o number
	Driver  DriverInfo    `json:"driver"`
	Team    TeamInfo      `json:"team"`
	Results []YearResult  `json:"results"`
}

// TeamInfo from driver-year or championship response.
type TeamInfo struct {
	TeamID                   string `json:"teamId"`
	TeamName                 string `json:"teamName"`
	TeamNationality          string `json:"teamNationality,omitempty"`
	Country                  string `json:"country,omitempty"`
	FirstAppeareance         int    `json:"firstAppeareance,omitempty"`
	FirstAppareanceAlt       int    `json:"firstAppareance,omitempty"`
	ConstructorsChampionships *int   `json:"constructorsChampionships,omitempty"`
	DriversChampionships     *int   `json:"driversChampionships,omitempty"`
	URL                      string `json:"url,omitempty"`
}

// YearResult one race result in a driver's year response.
type YearResult struct {
	Race   RaceInfo   `json:"race"`
	Result RaceResult `json:"result"`
}

// RaceInfo minimal race info.
type RaceInfo struct {
	RaceID string `json:"raceId"`
	Name   string `json:"name"`
	Round  int    `json:"round"`
	Date   string `json:"date"`
}

// RaceResult finishing position etc.
type RaceResult struct {
	FinishingPosition int     `json:"finishingPosition"`
	GridPosition      int     `json:"gridPosition"`
	PointsObtained   float64 `json:"pointsObtained"`
	Retired           *bool   `json:"retired"`
}

// ChampionshipEntry from api/[year]/drivers-championship.
type ChampionshipEntry struct {
	DriverID string     `json:"driverId"`
	Position int        `json:"position"`
	Driver   DriverInfo `json:"driver"`
	Team     TeamInfo   `json:"team"`
}
