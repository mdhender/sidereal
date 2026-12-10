package actions

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/engine/galaxy"
	"app/models"
)

var (
	ErrGalaxyLocked   = errors.New("galaxy is locked and cannot be modified")
	ErrGalaxyNotReady = errors.New("generate a galaxy preview before committing")
)

type GalaxyParams struct {
	Seed            string
	GalaxyRadius    int
	StarCount       int
	SpeciesCapacity int
	SpeciesRadius   int
	LessCrowded     bool
}

type GalaxyPlanetView struct {
	models.WorldPlanet
	Gases []models.WorldPlanetGas `json:"gases"`
}

type GalaxySystemView struct {
	models.WorldSystem
	ClaimedHome bool               `json:"claimed_home"`
	Planets     []GalaxyPlanetView `json:"planets"`
}

type GalaxySummary struct {
	State            string              `json:"state"`
	HasTurnZero      bool                `json:"has_turn_zero"`
	TurnZeroReleased bool                `json:"turn_zero_released"`
	WorldGalaxy      *models.WorldGalaxy `json:"world_galaxy"`
	SystemCount      int                 `json:"system_count"`
	PlanetCount      int                 `json:"planet_count"`
	SpeciesCount     int                 `json:"species_count"`
	HomeSystemCount  int                 `json:"home_system_count"`
	WormholeCount    int                 `json:"wormhole_count"`
	TemplateCount    int                 `json:"template_count"`
	StarTypeCounts   map[int]int         `json:"star_type_counts"`
	StarColorCounts  map[int]int         `json:"star_color_counts"`
}

type systemCoord struct {
	x int
	y int
	z int
}

type planetCoord struct {
	x     int
	y     int
	z     int
	orbit int
}

func RandomGalaxySeed() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "197721"
	}

	// Keep within JS safe integer range so decimal seeds round-trip cleanly in the UI...
	value := binary.BigEndian.Uint64(buf[:]) & ((1 << 52) - 1)
	if value == 0 {
		value = 197721
	}

	return strconv.FormatUint(value, 10)
}

func LoadGalaxyState(ctx context.Context, game *models.Game) (GalaxySummary, []GalaxySystemView, error) {
	summary := GalaxySummary{
		StarTypeCounts:  map[int]int{},
		StarColorCounts: map[int]int{},
	}

	turnZero, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return GalaxySummary{}, nil, fmt.Errorf("load turn 0: %w", err)
	}
	if err == nil {
		summary.HasTurnZero = true
		summary.TurnZeroReleased = turnZero.ReleasedAt != nil
	}

	worldGalaxy, err := db.Table("world_galaxies").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		First[models.WorldGalaxy](ctx)
	if err != nil && !db.IsNotFound(err) {
		return GalaxySummary{}, nil, fmt.Errorf("load world galaxy: %w", err)
	}
	if err == nil {
		summary.WorldGalaxy = &worldGalaxy
	}

	systems, err := db.Table("world_systems").
		WhereEq("game_id", game.ID).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		Get[models.WorldSystem](ctx)
	if err != nil {
		return GalaxySummary{}, nil, fmt.Errorf("load world systems: %w", err)
	}

	planets, err := db.Table("world_planets").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		OrderBy("orbit").
		Get[models.WorldPlanet](ctx)
	if err != nil {
		return GalaxySummary{}, nil, fmt.Errorf("load world planets: %w", err)
	}

	planetGases, err := db.Table("world_planet_gases").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		OrderBy("orbit").
		OrderBy("slot").
		Get[models.WorldPlanetGas](ctx)
	if err != nil {
		return GalaxySummary{}, nil, fmt.Errorf("load world planet gases: %w", err)
	}

	templateCounts, err := db.Table("world_template_planets").
		Select("num_planets").
		WhereEq("game_id", game.ID).
		Distinct().
		Count(ctx)
	if err != nil {
		return GalaxySummary{}, nil, fmt.Errorf("count home system templates: %w", err)
	}
	summary.TemplateCount = int(templateCounts)

	speciesCount, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		Count(ctx)
	if err != nil {
		return GalaxySummary{}, nil, fmt.Errorf("count species: %w", err)
	}
	summary.SpeciesCount = int(speciesCount)

	gasesByPlanet := make(map[planetCoord][]models.WorldPlanetGas, len(planets))
	for _, gas := range planetGases {
		key := planetCoord{x: gas.X, y: gas.Y, z: gas.Z, orbit: gas.Orbit}
		gasesByPlanet[key] = append(gasesByPlanet[key], gas)
	}

	planetsByCoord := make(map[systemCoord][]GalaxyPlanetView, len(systems))
	for _, planet := range planets {
		pKey := planetCoord{x: planet.X, y: planet.Y, z: planet.Z, orbit: planet.Orbit}
		gases := gasesByPlanet[pKey]
		if gases == nil {
			gases = []models.WorldPlanetGas{}
		}

		sKey := systemCoord{x: planet.X, y: planet.Y, z: planet.Z}
		planetsByCoord[sKey] = append(planetsByCoord[sKey], GalaxyPlanetView{
			WorldPlanet: planet,
			Gases:       gases,
		})
	}

	claimedCoords, err := loadClaimedHomeCoords(ctx, game.ID)
	if err != nil {
		return GalaxySummary{}, nil, err
	}

	views := make([]GalaxySystemView, len(systems))
	for i, sys := range systems {
		coord := systemCoord{x: sys.X, y: sys.Y, z: sys.Z}
		sysPlanets := planetsByCoord[coord]
		if sysPlanets == nil {
			sysPlanets = []GalaxyPlanetView{}
		}
		if sys.HomeSystem != 0 {
			summary.HomeSystemCount++
		}
		if sys.WormHere != 0 {
			summary.WormholeCount++
		}
		summary.StarTypeCounts[sys.StarType]++
		summary.StarColorCounts[sys.Color]++

		views[i] = GalaxySystemView{
			WorldSystem: sys,
			ClaimedHome: claimedCoords[coord],
			Planets:     sysPlanets,
		}
	}

	summary.SystemCount = len(systems)
	summary.PlanetCount = len(planets)
	summary.State = galaxyWorkflowState(game, summary.SystemCount)

	return summary, views, nil
}

