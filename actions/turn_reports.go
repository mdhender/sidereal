package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrTurnNotFound       = errors.New("turn not found in this game")
	ErrTurnReportNotReady = errors.New("turn report is not ready yet")
)

var gasCodes = map[int]string{
	1:  "H2",
	2:  "CH4",
	3:  "He",
	4:  "NH3",
	5:  "N2",
	6:  "CO2",
	7:  "O2",
	8:  "HCl",
	9:  "Cl2",
	10: "F2",
	11: "H2O",
	12: "SO2",
	13: "H2S",
}

var starTypePrefixes = map[int]string{
	1: "d",
	2: "D",
	3: "",
	4: "g",
}

var starColorCodes = map[int]string{
	1: "O",
	2: "B",
	3: "A",
	4: "F",
	5: "G",
	6: "K",
	7: "M",
}

type ReportSpeciesLink struct {
	SpeciesID int64  `json:"species_id"`
	SpeciesNo int    `json:"species_no"`
	Name      string `json:"name"`
	UserName  string `json:"user_name"`
}

type TurnReportPlanetGas struct {
	Slot    int    `json:"slot"`
	Gas     int    `json:"gas"`
	Code    string `json:"code"`
	Percent int    `json:"percent"`
}

type TurnReportScannedPlanet struct {
	Orbit            int                   `json:"orbit"`
	Diameter         int                   `json:"diameter"`
	Gravity          int                   `json:"gravity"`
	TemperatureClass int                   `json:"temperature_class"`
	PressureClass    int                   `json:"pressure_class"`
	MiningDifficulty int                   `json:"mining_difficulty"`
	LSN              int                   `json:"lsn"`
	Gases            []TurnReportPlanetGas `json:"gases"`
}

type TurnReportSystemScan struct {
	X            int                       `json:"x"`
	Y            int                       `json:"y"`
	Z            int                       `json:"z"`
	StarType     int                       `json:"star_type"`
	Color        int                       `json:"color"`
	Size         int                       `json:"size"`
	StarCode     string                    `json:"star_code"`
	NumPlanets   int                       `json:"num_planets"`
	WormHere     bool                      `json:"worm_here"`
	IsHomeSystem bool                      `json:"is_home_system"`
	Planets      []TurnReportScannedPlanet `json:"planets"`
}

type TurnReportSpeciesStatus struct {
	SpeciesID        int64             `json:"species_id"`
	SpeciesNo        int               `json:"species_no"`
	Name             string            `json:"name"`
	GovtName         string            `json:"govt_name"`
	GovtType         string            `json:"govt_type"`
	Techs            SpeciesTechLevels `json:"techs"`
	TechDeltas       SpeciesTechLevels `json:"tech_deltas"`
	RequiredGas      int               `json:"required_gas"`
	RequiredGasCode  string            `json:"required_gas_code"`
	RequiredGasMin   int               `json:"required_gas_min"`
	RequiredGasMax   int               `json:"required_gas_max"`
	NeutralGases     []string          `json:"neutral_gases"`
	PoisonGases      []string          `json:"poison_gases"`
	FleetCost        int               `json:"fleet_cost"`
	FleetPercentCost int               `json:"fleet_percent_cost"`
	EconUnits        int               `json:"econ_units"`
}

type TurnReportColony struct {
	Idx                  int    `json:"idx"`
	Name                 string `json:"name"`
	IsHomeworld          bool   `json:"is_homeworld"`
	X                    int    `json:"x"`
	Y                    int    `json:"y"`
	Z                    int    `json:"z"`
	PN                   int    `json:"pn"`
	PopUnits             int    `json:"pop_units"`
	LSN                  int    `json:"lsn"`
	ProductionPenalty    int    `json:"production_penalty"`
	EconEfficiency       int    `json:"econ_efficiency"`
	MIBase               int    `json:"mi_base"`
	MITech               int    `json:"mi_tech"`
	MiningDifficulty     int    `json:"mining_difficulty"`
	RawMaterialUnits     int    `json:"raw_material_units"`
	MABase               int    `json:"ma_base"`
	MATech               int    `json:"ma_tech"`
	ProductionCapacity   int    `json:"production_capacity"`
	FleetMaintenanceCost int    `json:"fleet_maintenance_cost"`
	AvailableToSpend     int    `json:"available_to_spend"`
	Shipyards            int    `json:"shipyards"`
}

