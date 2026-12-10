package actions

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/engine/galaxy"
	"app/models"
)

var (
	ErrGalaxyNotCommitted     = errors.New("commit the galaxy before assigning players to species")
	ErrGameLaunched           = errors.New("game has already launched")
	ErrTurnLocked             = errors.New("turn 0 is locked for processing")
	ErrSpeciesNotFound        = errors.New("species not found in this game")
	ErrSpeciesAlreadyAssigned = errors.New("species has already been assigned")
	ErrSpeciesNotAssigned     = errors.New("species has not been assigned a homeworld yet")
	ErrPlayerNotEligible      = errors.New("selected user is not a player in this game")
	ErrPlayerAlreadyAssigned  = errors.New("selected player is already assigned to a species")
	ErrHomeSystemUnavailable  = errors.New("selected star system is not an unclaimed potential home system")
	ErrNoUnclaimedHomeSystems = errors.New("no unclaimed potential home systems remain")
	ErrSpeciesNameTaken       = errors.New("another species in this game already uses that name")
	ErrTechPointsExceeded     = errors.New("starting tech levels ML + GV + LS + BI may not exceed 15")
)

type SpeciesTechLevels struct {
	MI int `json:"mi"`
	MA int `json:"ma"`
	ML int `json:"ml"`
	GV int `json:"gv"`
	LS int `json:"ls"`
	BI int `json:"bi"`
}

type SpeciesRosterItem struct {
	ID             int64             `json:"id"`
	SpeciesNo      int               `json:"species_no"`
	UserID         *int64            `json:"user_id"`
	User           *models.User      `json:"user"`
	Assigned       bool              `json:"assigned"`
	Name           string            `json:"name"`
	GovtName       string            `json:"govt_name"`
	GovtType       string            `json:"govt_type"`
	HomeworldName  string            `json:"homeworld_name"`
	X              int               `json:"x"`
	Y              int               `json:"y"`
	Z              int               `json:"z"`
	PN             int               `json:"pn"`
	RequiredGas    int               `json:"required_gas"`
	RequiredGasMin int               `json:"required_gas_min"`
	RequiredGasMax int               `json:"required_gas_max"`
	NeutralGases   []int             `json:"neutral_gases"`
	PoisonGases    []int             `json:"poison_gases"`
	MIBase         int               `json:"mi_base"`
	MABase         int               `json:"ma_base"`
	HPOriginalBase int               `json:"hp_original_base"`
	PopUnits       int               `json:"pop_units"`
	Shipyards      int               `json:"shipyards"`
	Techs          SpeciesTechLevels `json:"techs"`
}

type UnclaimedHomeSystem struct {
	X           int `json:"x"`
	Y           int `json:"y"`
	Z           int `json:"z"`
	StarType    int `json:"star_type"`
	Color       int `json:"color"`
	Size        int `json:"size"`
	PlanetCount int `json:"planet_count"`
}

type SpeciesAssignmentPreview struct {
	SpeciesID      int64               `json:"species_id"`
	SpeciesNo      int                 `json:"species_no"`
	SpeciesName    string              `json:"species_name"`
	UserID         int64               `json:"user_id"`
	UserName       string              `json:"user_name"`
	UserEmail      string              `json:"user_email"`
	Seed           string              `json:"seed"`
	SelectionMode  string              `json:"selection_mode"`
	System         UnclaimedHomeSystem `json:"system"`
	HomeOrbit      int                 `json:"home_orbit"`
	Planets        []GalaxyPlanetView  `json:"planets"`
	RequiredGas    int                 `json:"required_gas"`
	RequiredGasMin int                 `json:"required_gas_min"`
	RequiredGasMax int                 `json:"required_gas_max"`
	NeutralGases   []int               `json:"neutral_gases"`
	PoisonGases    []int               `json:"poison_gases"`
	MIBase         int                 `json:"mi_base"`
	MABase         int                 `json:"ma_base"`
	HPOriginalBase int                 `json:"hp_original_base"`
	PopUnits       int                 `json:"pop_units"`
	Shipyards      int                 `json:"shipyards"`
}

type PreviewSpeciesAssignmentParams struct {
	UserID        int64
	SelectionMode string
	X             *int
	Y             *int
	Z             *int
	Seed          string
}

type AcceptSpeciesAssignmentParams struct {
	UserID int64
	X      int
	Y      int
	Z      int
	Seed   string
}

type UpdateSpeciesProfileInput struct {
	Name          string
	GovtName      string
	GovtType      string
	HomeworldName string
	ML            int
	GV            int
	LS            int
	BI            int
}