func GenerateGalaxyPreview(ctx context.Context, game *models.Game, params GalaxyParams) error {
	if !game.CanModifyGalaxy() {
		return ErrGalaxyLocked
	}

	seed, err := strconv.ParseUint(params.Seed, 10, 64)
	if err != nil || seed == 0 {
		return galaxy.ErrSeedZero
	}

	generated, err := galaxy.Generate(seed, galaxy.Options{
		Species:       params.SpeciesCapacity,
		SpeciesRadius: params.SpeciesRadius,
		Stars:         params.StarCount,
		Radius:        params.GalaxyRadius,
		LessCrowded:   params.LessCrowded,
	})
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		seedStr := strconv.FormatUint(generated.Seed, 10)
		game.Seed = &seedStr
		game.GalaxyRadius = generated.Radius
		game.StarCount = generated.Stars
		game.SpeciesCapacity = generated.Species
		game.SpeciesRadius = generated.SpeciesRadius

		if err := model.Save(ctx, game); err != nil {
			return fmt.Errorf("save galaxy parameters: %w", err)
		}

		if err := ensureTurnZero(ctx, game.ID); err != nil {
			return err
		}

		if err := clearGalaxyTables(ctx, game.ID); err != nil {
			return err
		}

		return populateGalaxyTables(ctx, game.ID, generated)
	})
}

func CommitGalaxy(ctx context.Context, game *models.Game) error {
	if !game.CanModifyGalaxy() {
		return ErrGalaxyLocked
	}

	count, err := db.Table("world_systems").
		WhereEq("game_id", game.ID).
		Count(ctx)
	if err != nil {
		return fmt.Errorf("count world systems: %w", err)
	}
	if count == 0 {
		return ErrGalaxyNotReady
	}

	now := date.Now(ctx)
	game.GalaxyCommittedAt = &now

	if err := model.Save(ctx, game); err != nil {
		return fmt.Errorf("commit galaxy: %w", err)
	}

	return nil
}

func ResetGalaxy(ctx context.Context, game *models.Game) error {
	if !game.CanModifyGalaxy() {
		return ErrGalaxyLocked
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := clearGalaxyTables(ctx, game.ID); err != nil {
			return err
		}

		game.Seed = nil
		if err := model.Save(ctx, game); err != nil {
			return fmt.Errorf("reset game seed: %w", err)
		}

		return nil
	})
}