type TurnReport struct {
	GameID      int64                   `json:"game_id"`
	TurnNo      int                     `json:"turn_no"`
	ReleasedAt  *time.Time              `json:"released_at"`
	Species     TurnReportSpeciesStatus `json:"species"`
	SystemScans []TurnReportSystemScan  `json:"system_scans"`
	Colonies    []TurnReportColony      `json:"colonies"`
	LegacyText  string                  `json:"legacy_text"`
}

type PlayerTurnReportSummary struct {
	TurnNo             int        `json:"turn_no"`
	ReleasedAt         *time.Time `json:"released_at"`
	Population         int        `json:"population"`
	ProductionCapacity int        `json:"production_capacity"`
	NumShips           int        `json:"num_ships"`
	FleetCost          int        `json:"fleet_cost"`
	FleetPercentCost   int        `json:"fleet_percent_cost"`
}

type knowledgeSystemScanRow struct {
	X          int `db:"x"`
	Y          int `db:"y"`
	Z          int `db:"z"`
	Seq        int `db:"seq"`
	NumPlanets int `db:"num_planets"`
	WormHere   int `db:"worm_here"`
}

type knowledgePlanetScanRow struct {
	X                int `db:"x"`
	Y                int `db:"y"`
	Z                int `db:"z"`
	Seq              int `db:"seq"`
	Orbit            int `db:"orbit"`
	Diameter         int `db:"diameter"`
	Gravity          int `db:"gravity"`
	TemperatureClass int `db:"temperature_class"`
	PressureClass    int `db:"pressure_class"`
	MiningDifficulty int `db:"mining_difficulty"`
}

type knowledgePlanetScanGasRow struct {
	X       int `db:"x"`
	Y       int `db:"y"`
	Z       int `db:"z"`
	Seq     int `db:"seq"`
	Orbit   int `db:"orbit"`
	Slot    int `db:"slot"`
	Gas     int `db:"gas"`
	Percent int `db:"percent"`
}

func FindTurnByNo(ctx context.Context, gameID int64, turnNo int) (models.Turn, error) {
	turn, err := model.Query[models.Turn]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.Turn{}, ErrTurnNotFound
		}
		return models.Turn{}, fmt.Errorf("load turn %d: %w", turnNo, err)
	}

	return turn, nil
}

func IsTurnReportReady(ctx context.Context, gameID int64, turn *models.Turn) (bool, error) {
	if turn.ReleasedAt != nil {
		return true, nil
	}

	run, err := findActiveTurnRun(ctx, gameID, turn.TurnNo)
	if err != nil {
		if errors.Is(err, ErrNoActiveTurnRun) {
			return false, nil
		}
		return false, err
	}

	return run.Status == models.TurnRunReady || run.Status == models.TurnRunCompleted, nil
}

func ListReportableSpecies(ctx context.Context, gameID int64, turnNo int) ([]ReportSpeciesLink, error) {
	speciesRows, err := model.Query[models.Species]().
		With("user").
		WhereEq("game_id", gameID).
		WhereNotNull("user_id").
		OrderBy("species_no").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load assigned species: %w", err)
	}
	if len(speciesRows) == 0 {
		return []ReportSpeciesLink{}, nil
	}

	worldRows, err := db.Table("world_species").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		Get[models.WorldSpecies](ctx)
	if err != nil {
		return nil, fmt.Errorf("load world species for turn %d: %w", turnNo, err)
	}
	worldByID := make(map[int64]models.WorldSpecies, len(worldRows))
	for _, ws := range worldRows {
		worldByID[ws.SpeciesID] = ws
	}

	links := make([]ReportSpeciesLink, 0, len(speciesRows))
	for _, sp := range speciesRows {
		ws, ok := worldByID[sp.ID]
		if !ok || ws.PN == 0 {
			continue
		}
		speciesNo := 0
		if sp.SpeciesNo != nil {
			speciesNo = *sp.SpeciesNo
		}
		userName := ""
		if sp.User != nil {
			userName = sp.User.Name
		}
		links = append(links, ReportSpeciesLink{
			SpeciesID: sp.ID,
			SpeciesNo: speciesNo,
			Name:      ws.Name,
			UserName:  userName,
		})
	}

	return links, nil
}