func LoadGameSpeciesOverview(ctx context.Context, game *models.Game) ([]SpeciesRosterItem, []models.User, []UnclaimedHomeSystem, error) {
	speciesList, err := model.Query[models.Species]().
		With("user").
		WhereEq("game_id", game.ID).
		OrderBy("species_no").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("load game species: %w", err)
	}

	worldSpeciesRows, err := db.Table("world_species").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		Get[models.WorldSpecies](ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("load world species: %w", err)
	}
	wsByID := make(map[int64]models.WorldSpecies, len(worldSpeciesRows))
	claimedCoords := make(map[systemCoord]bool, len(worldSpeciesRows))
	for _, ws := range worldSpeciesRows {
		wsByID[ws.SpeciesID] = ws
		if ws.PN > 0 {
			claimedCoords[systemCoord{x: ws.X, y: ws.Y, z: ws.Z}] = true
		}
	}

	neutralRows, err := db.Table("world_species_neutral_gases").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		OrderBy("slot").
		Get[models.WorldSpeciesNeutralGas](ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("load neutral gases: %w", err)
	}
	neutralByID := make(map[int64][]int, len(speciesList))
	for _, g := range neutralRows {
		neutralByID[g.SpeciesID] = append(neutralByID[g.SpeciesID], g.Gas)
	}

	poisonRows, err := db.Table("world_species_poison_gases").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		OrderBy("slot").
		Get[models.WorldSpeciesPoisonGas](ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("load poison gases: %w", err)
	}
	poisonByID := make(map[int64][]int, len(speciesList))
	for _, g := range poisonRows {
		poisonByID[g.SpeciesID] = append(poisonByID[g.SpeciesID], g.Gas)
	}

	techRows, err := db.Table("world_species_techs").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		Get[models.WorldSpeciesTech](ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("load species techs: %w", err)
	}
	techsByID := make(map[int64]SpeciesTechLevels, len(speciesList))
	for _, t := range techRows {
		levels := techsByID[t.SpeciesID]
		switch t.Tech {
		case models.TechMI:
			levels.MI = t.Level
		case models.TechMA:
			levels.MA = t.Level
		case models.TechML:
			levels.ML = t.Level
		case models.TechGV:
			levels.GV = t.Level
		case models.TechLS:
			levels.LS = t.Level
		case models.TechBI:
			levels.BI = t.Level
		}
		techsByID[t.SpeciesID] = levels
	}

	namplaRows, err := db.Table("world_namplas").
		WhereEq("game_id", game.ID).
		WhereEq("idx", 0).
		WhereEq("turn_no", 0).
		Get[models.WorldNampla](ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("load homeworld namplas: %w", err)
	}
	namplaByID := make(map[int64]models.WorldNampla, len(namplaRows))
	for _, n := range namplaRows {
		namplaByID[n.SpeciesID] = n
	}

	assignedUserIDs := make(map[int64]bool, len(speciesList))
	roster := make([]SpeciesRosterItem, 0, len(speciesList))
	for _, sp := range speciesList {
		if sp.UserID != nil {
			assignedUserIDs[*sp.UserID] = true
		}

		ws := wsByID[sp.ID]
		nampla := namplaByID[sp.ID]
		neutral := neutralByID[sp.ID]
		if neutral == nil {
			neutral = []int{}
		}
		poison := poisonByID[sp.ID]
		if poison == nil {
			poison = []int{}
		}
		speciesNo := 0
		if sp.SpeciesNo != nil {
			speciesNo = *sp.SpeciesNo
		}

		roster = append(roster, SpeciesRosterItem{
			ID:             sp.ID,
			SpeciesNo:      speciesNo,
			UserID:         sp.UserID,
			User:           sp.User,
			Assigned:       sp.UserID != nil && ws.PN > 0,
			Name:           ws.Name,
			GovtName:       ws.GovtName,
			GovtType:       ws.GovtType,
			HomeworldName:  nampla.Name,
			X:              ws.X,
			Y:              ws.Y,
			Z:              ws.Z,
			PN:             ws.PN,
			RequiredGas:    ws.RequiredGas,
			RequiredGasMin: ws.RequiredGasMin,
			RequiredGasMax: ws.RequiredGasMax,
			NeutralGases:   neutral,
			PoisonGases:    poison,
			MIBase:         nampla.MIBase,
			MABase:         nampla.MABase,
			HPOriginalBase: ws.HPOriginalBase,
			PopUnits:       nampla.PopUnits,
			Shipyards:      nampla.Shipyards,
			Techs:          techsByID[sp.ID],
		})
	}

	members, err := model.Query[models.GameUser]().
		With("user").
		WhereEq("game_id", game.ID).
		WhereEq("role", models.GameRolePlayer).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("load game players: %w", err)
	}

	unassignedPlayers := make([]models.User, 0, len(members))
	for _, m := range members {
		if m.User == nil || assignedUserIDs[m.UserID] {
			continue
		}
		unassignedPlayers = append(unassignedPlayers, *m.User)
	}

	unclaimedSystems, err := loadUnclaimedHomeSystems(ctx, game.ID, claimedCoords)
	if err != nil {
		return nil, nil, nil, err
	}

	return roster, unassignedPlayers, unclaimedSystems, nil
}