func galaxyWorkflowState(game *models.Game, systemCount int) string {
	switch {
	case game.IsLaunched():
		return "launched"
	case game.IsGalaxyCommitted():
		return "committed"
	case systemCount > 0:
		return "preview"
	case game.Seed != nil && *game.Seed != "":
		return "configured"
	default:
		return "unconfigured"
	}
}

func ensureTurnZero(ctx context.Context, gameID int64) error {
	exists, err := model.Query[models.Turn]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", 0).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check turn 0: %w", err)
	}
	if exists {
		return nil
	}

	turn := models.Turn{
		GameID: gameID,
		TurnNo: 0,
	}
	if err := model.Create(ctx, &turn); err != nil {
		return fmt.Errorf("create turn 0: %w", err)
	}

	return nil
}

func clearGalaxyTables(ctx context.Context, gameID int64) error {
	if _, err := db.Table("species").WhereEq("game_id", gameID).Delete(ctx); err != nil {
		return fmt.Errorf("clear species: %w", err)
	}
	if _, err := db.Table("world_systems").WhereEq("game_id", gameID).Delete(ctx); err != nil {
		return fmt.Errorf("clear world systems: %w", err)
	}
	if _, err := db.Table("world_template_planets").WhereEq("game_id", gameID).Delete(ctx); err != nil {
		return fmt.Errorf("clear template planets: %w", err)
	}
	if _, err := db.Table("world_galaxies").WhereEq("game_id", gameID).WhereEq("turn_no", 0).Delete(ctx); err != nil {
		return fmt.Errorf("clear world galaxy: %w", err)
	}

	return nil
}

func populateGalaxyTables(ctx context.Context, gameID int64, generated *galaxy.Generated) error {
	if err := db.Table("world_galaxies").Insert(ctx, db.Values{
		"game_id":       gameID,
		"turn_no":       0,
		"turn_number":   0,
		"num_species":   generated.Species,
		"d_num_species": generated.Species,
		"radius":        generated.Radius,
	}); err != nil {
		return fmt.Errorf("insert world galaxy: %w", err)
	}

	systemRows := make([]db.Values, 0, len(generated.Systems))
	planetRows := make([]db.Values, 0, len(generated.Systems)*4)
	gasRows := make([]db.Values, 0, len(generated.Systems)*8)

	for _, sys := range generated.Systems {
		systemRows = append(systemRows, db.Values{
			"game_id":     gameID,
			"x":           sys.X,
			"y":           sys.Y,
			"z":           sys.Z,
			"star_type":   sys.StarType,
			"color":       sys.Color,
			"size":        sys.Size,
			"home_system": sys.HomeSystem,
			"worm_here":   sys.WormHere,
			"worm_x":      sys.WormX,
			"worm_y":      sys.WormY,
			"worm_z":      sys.WormZ,
			"message":     sys.Message,
		})

		for _, planet := range sys.Planets {
			planetRows = append(planetRows, db.Values{
				"game_id":           gameID,
				"x":                 sys.X,
				"y":                 sys.Y,
				"z":                 sys.Z,
				"orbit":             planet.Orbit,
				"turn_no":           0,
				"temperature_class": planet.TemperatureClass,
				"pressure_class":    planet.PressureClass,
				"special":           planet.Special,
				"diameter":          planet.Diameter,
				"gravity":           planet.Gravity,
				"mining_difficulty": planet.MiningDifficulty,
				"md_increase":       planet.MDIncrease,
				"econ_efficiency":   planet.EconEfficiency,
				"message":           planet.Message,
			})

			for _, gas := range planet.Gases {
				gasRows = append(gasRows, db.Values{
					"game_id": gameID,
					"x":       sys.X,
					"y":       sys.Y,
					"z":       sys.Z,
					"orbit":   planet.Orbit,
					"slot":    gas.Slot,
					"turn_no": 0,
					"gas":     gas.Gas,
					"percent": gas.Percent,
				})
			}
		}
	}

	templatePlanetRows := make([]db.Values, 0, 42)
	templateGasRows := make([]db.Values, 0, 128)
	for _, tpl := range generated.Templates {
		for _, planet := range tpl.Planets {
			templatePlanetRows = append(templatePlanetRows, db.Values{
				"game_id":           gameID,
				"num_planets":       tpl.NumPlanets,
				"orbit":             planet.Orbit,
				"temperature_class": planet.TemperatureClass,
				"pressure_class":    planet.PressureClass,
				"special":           planet.Special,
				"diameter":          planet.Diameter,
				"gravity":           planet.Gravity,
				"mining_difficulty": planet.MiningDifficulty,
				"md_increase":       planet.MDIncrease,
				"econ_efficiency":   planet.EconEfficiency,
				"message":           planet.Message,
			})

			for _, gas := range planet.Gases {
				templateGasRows = append(templateGasRows, db.Values{
					"game_id":     gameID,
					"num_planets": tpl.NumPlanets,
					"orbit":       planet.Orbit,
					"slot":        gas.Slot,
					"gas":         gas.Gas,
					"percent":     gas.Percent,
				})
			}
		}
	}

	if err := insertChunks(ctx, "world_systems", systemRows); err != nil {
		return fmt.Errorf("insert world systems: %w", err)
	}
	if err := insertChunks(ctx, "world_planets", planetRows); err != nil {
		return fmt.Errorf("insert world planets: %w", err)
	}
	if err := insertChunks(ctx, "world_planet_gases", gasRows); err != nil {
		return fmt.Errorf("insert world planet gases: %w", err)
	}
	if err := insertChunks(ctx, "world_template_planets", templatePlanetRows); err != nil {
		return fmt.Errorf("insert template planets: %w", err)
	}
	if err := insertChunks(ctx, "world_template_planet_gases", templateGasRows); err != nil {
		return fmt.Errorf("insert template planet gases: %w", err)
	}

	return populateDefaultSpecies(ctx, gameID, generated.Species)
}

