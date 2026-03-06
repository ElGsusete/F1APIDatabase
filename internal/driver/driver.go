package driver

// Driver represents an F1 driver as stored in MongoDB and exposed by the API.
type Driver struct {
	ID            string `json:"id" bson:"_id"`
	Name          string `json:"name" bson:"name"`
	FirstTeam     string `json:"firstTeam" bson:"firstTeam"`
	LastTeam      string `json:"lastTeam" bson:"lastTeam"`
	Country       string `json:"country" bson:"country"`
	Number        int    `json:"number" bson:"number"`
	DebutYear     int    `json:"debutYear" bson:"debutYear"`
	Championships int    `json:"championships" bson:"championships"`
	Races         int    `json:"races" bson:"races"`
	RaceWins      int    `json:"raceWins" bson:"raceWins"`
	Podiums       int    `json:"podiums" bson:"podiums"`
}