func FindPlayerSpecies(ctx context.Context, gameID, userID int64) (*models.Species, error) {
	sp, err := model.Query[models.Species]().
		WhereEq("game_id", gameID).
		WhereEq("user_id", userID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("find player species: %w", err)
	}

	return &sp, nil
}

func LoadSpeciesDetail(ctx context.Context, game *models.Game, species *models.Species) (*SpeciesRosterItem, *GalaxySystemView, error) {
	if species.GameID != game.ID {
		return nil, nil, ErrSpeciesNotFound
	}

	roster, _, _, err := LoadGameSpeciesOverview(ctx, game)
	if err != nil {
		return nil, nil, err
	}

	var item *SpeciesRosterItem
	for i := range roster {
		if roster[i].ID == species.ID {
			item = &roster[i]
			break
		}
	}
	if item == nil {
		return nil, nil, ErrSpeciesNotFound
	}
	if !item.Assigned {
		return item, nil, nil
	}

	sys, err := db.Table("world_systems").
		WhereEq("game_id", game.ID).
		WhereEq("x", item.X).
		WhereEq("y", item.Y).
		WhereEq("z", item.Z).
		First[models.WorldSystem](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load home system: %w", err)
	}

	planets, err := db.Table("world_planets").
		WhereEq("game_id", game.ID).
		WhereEq("x", item.X).
		WhereEq("y", item.Y).
		WhereEq("z", item.Z).
		WhereEq("turn_no", 0).
		OrderBy("orbit").
		Get[models.WorldPlanet](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load home system planets: %w", err)
	}

	gases, err := db.Table("world_planet_gases").
		WhereEq("game_id", game.ID).
		WhereEq("x", item.X).
		WhereEq("y", item.Y).
		WhereEq("z", item.Z).
		WhereEq("turn_no", 0).
		OrderBy("orbit").
		OrderBy("slot").
		Get[models.WorldPlanetGas](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load home system gases: %w", err)
	}

	gasesByOrbit := make(map[int][]models.WorldPlanetGas, len(planets))
	for _, g := range gases {
		gasesByOrbit[g.Orbit] = append(gasesByOrbit[g.Orbit], g)
	}

	planetViews := make([]GalaxyPlanetView, len(planets))
	for i, p := range planets {
		pg := gasesByOrbit[p.Orbit]
		if pg == nil {
			pg = []models.WorldPlanetGas{}
		}
		planetViews[i] = GalaxyPlanetView{
			WorldPlanet: p,
			Gases:       pg,
		}
	}

	return item, &GalaxySystemView{
		WorldSystem: sys,
		Planets:     planetViews,
	}, nil
}