func LoadTurnReport(ctx context.Context, game *models.Game, turn *models.Turn, species *models.Species) (TurnReport, error) {
	if species.GameID != game.ID {
		return TurnReport{}, ErrSpeciesNotFound
	}

	ready, err := IsTurnReportReady(ctx, game.ID, turn)
	if err != nil {
		return TurnReport{}, err
	}
	if !ready {
		return TurnReport{}, ErrTurnReportNotReady
	}

	ws, err := db.Table("world_species").
		WhereEq("game_id", game.ID).
		WhereEq("species_id", species.ID).
		WhereEq("turn_no", turn.TurnNo).
		First[models.WorldSpecies](ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return TurnReport{}, ErrSpeciesNotFound
		}
		return TurnReport{}, fmt.Errorf("load world species: %w", err)
	}
	if ws.PN == 0 {
		return TurnReport{}, ErrSpeciesNotAssigned
	}

	techs, techDeltas, err := loadSpeciesTechLevelsAndDeltas(ctx, game.ID, species.ID, turn.TurnNo)
	if err != nil {
		return TurnReport{}, err
	}

	neutralRows, err := db.Table("world_species_neutral_gases").
		WhereEq("game_id", game.ID).
		WhereEq("species_id", species.ID).
		WhereEq("turn_no", turn.TurnNo).
		OrderBy("slot").
		Get[models.WorldSpeciesNeutralGas](ctx)
	if err != nil {
		return TurnReport{}, fmt.Errorf("load neutral gases: %w", err)
	}
	neutralCodes := make([]string, 0, len(neutralRows))
	for _, g := range neutralRows {
		neutralCodes = append(neutralCodes, formatGasCode(g.Gas))
	}

	poisonRows, err := db.Table("world_species_poison_gases").
		WhereEq("game_id", game.ID).
		WhereEq("species_id", species.ID).
		WhereEq("turn_no", turn.TurnNo).
		OrderBy("slot").
		Get[models.WorldSpeciesPoisonGas](ctx)
	if err != nil {
		return TurnReport{}, fmt.Errorf("load poison gases: %w", err)
	}
	poisonCodes := make([]string, 0, len(poisonRows))
	poisonSet := make(map[int]bool, len(poisonRows))
	for _, g := range poisonRows {
		poisonCodes = append(poisonCodes, formatGasCode(g.Gas))
		poisonSet[g.Gas] = true
	}

	homePlanet, err := db.Table("world_planets").
		WhereEq("game_id", game.ID).
		WhereEq("x", ws.X).
		WhereEq("y", ws.Y).
		WhereEq("z", ws.Z).
		WhereEq("orbit", ws.PN).
		WhereEq("turn_no", turn.TurnNo).
		First[models.WorldPlanet](ctx)
	if err != nil {
		return TurnReport{}, fmt.Errorf("load homeworld planet: %w", err)
	}

	scans, err := loadTurnReportSystemScans(ctx, game.ID, species.ID, turn.TurnNo, ws, homePlanet, poisonSet)
	if err != nil {
		return TurnReport{}, err
	}

	colonies, err := loadTurnReportColonies(ctx, game.ID, species.ID, turn.TurnNo, ws, techs, homePlanet, poisonSet)
	if err != nil {
		return TurnReport{}, err
	}

	speciesNo := 0
	if species.SpeciesNo != nil {
		speciesNo = *species.SpeciesNo
	}

	report := TurnReport{
		GameID:     game.ID,
		TurnNo:     turn.TurnNo,
		ReleasedAt: turn.ReleasedAt,
		Species: TurnReportSpeciesStatus{
			SpeciesID:        species.ID,
			SpeciesNo:        speciesNo,
			Name:             ws.Name,
			GovtName:         ws.GovtName,
			GovtType:         ws.GovtType,
			Techs:            techs,
			TechDeltas:       techDeltas,
			RequiredGas:      ws.RequiredGas,
			RequiredGasCode:  formatGasCode(ws.RequiredGas),
			RequiredGasMin:   ws.RequiredGasMin,
			RequiredGasMax:   ws.RequiredGasMax,
			NeutralGases:     neutralCodes,
			PoisonGases:      poisonCodes,
			FleetCost:        ws.FleetCost,
			FleetPercentCost: ws.FleetPercentCost,
			EconUnits:        ws.EconUnits,
		},
		SystemScans: scans,
		Colonies:    colonies,
	}
	report.LegacyText = formatLegacyTurnReport(&report)

	return report, nil
}

