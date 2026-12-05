package models

import "time"

type Turn struct {
	ID              int64      `json:"id"`
	GameID          int64      `json:"game_id"`
	TurnNo          int        `json:"turn_no"`
	OrderDeadlineAt *time.Time `json:"order_deadline_at"`
	ReleasedAt      *time.Time `json:"released_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type WorldGalaxy struct {
	GameID      int64 `json:"game_id"`
	TurnNo      int   `json:"turn_no"`
	TurnNumber  int   `json:"turn_number"`
	NumSpecies  int   `json:"num_species"`
	DNumSpecies int   `json:"d_num_species"`
	Radius      int   `json:"radius"`
}

type WorldSystem struct {
	GameID     int64 `json:"game_id"`
	X          int   `json:"x"`
	Y          int   `json:"y"`
	Z          int   `json:"z"`
	StarType   int   `json:"star_type"`
	Color      int   `json:"color"`
	Size       int   `json:"size"`
	HomeSystem int   `json:"home_system"`
	WormHere   int   `json:"worm_here"`
	WormX      int   `json:"worm_x"`
	WormY      int   `json:"worm_y"`
	WormZ      int   `json:"worm_z"`
	Message    int   `json:"message"`
}

type WorldPlanet struct {
	GameID           int64 `json:"game_id"`
	X                int   `json:"x"`
	Y                int   `json:"y"`
	Z                int   `json:"z"`
	Orbit            int   `json:"orbit"`
	TurnNo           int   `json:"turn_no"`
	TemperatureClass int   `json:"temperature_class"`
	PressureClass    int   `json:"pressure_class"`
	Special          int   `json:"special"`
	Diameter         int   `json:"diameter"`
	Gravity          int   `json:"gravity"`
	MiningDifficulty int   `json:"mining_difficulty"`
	MDIncrease       int   `json:"md_increase"`
	EconEfficiency   int   `json:"econ_efficiency"`
	Message          int   `json:"message"`
}

type WorldPlanetGas struct {
	GameID  int64 `json:"game_id"`
	X       int   `json:"x"`
	Y       int   `json:"y"`
	Z       int   `json:"z"`
	Orbit   int   `json:"orbit"`
	Slot    int   `json:"slot"`
	TurnNo  int   `json:"turn_no"`
	Gas     int   `json:"gas"`
	Percent int   `json:"percent"`
}

type WorldTemplatePlanet struct {
	GameID           int64 `json:"game_id"`
	NumPlanets       int   `json:"num_planets"`
	Orbit            int   `json:"orbit"`
	TemperatureClass int   `json:"temperature_class"`
	PressureClass    int   `json:"pressure_class"`
	Special          int   `json:"special"`
	Diameter         int   `json:"diameter"`
	Gravity          int   `json:"gravity"`
	MiningDifficulty int   `json:"mining_difficulty"`
	MDIncrease       int   `json:"md_increase"`
	EconEfficiency   int   `json:"econ_efficiency"`
	Message          int   `json:"message"`
}

type WorldTemplatePlanetGas struct {
	GameID     int64 `json:"game_id"`
	NumPlanets int   `json:"num_planets"`
	Orbit      int   `json:"orbit"`
	Slot       int   `json:"slot"`
	Gas        int   `json:"gas"`
	Percent    int   `json:"percent"`
}