func PreviewSpeciesAssignment(ctx context.Context, game *models.Game, species *models.Species, params PreviewSpeciesAssignmentParams) (*SpeciesAssignmentPreview, error) {
	if err := checkAssignmentGameState(ctx, game); err != nil {
		return nil, err
	}

	ws, err := checkSpeciesAssignable(ctx, game.ID, species)
	if err != nil {
		return nil, err
	}

	player, err := checkPlayerAssignable(ctx, game.ID, params.UserID)
	if err != nil {
		return nil, err
	}

	claimedCoords, err := loadClaimedHomeCoords(ctx, game.ID)
	if err != nil {
		return nil, err
	}
	unclaimed, err := loadUnclaimedHomeSystems(ctx, game.ID, claimedCoords)
	if err != nil {
		return nil, err
	}
	if len(unclaimed) == 0 {
		return nil, ErrNoUnclaimedHomeSystems
	}

	mode := params.SelectionMode
	if mode != "random" {
		mode = "direct"
	}

	var target UnclaimedHomeSystem
	if mode == "random" {
		target = unclaimed[randomIndex(len(unclaimed))]
	} else {
		if params.X == nil || params.Y == nil || params.Z == nil {
			return nil, ErrHomeSystemUnavailable
		}
		found := false
		for _, sys := range unclaimed {
			if sys.X == *params.X && sys.Y == *params.Y && sys.Z == *params.Z {
				target = sys
				found = true
				break
			}
		}
		if !found {
			return nil, ErrHomeSystemUnavailable
		}
	}

	seedStr := strings.TrimSpace(params.Seed)
	if seedStr == "" {
		seedStr = RandomGalaxySeed()
	}
	seed, err := strconv.ParseUint(seedStr, 10, 64)
	if err != nil || seed == 0 {
		return nil, galaxy.ErrSeedZero
	}

	tplPlanets, err := loadEngineTemplatePlanets(ctx, game.ID, target.PlanetCount)
	if err != nil {
		return nil, err
	}

	mi, ma, err := loadSpeciesStartingEconomyTechs(ctx, game.ID, species.ID)
	if err != nil {
		return nil, err
	}

	computed, err := galaxy.ComputeSpeciesHomeAssignment(seed, tplPlanets, mi, ma)
	if err != nil {
		return nil, err
	}

	planetViews := make([]GalaxyPlanetView, len(computed.Planets))
	for i, p := range computed.Planets {
		gasViews := make([]models.WorldPlanetGas, len(p.Gases))
		for gi, g := range p.Gases {
			gasViews[gi] = models.WorldPlanetGas{
				GameID:  game.ID,
				X:       target.X,
				Y:       target.Y,
				Z:       target.Z,
				Orbit:   p.Orbit,
				Slot:    g.Slot,
				TurnNo:  0,
				Gas:     g.Gas,
				Percent: g.Percent,
			}
		}
		planetViews[i] = GalaxyPlanetView{
			WorldPlanet: models.WorldPlanet{
				GameID:           game.ID,
				X:                target.X,
				Y:                target.Y,
				Z:                target.Z,
				Orbit:            p.Orbit,
				TurnNo:           0,
				TemperatureClass: p.TemperatureClass,
				PressureClass:    p.PressureClass,
				Special:          p.Special,
				Diameter:         p.Diameter,
				Gravity:          p.Gravity,
				MiningDifficulty: p.MiningDifficulty,
				MDIncrease:       p.MDIncrease,
				EconEfficiency:   p.EconEfficiency,
				Message:          p.Message,
			},
			Gases: gasViews,
		}
	}

	speciesNo := 0
	if species.SpeciesNo != nil {
		speciesNo = *species.SpeciesNo
	}

	return &SpeciesAssignmentPreview{
		SpeciesID:      species.ID,
		SpeciesNo:      speciesNo,
		SpeciesName:    ws.Name,
		UserID:         player.ID,
		UserName:       player.Name,
		UserEmail:      player.Email,
		Seed:           strconv.FormatUint(seed, 10),
		SelectionMode:  mode,
		System:         target,
		HomeOrbit:      computed.HomeOrbit,
		Planets:        planetViews,
		RequiredGas:    computed.RequiredGas,
		RequiredGasMin: computed.RequiredGasMin,
		RequiredGasMax: computed.RequiredGasMax,
		NeutralGases:   computed.NeutralGases,
		PoisonGases:    computed.PoisonGases,
		MIBase:         computed.MIBase,
		MABase:         computed.MABase,
		HPOriginalBase: computed.HPOriginalBase,
		PopUnits:       computed.PopUnits,
		Shipyards:      computed.Shipyards,
	}, nil
}