func LoadPlayerTurnHistory(ctx context.Context, game *models.Game, species *models.Species) ([]PlayerTurnReportSummary, error) {
	if species == nil || species.GameID != game.ID {
		return []PlayerTurnReportSummary{}, nil
	}

	releasedTurns, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereNotNull("released_at").
		OrderByDesc("turn_no").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load released turns: %w", err)
	}
	if len(releasedTurns) == 0 {
		return []PlayerTurnReportSummary{}, nil
	}

	summaries := make([]PlayerTurnReportSummary, 0, len(releasedTurns))
	for _, turn := range releasedTurns {
		ws, err := db.Table("world_species").
			WhereEq("game_id", game.ID).
			WhereEq("species_id", species.ID).
			WhereEq("turn_no", turn.TurnNo).
			First[models.WorldSpecies](ctx)
		if err != nil {
			if db.IsNotFound(err) {
				continue
			}
			return nil, fmt.Errorf("load world species for turn %d: %w", turn.TurnNo, err)
		}
		if ws.PN == 0 {
			continue
		}

		techs, _, err := loadSpeciesTechLevelsAndDeltas(ctx, game.ID, species.ID, turn.TurnNo)
		if err != nil {
			return nil, err
		}

		poisonRows, err := db.Table("world_species_poison_gases").
			WhereEq("game_id", game.ID).
			WhereEq("species_id", species.ID).
			WhereEq("turn_no", turn.TurnNo).
			Get[models.WorldSpeciesPoisonGas](ctx)
		if err != nil {
			return nil, fmt.Errorf("load poison gases for turn %d: %w", turn.TurnNo, err)
		}
		poisonSet := make(map[int]bool, len(poisonRows))
		for _, g := range poisonRows {
			poisonSet[g.Gas] = true
		}

		homePlanet, err := db.Table("world_planets").
			WhereEq("game_id", game.ID).
			WhereEq("x", ws.X).
			WhereEq("y", ws.Y).
			WhereEq("z", ws.Z).
			WhereEq("orbit", ws.PN).
			WhereEq("turn_no", turn.TurnNo).
			First[models.WorldPlanet](ctx)
		if err != nil {
			return nil, fmt.Errorf("load home planet for turn %d: %w", turn.TurnNo, err)
		}

		colonies, err := loadTurnReportColonies(ctx, game.ID, species.ID, turn.TurnNo, ws, techs, homePlanet, poisonSet)
		if err != nil {
			return nil, err
		}

		totalPop := 0
		totalProdCap := 0
		for _, c := range colonies {
			totalPop += c.PopUnits
			totalProdCap += c.ProductionCapacity
		}

		summaries = append(summaries, PlayerTurnReportSummary{
			TurnNo:             turn.TurnNo,
			ReleasedAt:         turn.ReleasedAt,
			Population:         totalPop,
			ProductionCapacity: totalProdCap,
			NumShips:           ws.NumShips,
			FleetCost:          ws.FleetCost,
			FleetPercentCost:   ws.FleetPercentCost,
		})
	}

	return summaries, nil
}

func ComputeLSN(
	homeTemp, homePress int,
	requiredGas, requiredGasMin, requiredGasMax int,
	poisonGases map[int]bool,
	planetTemp, planetPress int,
	gases []TurnReportPlanetGas,
) int {
	lsn := 3*absInt(planetTemp-homeTemp) + 3*absInt(planetPress-homePress)
	hasRequired := false
	for _, g := range gases {
		if g.Percent <= 0 {
			continue
		}
		if g.Gas == requiredGas && g.Percent >= requiredGasMin && g.Percent <= requiredGasMax {
			hasRequired = true
		}
		if poisonGases[g.Gas] {
			lsn += 3
		}
	}
	if !hasRequired {
		lsn += 3
	}

	return lsn
}