func populateDefaultSpecies(ctx context.Context, gameID int64, count int) error {
	defaultTechs := [6]struct {
		tech  int
		level int
	}{
		{tech: models.TechMI, level: models.DefaultStartingMI},
		{tech: models.TechMA, level: models.DefaultStartingMA},
		{tech: models.TechML, level: models.DefaultStartingML},
		{tech: models.TechGV, level: models.DefaultStartingGV},
		{tech: models.TechLS, level: models.DefaultStartingLS},
		{tech: models.TechBI, level: models.DefaultStartingBI},
	}

	worldSpeciesRows := make([]db.Values, 0, count)
	techRows := make([]db.Values, 0, count*len(defaultTechs))

	for i := 1; i <= count; i++ {
		speciesNo := i
		sp := models.Species{
			GameID:    gameID,
			SpeciesNo: &speciesNo,
		}
		if err := model.Create(ctx, &sp); err != nil {
			return fmt.Errorf("create species %d: %w", i, err)
		}

		worldSpeciesRows = append(worldSpeciesRows, db.Values{
			"game_id":            gameID,
			"species_id":         sp.ID,
			"turn_no":            0,
			"name":               fmt.Sprintf("Species %d", i),
			"govt_name":          fmt.Sprintf("Government %d", i),
			"govt_type":          "Republic",
			"x":                  0,
			"y":                  0,
			"z":                  0,
			"pn":                 0,
			"required_gas":       0,
			"required_gas_min":   0,
			"required_gas_max":   0,
			"auto_orders":        0,
			"hp_original_base":   0,
			"econ_units":         0,
			"fleet_cost":         0,
			"fleet_percent_cost": 0,
			"num_namplas":        0,
			"num_ships":          0,
		})

		for _, dt := range defaultTechs {
			techRows = append(techRows, db.Values{
				"game_id":    gameID,
				"species_id": sp.ID,
				"tech":       dt.tech,
				"turn_no":    0,
				"level":      dt.level,
				"init_level": dt.level,
				"knowledge":  0,
				"eps":        0,
			})
		}
	}

	if err := insertChunks(ctx, "world_species", worldSpeciesRows); err != nil {
		return fmt.Errorf("insert world species: %w", err)
	}
	if err := insertChunks(ctx, "world_species_techs", techRows); err != nil {
		return fmt.Errorf("insert world species techs: %w", err)
	}

	return nil
}

func insertChunks(ctx context.Context, table string, rows []db.Values) error {
	for chunk := range slices.Chunk(rows, 500) {
		if err := db.Table(table).Insert(ctx, chunk...); err != nil {
			return err
		}
	}
	return nil
}