func AcceptSpeciesAssignment(ctx context.Context, game *models.Game, species *models.Species, params AcceptSpeciesAssignmentParams) error {
	if err := checkAssignmentGameState(ctx, game); err != nil {
		return err
	}

	seed, err := strconv.ParseUint(strings.TrimSpace(params.Seed), 10, 64)
	if err != nil || seed == 0 {
		return galaxy.ErrSeedZero
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := checkSpeciesAssignable(ctx, game.ID, species); err != nil {
			return err
		}

		if _, err := checkPlayerAssignable(ctx, game.ID, params.UserID); err != nil {
			return err
		}

		claimedCoords, err := loadClaimedHomeCoords(ctx, game.ID)
		if err != nil {
			return err
		}
		if claimedCoords[systemCoord{x: params.X, y: params.Y, z: params.Z}] {
			return ErrHomeSystemUnavailable
		}

		sys, err := db.Table("world_systems").
			WhereEq("game_id", game.ID).
			WhereEq("x", params.X).
			WhereEq("y", params.Y).
			WhereEq("z", params.Z).
			First[models.WorldSystem](ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrHomeSystemUnavailable
			}
			return fmt.Errorf("load target home system: %w", err)
		}
		if sys.HomeSystem == 0 {
			return ErrHomeSystemUnavailable
		}

		planetCount, err := db.Table("world_planets").
			WhereEq("game_id", game.ID).
			WhereEq("x", params.X).
			WhereEq("y", params.Y).
			WhereEq("z", params.Z).
			WhereEq("turn_no", 0).
			Count(ctx)
		if err != nil {
			return fmt.Errorf("count system planets: %w", err)
		}

		tplPlanets, err := loadEngineTemplatePlanets(ctx, game.ID, int(planetCount))
		if err != nil {
			return err
		}

		mi, ma, err := loadSpeciesStartingEconomyTechs(ctx, game.ID, species.ID)
		if err != nil {
			return err
		}

		computed, err := galaxy.ComputeSpeciesHomeAssignment(seed, tplPlanets, mi, ma)
		if err != nil {
			return err
		}

		// 1. Link player to species.
		userID := params.UserID
		species.UserID = &userID
		if err := model.Save(ctx, species); err != nil {
			return fmt.Errorf("assign user to species: %w", err)
		}

		// 2. Replace Turn 0 planets and atmospheres for the home system with the varied template.
		if _, err := db.Table("world_planet_gases").
			WhereEq("game_id", game.ID).
			WhereEq("x", params.X).
			WhereEq("y", params.Y).
			WhereEq("z", params.Z).
			WhereEq("turn_no", 0).
			Delete(ctx); err != nil {
			return fmt.Errorf("clear home system gases: %w", err)
		}
		if _, err := db.Table("world_planets").
			WhereEq("game_id", game.ID).
			WhereEq("x", params.X).
			WhereEq("y", params.Y).
			WhereEq("z", params.Z).
			WhereEq("turn_no", 0).
			Delete(ctx); err != nil {
			return fmt.Errorf("clear home system planets: %w", err)
		}

		planetRows := make([]db.Values, 0, len(computed.Planets))
		gasRows := make([]db.Values, 0, len(computed.Planets)*4)
		for _, p := range computed.Planets {
			planetRows = append(planetRows, db.Values{
				"game_id":           game.ID,
				"x":                 params.X,
				"y":                 params.Y,
				"z":                 params.Z,
				"orbit":             p.Orbit,
				"turn_no":           0,
				"temperature_class": p.TemperatureClass,
				"pressure_class":    p.PressureClass,
				"special":           p.Special,
				"diameter":          p.Diameter,
				"gravity":           p.Gravity,
				"mining_difficulty": p.MiningDifficulty,
				"md_increase":       p.MDIncrease,
				"econ_efficiency":   p.EconEfficiency,
				"message":           p.Message,
			})
			for _, g := range p.Gases {
				gasRows = append(gasRows, db.Values{
					"game_id": game.ID,
					"x":       params.X,
					"y":       params.Y,
					"z":       params.Z,
					"orbit":   p.Orbit,
					"slot":    g.Slot,
					"turn_no": 0,
					"gas":     g.Gas,
					"percent": g.Percent,
				})
			}
		}
		if err := db.Table("world_planets").Insert(ctx, planetRows...); err != nil {
			return fmt.Errorf("insert home system planets: %w", err)
		}
		if len(gasRows) > 0 {
			if err := db.Table("world_planet_gases").Insert(ctx, gasRows...); err != nil {
				return fmt.Errorf("insert home system gases: %w", err)
			}
		}

		// 3. Update world_species with homeworld coordinates, required gas range, and economy.
		if _, err := db.Table("world_species").
			WhereEq("game_id", game.ID).
			WhereEq("species_id", species.ID).
			WhereEq("turn_no", 0).
			Update(ctx, db.Values{
				"x":                params.X,
				"y":                params.Y,
				"z":                params.Z,
				"pn":               computed.HomeOrbit,
				"required_gas":     computed.RequiredGas,
				"required_gas_min": computed.RequiredGasMin,
				"required_gas_max": computed.RequiredGasMax,
				"hp_original_base": computed.HPOriginalBase,
				"num_namplas":      1,
			}); err != nil {
			return fmt.Errorf("update world species: %w", err)
		}

		// 4. Insert neutral and poison gases.
		neutralRows := make([]db.Values, len(computed.NeutralGases))
		for i, g := range computed.NeutralGases {
			neutralRows[i] = db.Values{
				"game_id":    game.ID,
				"species_id": species.ID,
				"slot":       i + 1,
				"turn_no":    0,
				"gas":        g,
			}
		}
		if err := db.Table("world_species_neutral_gases").Insert(ctx, neutralRows...); err != nil {
			return fmt.Errorf("insert species neutral gases: %w", err)
		}

		poisonRows := make([]db.Values, len(computed.PoisonGases))
		for i, g := range computed.PoisonGases {
			poisonRows[i] = db.Values{
				"game_id":    game.ID,
				"species_id": species.ID,
				"slot":       i + 1,
				"turn_no":    0,
				"gas":        g,
			}
		}
		if err := db.Table("world_species_poison_gases").Insert(ctx, poisonRows...); err != nil {
			return fmt.Errorf("insert species poison gases: %w", err)
		}

		// 5. Create homeworld nampla (idx = 0).
		speciesNo := 0
		if species.SpeciesNo != nil {
			speciesNo = *species.SpeciesNo
		}
		if err := db.Table("world_namplas").Insert(ctx, db.Values{
			"game_id":        game.ID,
			"species_id":     species.ID,
			"idx":            0,
			"turn_no":        0,
			"name":           fmt.Sprintf("Homeworld %d", speciesNo),
			"x":              params.X,
			"y":              params.Y,
			"z":              params.Z,
			"pn":             computed.HomeOrbit,
			"status":         1,
			"hiding":         0,
			"hidden":         0,
			"siege_eff":      0,
			"shipyards":      computed.Shipyards,
			"ius_needed":     0,
			"aus_needed":     0,
			"auto_ius":       0,
			"auto_aus":       0,
			"ius_to_install": 0,
			"aus_to_install": 0,
			"mi_base":        computed.MIBase,
			"ma_base":        computed.MABase,
			"pop_units":      computed.PopUnits,
			"use_on_ambush":  0,
			"message":        0,
			"special":        0,
		}); err != nil {
			return fmt.Errorf("insert homeworld nampla: %w", err)
		}

		// 6. Record initial visit and scan of the home system for Turn 0.
		visitCount, err := db.Table("knowledge_system_visits").
			WhereEq("game_id", game.ID).
			WhereEq("turn_no", 0).
			Count(ctx)
		if err != nil {
			return fmt.Errorf("count turn 0 visits: %w", err)
		}
		if err := db.Table("knowledge_system_visits").Insert(ctx, db.Values{
			"game_id":    game.ID,
			"species_id": species.ID,
			"x":          params.X,
			"y":          params.Y,
			"z":          params.Z,
			"turn_no":    0,
			"seq":        int(visitCount) + 1,
			"source":     "setup",
		}); err != nil {
			return fmt.Errorf("insert home system visit: %w", err)
		}

		if err := db.Table("knowledge_system_scans").Insert(ctx, db.Values{
			"game_id":     game.ID,
			"species_id":  species.ID,
			"x":           params.X,
			"y":           params.Y,
			"z":           params.Z,
			"turn_no":     0,
			"seq":         1,
			"num_planets": len(computed.Planets),
			"worm_here":   sys.WormHere,
		}); err != nil {
			return fmt.Errorf("insert home system scan: %w", err)
		}

		scanPlanetRows := make([]db.Values, 0, len(computed.Planets))
		scanGasRows := make([]db.Values, 0, len(computed.Planets)*4)
		for _, p := range computed.Planets {
			scanPlanetRows = append(scanPlanetRows, db.Values{
				"game_id":           game.ID,
				"species_id":        species.ID,
				"x":                 params.X,
				"y":                 params.Y,
				"z":                 params.Z,
				"turn_no":           0,
				"seq":               1,
				"orbit":             p.Orbit,
				"diameter":          p.Diameter,
				"gravity":           p.Gravity,
				"temperature_class": p.TemperatureClass,
				"pressure_class":    p.PressureClass,
				"mining_difficulty": p.MiningDifficulty,
			})
			for _, g := range p.Gases {
				scanGasRows = append(scanGasRows, db.Values{
					"game_id":    game.ID,
					"species_id": species.ID,
					"x":          params.X,
					"y":          params.Y,
					"z":          params.Z,
					"turn_no":    0,
					"seq":        1,
					"orbit":      p.Orbit,
					"slot":       g.Slot,
					"gas":        g.Gas,
					"percent":    g.Percent,
				})
			}
		}
		if err := db.Table("knowledge_planet_scans").Insert(ctx, scanPlanetRows...); err != nil {
			return fmt.Errorf("insert home planet scans: %w", err)
		}
		if len(scanGasRows) > 0 {
			if err := db.Table("knowledge_planet_scan_gases").Insert(ctx, scanGasRows...); err != nil {
				return fmt.Errorf("insert home planet scan gases: %w", err)
			}
		}

		return nil
	})
}