func loadSpeciesTechLevelsAndDeltas(ctx context.Context, gameID, speciesID int64, turnNo int) (SpeciesTechLevels, SpeciesTechLevels, error) {
	rows, err := db.Table("world_species_techs").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		WhereEq("turn_no", turnNo).
		Get[models.WorldSpeciesTech](ctx)
	if err != nil {
		return SpeciesTechLevels{}, SpeciesTechLevels{}, fmt.Errorf("load species techs: %w", err)
	}

	var (
		techs  SpeciesTechLevels
		deltas SpeciesTechLevels
	)
	for _, row := range rows {
		delta := row.Level - row.InitLevel
		switch row.Tech {
		case models.TechMI:
			techs.MI = row.Level
			deltas.MI = delta
		case models.TechMA:
			techs.MA = row.Level
			deltas.MA = delta
		case models.TechML:
			techs.ML = row.Level
			deltas.ML = delta
		case models.TechGV:
			techs.GV = row.Level
			deltas.GV = delta
		case models.TechLS:
			techs.LS = row.Level
			deltas.LS = delta
		case models.TechBI:
			techs.BI = row.Level
			deltas.BI = delta
		}
	}

	return techs, deltas, nil
}

func loadTurnReportSystemScans(
	ctx context.Context,
	gameID, speciesID int64,
	turnNo int,
	ws models.WorldSpecies,
	homePlanet models.WorldPlanet,
	poisonSet map[int]bool,
) ([]TurnReportSystemScan, error) {
	scanRows, err := db.Table("knowledge_system_scans").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		WhereEq("turn_no", turnNo).
		OrderBy("seq").
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		Get[knowledgeSystemScanRow](ctx)
	if err != nil {
		return nil, fmt.Errorf("load system scans: %w", err)
	}
	if len(scanRows) == 0 {
		return []TurnReportSystemScan{}, nil
	}

	planetRows, err := db.Table("knowledge_planet_scans").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		WhereEq("turn_no", turnNo).
		OrderBy("seq").
		OrderBy("orbit").
		Get[knowledgePlanetScanRow](ctx)
	if err != nil {
		return nil, fmt.Errorf("load planet scans: %w", err)
	}

	gasRows, err := db.Table("knowledge_planet_scan_gases").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		WhereEq("turn_no", turnNo).
		OrderBy("seq").
		OrderBy("orbit").
		OrderBy("slot").
		Get[knowledgePlanetScanGasRow](ctx)
	if err != nil {
		return nil, fmt.Errorf("load planet scan gases: %w", err)
	}

	systems, err := db.Table("world_systems").
		WhereEq("game_id", gameID).
		Get[models.WorldSystem](ctx)
	if err != nil {
		return nil, fmt.Errorf("load world systems: %w", err)
	}
	systemByCoord := make(map[systemCoord]models.WorldSystem, len(systems))
	for _, sys := range systems {
		systemByCoord[systemCoord{x: sys.X, y: sys.Y, z: sys.Z}] = sys
	}

	type scanKey struct {
		x   int
		y   int
		z   int
		seq int
	}
	type scanPlanetKey struct {
		x     int
		y     int
		z     int
		seq   int
		orbit int
	}

	gasesByPlanet := make(map[scanPlanetKey][]TurnReportPlanetGas)
	for _, g := range gasRows {
		key := scanPlanetKey{x: g.X, y: g.Y, z: g.Z, seq: g.Seq, orbit: g.Orbit}
		gasesByPlanet[key] = append(gasesByPlanet[key], TurnReportPlanetGas{
			Slot:    g.Slot,
			Gas:     g.Gas,
			Code:    formatGasCode(g.Gas),
			Percent: g.Percent,
		})
	}

	planetsByScan := make(map[scanKey][]TurnReportScannedPlanet)
	for _, p := range planetRows {
		pkey := scanPlanetKey{x: p.X, y: p.Y, z: p.Z, seq: p.Seq, orbit: p.Orbit}
		gases := gasesByPlanet[pkey]
		if gases == nil {
			gases = []TurnReportPlanetGas{}
		}
		lsn := ComputeLSN(
			homePlanet.TemperatureClass,
			homePlanet.PressureClass,
			ws.RequiredGas,
			ws.RequiredGasMin,
			ws.RequiredGasMax,
			poisonSet,
			p.TemperatureClass,
			p.PressureClass,
			gases,
		)
		skey := scanKey{x: p.X, y: p.Y, z: p.Z, seq: p.Seq}
		planetsByScan[skey] = append(planetsByScan[skey], TurnReportScannedPlanet{
			Orbit:            p.Orbit,
			Diameter:         p.Diameter,
			Gravity:          p.Gravity,
			TemperatureClass: p.TemperatureClass,
			PressureClass:    p.PressureClass,
			MiningDifficulty: p.MiningDifficulty,
			LSN:              lsn,
			Gases:            gases,
		})
	}

	scans := make([]TurnReportSystemScan, 0, len(scanRows))
	for _, row := range scanRows {
		sys := systemByCoord[systemCoord{x: row.X, y: row.Y, z: row.Z}]
		skey := scanKey{x: row.X, y: row.Y, z: row.Z, seq: row.Seq}
		planets := planetsByScan[skey]
		if planets == nil {
			planets = []TurnReportScannedPlanet{}
		}
		scans = append(scans, TurnReportSystemScan{
			X:            row.X,
			Y:            row.Y,
			Z:            row.Z,
			StarType:     sys.StarType,
			Color:        sys.Color,
			Size:         sys.Size,
			StarCode:     formatStarCode(sys.StarType, sys.Color, sys.Size),
			NumPlanets:   row.NumPlanets,
			WormHere:     row.WormHere != 0,
			IsHomeSystem: row.X == ws.X && row.Y == ws.Y && row.Z == ws.Z,
			Planets:      planets,
		})
	}

	return scans, nil
}

