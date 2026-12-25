package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	TechMI = 0
	TechMA = 1
	TechML = 2
	TechGV = 3
	TechLS = 4
	TechBI = 5

	DefaultStartingMI = 10
	DefaultStartingMA = 10
	DefaultStartingML = 3
	DefaultStartingGV = 4
	DefaultStartingLS = 4
	DefaultStartingBI = 4
)

type Species struct {
	model.Model

	ID        int64     `json:"id"`
	GameID    int64     `json:"game_id"`
	UserID    *int64    `json:"user_id"`
	SpeciesNo *int      `json:"species_no"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Species) TableName() string {
	return "species"
}

type WorldSpecies struct {
	GameID           int64  `json:"game_id"`
	SpeciesID        int64  `json:"species_id"`
	TurnNo           int    `json:"turn_no"`
	Name             string `json:"name"`
	GovtName         string `json:"govt_name"`
	GovtType         string `json:"govt_type"`
	X                int    `json:"x"`
	Y                int    `json:"y"`
	Z                int    `json:"z"`
	PN               int    `json:"pn"`
	RequiredGas      int    `json:"required_gas"`
	RequiredGasMin   int    `json:"required_gas_min"`
	RequiredGasMax   int    `json:"required_gas_max"`
	AutoOrders       int    `json:"auto_orders"`
	HPOriginalBase   int    `json:"hp_original_base"`
	EconUnits        int    `json:"econ_units"`
	FleetCost        int    `json:"fleet_cost"`
	FleetPercentCost int    `json:"fleet_percent_cost"`
	NumNamplas       int    `json:"num_namplas"`
	NumShips         int    `json:"num_ships"`
}

type WorldSpeciesTech struct {
	GameID    int64 `json:"game_id"`
	SpeciesID int64 `json:"species_id"`
	Tech      int   `json:"tech"`
	TurnNo    int   `json:"turn_no"`
	Level     int   `json:"level"`
	InitLevel int   `json:"init_level"`
	Knowledge int   `json:"knowledge"`
	EPs       int   `json:"eps"`
}

type WorldSpeciesNeutralGas struct {
	GameID    int64 `json:"game_id"`
	SpeciesID int64 `json:"species_id"`
	Slot      int   `json:"slot"`
	TurnNo    int   `json:"turn_no"`
	Gas       int   `json:"gas"`
}

type WorldSpeciesPoisonGas struct {
	GameID    int64 `json:"game_id"`
	SpeciesID int64 `json:"species_id"`
	Slot      int   `json:"slot"`
	TurnNo    int   `json:"turn_no"`
	Gas       int   `json:"gas"`
}

type WorldNampla struct {
	GameID       int64  `json:"game_id"`
	SpeciesID    int64  `json:"species_id"`
	Idx          int    `json:"idx"`
	TurnNo       int    `json:"turn_no"`
	Name         string `json:"name"`
	X            int    `json:"x"`
	Y            int    `json:"y"`
	Z            int    `json:"z"`
	PN           int    `json:"pn"`
	Status       int    `json:"status"`
	Hiding       int    `json:"hiding"`
	Hidden       int    `json:"hidden"`
	SiegeEff     int    `json:"siege_eff"`
	Shipyards    int    `json:"shipyards"`
	IUsNeeded    int    `json:"ius_needed"`
	AUsNeeded    int    `json:"aus_needed"`
	AutoIUs      int    `json:"auto_ius"`
	AutoAUs      int    `json:"auto_aus"`
	IUsToInstall int    `json:"ius_to_install"`
	AUsToInstall int    `json:"aus_to_install"`
	MIBase       int    `json:"mi_base"`
	MABase       int    `json:"ma_base"`
	PopUnits     int    `json:"pop_units"`
	UseOnAmbush  int    `json:"use_on_ambush"`
	Message      int    `json:"message"`
	Special      int    `json:"special"`
}

func EditSpecies(game *Game, species *Species) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if species.GameID != game.ID {
			return auth.DenyAsNotFound()
		}
		if species.UserID == nil || *species.UserID != user.ID {
			return auth.Deny("You are not assigned to this species.")
		}
		if game.IsLaunched() {
			return auth.Deny("Species configuration is locked after the game launches.")
		}

		locked, err := IsTurnZeroLocked(ctx, game.ID)
		if err != nil {
			return err
		}
		if locked {
			return auth.Deny("Species configuration is locked while Turn 0 is being processed.")
		}

		return nil
	}
}

type Turn struct {
	model.Model

	ID              int64      `json:"id"`
	GameID          int64      `json:"game_id"`
	TurnNo          int        `json:"turn_no"`
	Seed            *string    `json:"seed"`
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

type WorldSpeciesAlly struct {
	GameID    int64 `json:"game_id"`
	SpeciesID int64 `json:"species_id"`
	AllyID    int64 `json:"ally_id"`
	TurnNo    int   `json:"turn_no"`
	IsActive  bool  `json:"is_active"`
}

type WorldSpeciesEnemy struct {
	GameID    int64 `json:"game_id"`
	SpeciesID int64 `json:"species_id"`
	EnemyID   int64 `json:"enemy_id"`
	TurnNo    int   `json:"turn_no"`
	IsActive  bool  `json:"is_active"`
}

type WorldNamplaItem struct {
	GameID    int64 `json:"game_id"`
	SpeciesID int64 `json:"species_id"`
	Idx       int   `json:"idx"`
	Item      int   `json:"item"`
	TurnNo    int   `json:"turn_no"`
	Quantity  int   `json:"quantity"`
}

type WorldShip struct {
	GameID             int64  `json:"game_id"`
	SpeciesID          int64  `json:"species_id"`
	Idx                int    `json:"idx"`
	TurnNo             int    `json:"turn_no"`
	Name               string `json:"name"`
	X                  int    `json:"x"`
	Y                  int    `json:"y"`
	Z                  int    `json:"z"`
	PN                 int    `json:"pn"`
	Status             int    `json:"status"`
	ShipType           int    `json:"ship_type"`
	DestX              int    `json:"dest_x"`
	DestY              int    `json:"dest_y"`
	DestZ              int    `json:"dest_z"`
	JustJumped         int    `json:"just_jumped"`
	ArrivedViaWormhole int    `json:"arrived_via_wormhole"`
	Class              int    `json:"class"`
	Tonnage            int    `json:"tonnage"`
	Age                int    `json:"age"`
	RemainingCost      int    `json:"remaining_cost"`
	LoadingPoint       int    `json:"loading_point"`
	UnloadingPoint     int    `json:"unloading_point"`
	Special            int    `json:"special"`
}

type WorldShipItem struct {
	GameID    int64 `json:"game_id"`
	SpeciesID int64 `json:"species_id"`
	Idx       int   `json:"idx"`
	Item      int   `json:"item"`
	TurnNo    int   `json:"turn_no"`
	Quantity  int   `json:"quantity"`
}

type WorldSpeciesLog struct {
	GameID    int64  `json:"game_id"`
	SpeciesID int64  `json:"species_id"`
	TurnNo    int    `json:"turn_no"`
	Text      string `json:"text"`
}

type WorldMessage struct {
	GameID int64  `json:"game_id"`
	Number int    `json:"number"`
	TurnNo int    `json:"turn_no"`
	Text   string `json:"text"`
}

type WorldTransaction struct {
	GameID    int64  `json:"game_id"`
	TurnNo    int    `json:"turn_no"`
	Seq       int    `json:"seq"`
	Type      int    `json:"type"`
	Donor     int    `json:"donor"`
	Recipient int    `json:"recipient"`
	Value     int    `json:"value"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Z         int    `json:"z"`
	PN        int    `json:"pn"`
	Number1   int    `json:"number1"`
	Name1     string `json:"name1"`
	Number2   int    `json:"number2"`
	Name2     string `json:"name2"`
	Number3   int    `json:"number3"`
	Name3     string `json:"name3"`
}

type WorldLocation struct {
	GameID    int64 `json:"game_id"`
	TurnNo    int   `json:"turn_no"`
	Seq       int   `json:"seq"`
	SpeciesID int64 `json:"species_id"`
	X         int   `json:"x"`
	Y         int   `json:"y"`
	Z         int   `json:"z"`
}

type WorldReport struct {
	GameID    int64  `json:"game_id"`
	TurnNo    int    `json:"turn_no"`
	SpeciesID int64  `json:"species_id"`
	Body      string `json:"body"`
}

type KnowledgeSystemVisit struct {
	GameID    int64  `json:"game_id"`
	SpeciesID int64  `json:"species_id"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Z         int    `json:"z"`
	TurnNo    int    `json:"turn_no"`
	Seq       int    `json:"seq"`
	Source    string `json:"source"`
}

type KnowledgeSpeciesContact struct {
	GameID    int64  `json:"game_id"`
	SpeciesID int64  `json:"species_id"`
	ContactID int64  `json:"contact_id"`
	TurnNo    int    `json:"turn_no"`
	Seq       int    `json:"seq"`
	Source    string `json:"source"`
}