func UpdateSpeciesProfile(ctx context.Context, game *models.Game, species *models.Species, input UpdateSpeciesProfileInput) error {
	if game.IsLaunched() {
		return ErrGameLaunched
	}
	locked, err := models.IsTurnZeroLocked(ctx, game.ID)
	if err != nil {
		return fmt.Errorf("check turn 0 lock: %w", err)
	}
	if locked {
		return ErrTurnLocked
	}
	if species.GameID != game.ID {
		return ErrSpeciesNotFound
	}
	if input.ML+input.GV+input.LS+input.BI > 15 {
		return ErrTechPointsExceeded
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		ws, err := db.Table("world_species").
			WhereEq("game_id", game.ID).
			WhereEq("species_id", species.ID).
			WhereEq("turn_no", 0).
			First[models.WorldSpecies](ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrSpeciesNotFound
			}
			return fmt.Errorf("load world species: %w", err)
		}
		if species.UserID == nil || ws.PN == 0 {
			return ErrSpeciesNotAssigned
		}

		existingNames, err := db.Table("world_species").
			WhereEq("game_id", game.ID).
			WhereEq("turn_no", 0).
			Get[models.WorldSpecies](ctx)
		if err != nil {
			return fmt.Errorf("check species name uniqueness: %w", err)
		}
		for _, other := range existingNames {
			if other.SpeciesID != species.ID && strings.EqualFold(other.Name, input.Name) {
				return ErrSpeciesNameTaken
			}
		}

		if _, err := db.Table("world_species").
			WhereEq("game_id", game.ID).
			WhereEq("species_id", species.ID).
			WhereEq("turn_no", 0).
			Update(ctx, db.Values{
				"name":      input.Name,
				"govt_name": input.GovtName,
				"govt_type": input.GovtType,
			}); err != nil {
			return fmt.Errorf("update species profile: %w", err)
		}

		if _, err := db.Table("world_namplas").
			WhereEq("game_id", game.ID).
			WhereEq("species_id", species.ID).
			WhereEq("idx", 0).
			WhereEq("turn_no", 0).
			Update(ctx, db.Values{
				"name": input.HomeworldName,
			}); err != nil {
			return fmt.Errorf("update homeworld name: %w", err)
		}

		editableTechs := []struct {
			tech  int
			level int
		}{
			{tech: models.TechML, level: input.ML},
			{tech: models.TechGV, level: input.GV},
			{tech: models.TechLS, level: input.LS},
			{tech: models.TechBI, level: input.BI},
		}
		for _, dt := range editableTechs {
			if _, err := db.Table("world_species_techs").
				WhereEq("game_id", game.ID).
				WhereEq("species_id", species.ID).
				WhereEq("tech", dt.tech).
				WhereEq("turn_no", 0).
				Update(ctx, db.Values{
					"level":      dt.level,
					"init_level": dt.level,
				}); err != nil {
				return fmt.Errorf("update tech %d: %w", dt.tech, err)
			}
		}

		return nil
	})
}