func loadTurnReportColonies(
	ctx context.Context,
	gameID, speciesID int64,
	turnNo int,
	ws models.WorldSpecies,
	techs SpeciesTechLevels,
	homePlanet models.WorldPlanet,
	poisonSet map[int]bool,
) ([]TurnReportColony, error) {
	namplas, err := db.Table("world_namplas").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		WhereEq("turn_no", turnNo).
		OrderBy("idx").
		Get[models.WorldNampla](ctx)
	if err != nil {
		return nil, fmt.Errorf("load species namplas: %w", err)
	}

	colonies := make([]TurnReportColony, 0, len(namplas))
	for _, n := range namplas {
		planet, err := db.Table("world_planets").
			WhereEq("game_id", gameID).
			WhereEq("x", n.X).
			WhereEq("y", n.Y).
			WhereEq("z", n.Z).
			WhereEq("orbit", n.PN).
			WhereEq("turn_no", turnNo).
			First[models.WorldPlanet](ctx)
		if err != nil {
			return nil, fmt.Errorf("load colony planet (%d,%d,%d #%d): %w", n.X, n.Y, n.Z, n.PN, err)
		}

		gasRows, err := db.Table("world_planet_gases").
			WhereEq("game_id", gameID).
			WhereEq("x", n.X).
			WhereEq("y", n.Y).
			WhereEq("z", n.Z).
			WhereEq("orbit", n.PN).
			WhereEq("turn_no", turnNo).
			OrderBy("slot").
			Get[models.WorldPlanetGas](ctx)
		if err != nil {
			return nil, fmt.Errorf("load colony planet gases: %w", err)
		}

		gases := make([]TurnReportPlanetGas, 0, len(gasRows))
		for _, g := range gasRows {
			gases = append(gases, TurnReportPlanetGas{
				Slot:    g.Slot,
				Gas:     g.Gas,
				Code:    formatGasCode(g.Gas),
				Percent: g.Percent,
			})
		}

		lsn := ComputeLSN(
			homePlanet.TemperatureClass,
			homePlanet.PressureClass,
			ws.RequiredGas,
			ws.RequiredGasMin,
			ws.RequiredGasMax,
			poisonSet,
			planet.TemperatureClass,
			planet.PressureClass,
			gases,
		)

		penalty := 0
		if lsn > techs.LS {
			if techs.LS <= 0 {
				penalty = 100
			} else {
				penalty = min(100, (100*(lsn-techs.LS))/techs.LS)
			}
		}

		econEff := planet.EconEfficiency
		if econEff <= 0 {
			econEff = 100
		}

		rawUnits := 0
		if planet.MiningDifficulty > 0 {
			rawUnits = (10 * n.MIBase * techs.MI) / planet.MiningDifficulty
			rawUnits = (rawUnits * econEff) / 100
			rawUnits = (rawUnits * (100 - penalty)) / 100
		}

		prodCap := (n.MABase * techs.MA) / 10
		prodCap = (prodCap * econEff) / 100
		prodCap = (prodCap * (100 - penalty)) / 100

		baseProd := min(rawUnits, prodCap)
		fleetMaint := (baseProd * ws.FleetPercentCost) / 10000
		availSpend := max(0, baseProd-fleetMaint)

		colonies = append(colonies, TurnReportColony{
			Idx:                  n.Idx,
			Name:                 n.Name,
			IsHomeworld:          n.Idx == 0,
			X:                    n.X,
			Y:                    n.Y,
			Z:                    n.Z,
			PN:                   n.PN,
			PopUnits:             n.PopUnits,
			LSN:                  lsn,
			ProductionPenalty:    penalty,
			EconEfficiency:       econEff,
			MIBase:               n.MIBase,
			MITech:               techs.MI,
			MiningDifficulty:     planet.MiningDifficulty,
			RawMaterialUnits:     rawUnits,
			MABase:               n.MABase,
			MATech:               techs.MA,
			ProductionCapacity:   prodCap,
			FleetMaintenanceCost: fleetMaint,
			AvailableToSpend:     availSpend,
			Shipyards:            n.Shipyards,
		})
	}

	return colonies, nil
}