func checkAssignmentGameState(ctx context.Context, game *models.Game) error {
	if game.IsLaunched() {
		return ErrGameLaunched
	}
	if !game.IsGalaxyCommitted() {
		return ErrGalaxyNotCommitted
	}

	locked, err := models.IsTurnZeroLocked(ctx, game.ID)
	if err != nil {
		return fmt.Errorf("check turn 0 lock: %w", err)
	}
	if locked {
		return ErrTurnLocked
	}

	return nil
}

func checkSpeciesAssignable(ctx context.Context, gameID int64, species *models.Species) (models.WorldSpecies, error) {
	if species.GameID != gameID {
		return models.WorldSpecies{}, ErrSpeciesNotFound
	}
	if species.UserID != nil {
		return models.WorldSpecies{}, ErrSpeciesAlreadyAssigned
	}

	ws, err := db.Table("world_species").
		WhereEq("game_id", gameID).
		WhereEq("species_id", species.ID).
		WhereEq("turn_no", 0).
		First[models.WorldSpecies](ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.WorldSpecies{}, ErrSpeciesNotFound
		}
		return models.WorldSpecies{}, fmt.Errorf("load world species: %w", err)
	}
	if ws.PN > 0 {
		return models.WorldSpecies{}, ErrSpeciesAlreadyAssigned
	}

	return ws, nil
}

func checkPlayerAssignable(ctx context.Context, gameID, userID int64) (models.User, error) {
	membership, err := model.Query[models.GameUser]().
		With("user").
		WhereEq("game_id", gameID).
		WhereEq("user_id", userID).
		WhereEq("role", models.GameRolePlayer).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.User{}, ErrPlayerNotEligible
		}
		return models.User{}, fmt.Errorf("check player membership: %w", err)
	}
	if membership.User == nil {
		return models.User{}, ErrPlayerNotEligible
	}

	alreadyAssigned, err := model.Query[models.Species]().
		WhereEq("game_id", gameID).
		WhereEq("user_id", userID).
		Exists(ctx)
	if err != nil {
		return models.User{}, fmt.Errorf("check player assignment: %w", err)
	}
	if alreadyAssigned {
		return models.User{}, ErrPlayerAlreadyAssigned
	}

	return *membership.User, nil
}

func loadClaimedHomeCoords(ctx context.Context, gameID int64) (map[systemCoord]bool, error) {
	rows, err := db.Table("world_species").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", 0).
		Get[models.WorldSpecies](ctx)
	if err != nil {
		return nil, fmt.Errorf("load claimed home coords: %w", err)
	}

	claimed := make(map[systemCoord]bool, len(rows))
	for _, ws := range rows {
		if ws.PN > 0 {
			claimed[systemCoord{x: ws.X, y: ws.Y, z: ws.Z}] = true
		}
	}

	return claimed, nil
}

func loadUnclaimedHomeSystems(ctx context.Context, gameID int64, claimed map[systemCoord]bool) ([]UnclaimedHomeSystem, error) {
	systems, err := db.Table("world_systems").
		WhereEq("game_id", gameID).
		WhereEq("home_system", 1).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		Get[models.WorldSystem](ctx)
	if err != nil {
		return nil, fmt.Errorf("load potential home systems: %w", err)
	}
	if len(systems) == 0 {
		return []UnclaimedHomeSystem{}, nil
	}

	planets, err := db.Table("world_planets").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", 0).
		Get[models.WorldPlanet](ctx)
	if err != nil {
		return nil, fmt.Errorf("load system planet counts: %w", err)
	}
	counts := make(map[systemCoord]int, len(systems))
	for _, p := range planets {
		counts[systemCoord{x: p.X, y: p.Y, z: p.Z}]++
	}

	unclaimed := make([]UnclaimedHomeSystem, 0, len(systems))
	for _, sys := range systems {
		coord := systemCoord{x: sys.X, y: sys.Y, z: sys.Z}
		if claimed[coord] {
			continue
		}
		unclaimed = append(unclaimed, UnclaimedHomeSystem{
			X:           sys.X,
			Y:           sys.Y,
			Z:           sys.Z,
			StarType:    sys.StarType,
			Color:       sys.Color,
			Size:        sys.Size,
			PlanetCount: counts[coord],
		})
	}

	return unclaimed, nil
}

func loadEngineTemplatePlanets(ctx context.Context, gameID int64, numPlanets int) ([]galaxy.Planet, error) {
	planets, err := db.Table("world_template_planets").
		WhereEq("game_id", gameID).
		WhereEq("num_planets", numPlanets).
		OrderBy("orbit").
		Get[models.WorldTemplatePlanet](ctx)
	if err != nil {
		return nil, fmt.Errorf("load template planets for %d: %w", numPlanets, err)
	}
	if len(planets) == 0 {
		return nil, ErrTemplatePlanetNotFound
	}

	gases, err := db.Table("world_template_planet_gases").
		WhereEq("game_id", gameID).
		WhereEq("num_planets", numPlanets).
		OrderBy("orbit").
		OrderBy("slot").
		Get[models.WorldTemplatePlanetGas](ctx)
	if err != nil {
		return nil, fmt.Errorf("load template gases for %d: %w", numPlanets, err)
	}
	gasesByOrbit := make(map[int][]galaxy.Gas, len(planets))
	for _, g := range gases {
		gasesByOrbit[g.Orbit] = append(gasesByOrbit[g.Orbit], galaxy.Gas{
			Slot:    g.Slot,
			Gas:     g.Gas,
			Percent: g.Percent,
		})
	}

	out := make([]galaxy.Planet, len(planets))
	for i, p := range planets {
		out[i] = galaxy.Planet{
			Orbit:            p.Orbit,
			TemperatureClass: p.TemperatureClass,
			PressureClass:    p.PressureClass,
			Special:          p.Special,
			Diameter:         p.Diameter,
			Gravity:          p.Gravity,
			MiningDifficulty: p.MiningDifficulty,
			MDIncrease:       p.MDIncrease,
			EconEfficiency:   p.EconEfficiency,
			Message:          p.Message,
			Gases:            gasesByOrbit[p.Orbit],
		}
	}

	return out, nil
}

func loadSpeciesStartingEconomyTechs(ctx context.Context, gameID, speciesID int64) (int, int, error) {
	rows, err := db.Table("world_species_techs").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		WhereEq("turn_no", 0).
		Get[models.WorldSpeciesTech](ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("load species techs: %w", err)
	}

	mi := models.DefaultStartingMI
	ma := models.DefaultStartingMA
	for _, r := range rows {
		if r.Tech == models.TechMI && r.Level > 0 {
			mi = r.Level
		}
		if r.Tech == models.TechMA && r.Level > 0 {
			ma = r.Level
		}
	}

	return mi, ma, nil
}

func randomIndex(n int) int {
	if n <= 1 {
		return 0
	}
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return 0
	}
	return int(binary.BigEndian.Uint64(buf[:]) % uint64(n))
}