func formatLegacyTurnReport(report *TurnReport) string {
	var b strings.Builder

	for _, scan := range report.SystemScans {
		if scan.IsHomeSystem {
			fmt.Fprintf(&b, "\nScan of home star system for SP %s:\n\n", report.Species.Name)
		} else {
			fmt.Fprintf(&b, "\nScan of star system for SP %s:\n\n", report.Species.Name)
		}
		fmt.Fprintf(&b, "Coordinates:\tx = %d\ty = %d\tz = %d\tstellar type = %3s   %d planets.\n\n",
			scan.X, scan.Y, scan.Z, scan.StarCode, scan.NumPlanets)
		b.WriteString("               Temp  Press Mining\n")
		b.WriteString("  #  Dia  Grav Class Class  Diff  LSN  Atmosphere\n")
		b.WriteString(" ---------------------------------------------------------------------\n")
		for _, p := range scan.Planets {
			atmo := "No atmosphere"
			if len(p.Gases) > 0 {
				parts := make([]string, 0, len(p.Gases))
				for _, g := range p.Gases {
					parts = append(parts, fmt.Sprintf("%s(%d%%)", g.Code, g.Percent))
				}
				atmo = strings.Join(parts, ",")
			}
			fmt.Fprintf(&b, "%3d  %3d  %4.2f  %2d    %2d    %4.2f  %3d  %s\n",
				p.Orbit,
				p.Diameter,
				float64(p.Gravity)/100.0,
				p.TemperatureClass,
				p.PressureClass,
				float64(p.MiningDifficulty)/100.0,
				p.LSN,
				atmo,
			)
		}
	}

	b.WriteString("\n\n\n\t\t\t SPECIES STATUS\n\n")
	fmt.Fprintf(&b, "\t\t\tSTART OF TURN %d\n\n", report.TurnNo)
	fmt.Fprintf(&b, "Species name: %s\n", report.Species.Name)
	fmt.Fprintf(&b, "Government name: %s\n", report.Species.GovtName)
	fmt.Fprintf(&b, "Government type: %s\n\n", report.Species.GovtType)
	b.WriteString("Tech Levels:\n")
	fmt.Fprintf(&b, "   Mining = %d\n", report.Species.Techs.MI)
	fmt.Fprintf(&b, "   Manufacturing = %d\n", report.Species.Techs.MA)
	fmt.Fprintf(&b, "   Military = %d\n", report.Species.Techs.ML)
	fmt.Fprintf(&b, "   Gravitics = %d\n", report.Species.Techs.GV)
	fmt.Fprintf(&b, "   Life Support = %d\n", report.Species.Techs.LS)
	fmt.Fprintf(&b, "   Biology = %d\n\n", report.Species.Techs.BI)
	fmt.Fprintf(&b, "Atmospheric Requirement: %d%%-%d%% %s\n",
		report.Species.RequiredGasMin, report.Species.RequiredGasMax, report.Species.RequiredGasCode)
	fmt.Fprintf(&b, "Neutral Gases: %s\n", strings.Join(report.Species.NeutralGases, ", "))
	fmt.Fprintf(&b, "Poisonous Gases: %s\n\n", strings.Join(report.Species.PoisonGases, ", "))
	fmt.Fprintf(&b, "Fleet maintenance cost = %d (%.2f%% of total production)\n\n",
		report.Species.FleetCost, float64(report.Species.FleetPercentCost)/100.0)
	fmt.Fprintf(&b, "Economic units = %d\n", report.Species.EconUnits)

	for _, c := range report.Colonies {
		b.WriteString("\n\n* * * * * * * * * * * * * * * * * * * * * * * * *\n\n\n")
		if c.IsHomeworld {
			fmt.Fprintf(&b, "HOME PLANET: PL %s\n", c.Name)
		} else {
			fmt.Fprintf(&b, "COLONY PLANET: PL %s\n", c.Name)
		}
		fmt.Fprintf(&b, "   Coordinates: x = %d, y = %d, z = %d, planet number %d\n\n", c.X, c.Y, c.Z, c.PN)
		fmt.Fprintf(&b, "Available population units = %d\n\n", c.PopUnits)
		fmt.Fprintf(&b, "Production penalty = %d%% (LSN = %d)\n\n", c.ProductionPenalty, c.LSN)
		fmt.Fprintf(&b, "Economic efficiency = %d%%\n\n", c.EconEfficiency)
		fmt.Fprintf(&b, "Mining base = %.1f (MI = %d, MD = %.2f)\n",
			float64(c.MIBase)/10.0, c.MITech, float64(c.MiningDifficulty)/100.0)
		fmt.Fprintf(&b, "   %d raw material units will be produced this turn.\n", c.RawMaterialUnits)
		fmt.Fprintf(&b, "Manufacturing base = %.1f (MA = %d)\n", float64(c.MABase)/10.0, c.MATech)
		fmt.Fprintf(&b, "   Production capacity this turn will be %d.\n\n", c.ProductionCapacity)
		fmt.Fprintf(&b, "Total available for spending this turn = %d - %d = %d\n\n",
			min(c.RawMaterialUnits, c.ProductionCapacity), c.FleetMaintenanceCost, c.AvailableToSpend)
		fmt.Fprintf(&b, "Shipyard capacity = %d\n", c.Shipyards)
	}

	b.WriteString("\n\n* * * * * * * * * * * * * * * * * * * * * * * * *\n\n\n")
	b.WriteString("* * * * * * * * * * * * * * * * * * * * * * * * *\n\n\n")
	b.WriteString("ORDER SECTION. Remove these two lines and everything above\n")
	b.WriteString("  them, and submit only the orders below.\n\n")
	b.WriteString("START COMBAT\n; Place combat orders here.\n\nEND\n\n")
	b.WriteString("START PRE-DEPARTURE\n; Place pre-departure orders here.\n\nEND\n\n")
	b.WriteString("START JUMPS\n; Place jump orders here.\n\nEND\n\n")
	b.WriteString("START PRODUCTION\n\n")
	fmt.Fprintf(&b, ";   Economic units at start of turn = %d\n", report.Species.EconUnits)
	for _, c := range report.Colonies {
		fmt.Fprintf(&b, "\n    PRODUCTION PL %s\n", c.Name)
		fmt.Fprintf(&b, "    ; Place production orders here for planet %s (sector %d %d %d #%d).\n",
			c.Name, c.X, c.Y, c.Z, c.PN)
		fmt.Fprintf(&b, "    ;  Avail pop = %d, shipyards = %d, to spend = %d (max = no limit).\n",
			c.PopUnits, c.Shipyards, c.AvailableToSpend)
	}
	b.WriteString("\nEND\n\n")
	b.WriteString("START POST-ARRIVAL\n; Place post-arrival orders here.\n\nEND\n\n")
	b.WriteString("START STRIKES\n; Place strike orders here.\n\nEND\n")

	return b.String()
}

func formatGasCode(gas int) string {
	if code, ok := gasCodes[gas]; ok {
		return code
	}
	return fmt.Sprintf("G%d", gas)
}

func formatStarCode(starType, color, size int) string {
	prefix := starTypePrefixes[starType]
	colorCode := starColorCodes[color]
	if colorCode == "" {
		colorCode = "?"
	}
	return fmt.Sprintf("%s%s%d", prefix, colorCode, size)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
