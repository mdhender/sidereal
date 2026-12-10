package actions

/*
Field-to-table mapping between engine/model.World and the world/knowledge tables.

All dated tables carry turn_no and are read as of turn T via MAX(turn_no) <= T.
Gas slots in the database are 1-based (slot = index + 1); tech indices (0..5),
nampla/ship slot indices (0..N-1), and item indices (0..MaxItems-1) are 0-based.
Engine species numbers (1..N) map to species.id via species.species_no.

  model.Galaxy -> world_galaxies (dated; key: game_id, turn_no)
    TurnNumber  -> turn_number
    NumSpecies  -> num_species
    DNumSpecies -> d_num_species
    Radius      -> radius

  model.System -> world_systems (fixed; key: game_id, x, y, z; ordered by x, y, z)
    X, Y, Z    -> x, y, z
    Type       -> star_type
    Color      -> color
    Size       -> size
    HomeSystem -> home_system (0/1)
    WormHere   -> worm_here (0/1)
    WormX..Z   -> worm_x, worm_y, worm_z
    Message    -> message
    VisitedBy  -> derived from knowledge_system_visits (turn_no <= T)
    Planets    -> world_planets + world_planet_gases (ordered by orbit)

  model.Planet -> world_planets (dated; key: game_id, x, y, z, orbit, turn_no)
    System           -> derived back-pointer to owning *model.System
    Orbit            -> orbit
    TemperatureClass -> temperature_class
    PressureClass    -> pressure_class
    Special          -> special
    Diameter         -> diameter
    Gravity          -> gravity
    MiningDifficulty -> mining_difficulty
    MdIncrease       -> md_increase
    EconEfficiency   -> econ_efficiency
    Message          -> message
    Gas[0..3], GasPercent[0..3] -> world_planet_gases (dated; key: game_id, x, y, z, orbit, slot, turn_no; slot = i+1)

  World.HomeSystemTemplates -> world_template_planets (fixed; key: game_id, num_planets, orbit)
                            + world_template_planet_gases (fixed; key: game_id, num_planets, orbit, slot; slot = i+1)
    map key   -> num_planets
    Planet.*  -> matching columns on world_template_planets / world_template_planet_gases (System is nil)

  model.Species -> world_species (dated; key: game_id, species_id, turn_no; ordered by species.species_no)
    ID               -> species.species_no (anchor table species)
    Name             -> name
    GovtName         -> govt_name
    GovtType         -> govt_type
    X, Y, Z, PN      -> x, y, z, pn
    RequiredGas      -> required_gas
    RequiredGasMin   -> required_gas_min
    RequiredGasMax   -> required_gas_max
    NeutralGas[0..5] -> world_species_neutral_gases (dated; key: game_id, species_id, slot, turn_no; slot = i+1)
    PoisonGas[0..5]  -> world_species_poison_gases (dated; key: game_id, species_id, slot, turn_no; slot = i+1)
    AutoOrders       -> auto_orders (0/1)
    TechLevel[0..5]      -> world_species_techs.level (dated; key: game_id, species_id, tech, turn_no)
    InitTechLevel[0..5]  -> world_species_techs.init_level
    TechKnowledge[0..5]  -> world_species_techs.knowledge
    TechEps[0..5]        -> world_species_techs.eps
    HpOriginalBase   -> hp_original_base
    EconUnits        -> econ_units
    FleetCost        -> fleet_cost
    FleetPercentCost -> fleet_percent_cost
    Contact          -> derived from knowledge_species_contacts (turn_no <= T)
    Ally             -> world_species_allies (dated relation; key: game_id, species_id, ally_id, turn_no; is_active)
    Enemy            -> world_species_enemies (dated relation; key: game_id, species_id, enemy_id, turn_no; is_active)
    NumNamplas       -> num_namplas
    NumShips         -> num_ships
    Namplas          -> world_namplas + world_nampla_items (ordered by idx)
    Ships            -> world_ships + world_ship_items (ordered by idx)
    Log              -> world_species_logs.text (of one turn; key: game_id, species_id, turn_no)

  model.Nampla -> world_namplas (dated; key: game_id, species_id, idx, turn_no)
    Name, X, Y, Z, PN, Status, Hiding, Hidden, SiegeEff, Shipyards,
    IUsNeeded, AUsNeeded, AutoIUs, AutoAUs, IUsToInstall, AUsToInstall,
    MiBase, MaBase, PopUnits, UseOnAmbush, Message, Special -> matching snake_case columns
    ItemQuantity[0..37] -> world_nampla_items (dated; key: game_id, species_id, idx, item, turn_no; quantity)
    Planet              -> derived by World.Resolve()

  model.Ship -> world_ships (dated; key: game_id, species_id, idx, turn_no)
    Name, X, Y, Z, PN, Status, ShipType, DestX, DestY, DestZ, JustJumped,
    ArrivedViaWormhole, Class, Tonnage, Age, RemainingCost,
    LoadingPoint, UnloadingPoint, Special -> matching snake_case columns
    ItemQuantity[0..37] -> world_ship_items (dated; key: game_id, species_id, idx, item, turn_no; quantity)

  World.Messages        -> world_messages (key: game_id, number; turn_no, text; load turn_no <= T, save new only)
  World.Transactions    -> world_transactions (of one turn; key: game_id, turn_no, seq)
  World.Locations       -> world_locations (of one turn; key: game_id, turn_no, seq; S <-> species_id)
  World.SystemVisits    -> knowledge_system_visits (event; key: game_id, species_id, x, y, z; unique: game_id, turn_no, seq; source)
  World.SpeciesContacts -> knowledge_species_contacts (event; key: game_id, species_id, contact_id; unique: game_id, turn_no, seq; source)
*/

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/engine"
	enginemodel "app/engine/model"
	"app/models"
)

var (
	ErrTurnReleased    = errors.New("cannot modify a released turn")
	ErrVisitMismatch   = errors.New("system visited bits and visit events disagree")
	ErrContactMismatch = errors.New("species contact bits and contact events disagree")
)

var _ engine.Store = (*WorldStore)(nil)

// WorldStore implements engine.Store over the effective-dated world tables
// for a single game and turn.
type WorldStore struct {
	gameID int64
	turnNo int
}

// NewWorldStore returns a store bound to gameID and turnNo.
func NewWorldStore(gameID int64, turnNo int) *WorldStore {
	return &WorldStore{
		gameID: gameID,
		turnNo: turnNo,
	}
}

// DiscardTurn deletes all rows written for (gameID, turnNo) from the
// turn-scoped world tables, reverting the state at turnNo to turnNo-1.
// Released turns are refused with ErrTurnReleased.
func DiscardTurn(ctx context.Context, gameID int64, turnNo int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := ensureTurnWritable(ctx, gameID, turnNo); err != nil {
			return err
		}
		return deleteStoreTurnRows(ctx, gameID, turnNo)
	})
}

// LoadWorld reads the complete game World as of the bound turnNo in one
// transaction and resolves derived cross-references.
func (s *WorldStore) LoadWorld(ctx context.Context, gameIDStr string) (*enginemodel.World, error) {
	gameID, err := s.resolveGameID(gameIDStr)
	if err != nil {
		return nil, err
	}
	if s.turnNo < 0 {
		return nil, fmt.Errorf("world store: invalid turn %d", s.turnNo)
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (*enginemodel.World, error) {
		spIndex, err := loadSpeciesIndex(ctx, gameID)
		if err != nil {
			return nil, err
		}

		gal, err := selectOneAsOf[models.WorldGalaxy](ctx, tableWorldGalaxies, gameID, s.turnNo, nil)
		if err != nil {
			return nil, fmt.Errorf("world store: load galaxy for game %d turn %d: %w", gameID, s.turnNo, err)
		}

		w := &enginemodel.World{
			Galaxy: enginemodel.Galaxy{
				TurnNumber:  gal.TurnNumber,
				NumSpecies:  gal.NumSpecies,
				DNumSpecies: gal.DNumSpecies,
				Radius:      gal.Radius,
			},
		}

		sysByCoord, err := loadWorldSystems(ctx, gameID, s.turnNo, w)
		if err != nil {
			return nil, err
		}

		if err := loadWorldTemplates(ctx, gameID, w); err != nil {
			return nil, err
		}

		spByNo, err := loadWorldSpecies(ctx, gameID, s.turnNo, spIndex, w)
		if err != nil {
			return nil, err
		}

		if err := loadWorldMessages(ctx, gameID, s.turnNo, w); err != nil {
			return nil, err
		}

		if err := loadWorldTurnEvents(ctx, gameID, s.turnNo, spIndex, sysByCoord, spByNo, w); err != nil {
			return nil, err
		}

		w.Resolve()
		return w, nil
	})
}

func (s *WorldStore) resolveGameID(gameID string) (int64, error) {
	if gameID == "" {
		if s.gameID > 0 {
			return s.gameID, nil
		}
		return 0, fmt.Errorf("world store: missing game ID")
	}
	parsed, err := strconv.ParseInt(gameID, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("world store: invalid game ID %q: %w", gameID, err)
	}
	if s.gameID > 0 && parsed != s.gameID {
		return 0, fmt.Errorf("world store: game ID %d does not match bound game ID %d", parsed, s.gameID)
	}
	return parsed, nil
}

func ensureTurnWritable(ctx context.Context, gameID int64, turnNo int) error {
	turn, err := model.Query[models.Turn]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return ErrTurnNotFound
		}
		return fmt.Errorf("load turn %d: %w", turnNo, err)
	}
	if turn.ReleasedAt != nil {
		return ErrTurnReleased
	}
	return nil
}

type speciesIndex struct {
	idByNo map[int]int64
	noByID map[int64]int
}

func loadSpeciesIndex(ctx context.Context, gameID int64) (speciesIndex, error) {
	rows, err := model.Query[models.Species]().
		WhereEq("game_id", gameID).
		OrderBy("species_no").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return speciesIndex{}, fmt.Errorf("load species anchors: %w", err)
	}

	idx := speciesIndex{
		idByNo: make(map[int]int64, len(rows)),
		noByID: make(map[int64]int, len(rows)),
	}
	for _, sp := range rows {
		if sp.SpeciesNo == nil {
			continue
		}
		idx.idByNo[*sp.SpeciesNo] = sp.ID
		idx.noByID[sp.ID] = *sp.SpeciesNo
	}
	return idx, nil
}

func loadWorldSystems(ctx context.Context, gameID int64, turnNo int, w *enginemodel.World) (map[systemCoord]*enginemodel.System, error) {
	sysRows, err := db.Table("world_systems").
		WhereEq("game_id", gameID).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		Get[models.WorldSystem](ctx)
	if err != nil {
		return nil, fmt.Errorf("load world systems: %w", err)
	}

	sysByCoord := make(map[systemCoord]*enginemodel.System, len(sysRows))
	if len(sysRows) > 0 {
		w.Systems = make([]*enginemodel.System, len(sysRows))
	}
	for i, row := range sysRows {
		sys := &enginemodel.System{
			X:          row.X,
			Y:          row.Y,
			Z:          row.Z,
			Type:       row.StarType,
			Color:      row.Color,
			Size:       row.Size,
			HomeSystem: row.HomeSystem != 0,
			WormHere:   row.WormHere != 0,
			WormX:      row.WormX,
			WormY:      row.WormY,
			WormZ:      row.WormZ,
			Message:    row.Message,
		}
		w.Systems[i] = sys
		sysByCoord[systemCoord{x: row.X, y: row.Y, z: row.Z}] = sys
	}

	planetRows, err := selectAsOf[models.WorldPlanet](ctx, tableWorldPlanets, gameID, turnNo, nil, "x", "y", "z", "orbit")
	if err != nil {
		return nil, fmt.Errorf("load world planets: %w", err)
	}
	gasRows, err := selectAsOf[models.WorldPlanetGas](ctx, tableWorldPlanetGases, gameID, turnNo, nil, "x", "y", "z", "orbit", "slot")
	if err != nil {
		return nil, fmt.Errorf("load world planet gases: %w", err)
	}

	planetByCoord := make(map[planetCoord]*enginemodel.Planet, len(planetRows))
	for _, row := range planetRows {
		sys := sysByCoord[systemCoord{x: row.X, y: row.Y, z: row.Z}]
		if sys == nil {
			continue
		}
		p := &enginemodel.Planet{
			System:           sys,
			Orbit:            row.Orbit,
			TemperatureClass: row.TemperatureClass,
			PressureClass:    row.PressureClass,
			Special:          row.Special,
			Diameter:         row.Diameter,
			Gravity:          row.Gravity,
			MiningDifficulty: row.MiningDifficulty,
			MdIncrease:       row.MDIncrease,
			EconEfficiency:   row.EconEfficiency,
			Message:          row.Message,
		}
		sys.Planets = append(sys.Planets, p)
		planetByCoord[planetCoord{x: row.X, y: row.Y, z: row.Z, orbit: row.Orbit}] = p
	}

	for _, g := range gasRows {
		if g.Slot < 1 || g.Slot > 4 {
			continue
		}
		p := planetByCoord[planetCoord{x: g.X, y: g.Y, z: g.Z, orbit: g.Orbit}]
		if p == nil {
			continue
		}
		p.Gas[g.Slot-1] = g.Gas
		p.GasPercent[g.Slot-1] = g.Percent
	}

	return sysByCoord, nil
}

func loadWorldTemplates(ctx context.Context, gameID int64, w *enginemodel.World) error {
	planetRows, err := db.Table("world_template_planets").
		WhereEq("game_id", gameID).
		OrderBy("num_planets").
		OrderBy("orbit").
		Get[models.WorldTemplatePlanet](ctx)
	if err != nil {
		return fmt.Errorf("load template planets: %w", err)
	}
	if len(planetRows) == 0 {
		return nil
	}

	gasRows, err := db.Table("world_template_planet_gases").
		WhereEq("game_id", gameID).
		OrderBy("num_planets").
		OrderBy("orbit").
		OrderBy("slot").
		Get[models.WorldTemplatePlanetGas](ctx)
	if err != nil {
		return fmt.Errorf("load template planet gases: %w", err)
	}

	type tplKey struct {
		numPlanets int
		orbit      int
	}
	templates := make(map[int][]*enginemodel.Planet)
	planetByKey := make(map[tplKey]*enginemodel.Planet, len(planetRows))
	for _, row := range planetRows {
		p := &enginemodel.Planet{
			Orbit:            row.Orbit,
			TemperatureClass: row.TemperatureClass,
			PressureClass:    row.PressureClass,
			Special:          row.Special,
			Diameter:         row.Diameter,
			Gravity:          row.Gravity,
			MiningDifficulty: row.MiningDifficulty,
			MdIncrease:       row.MDIncrease,
			EconEfficiency:   row.EconEfficiency,
			Message:          row.Message,
		}
		templates[row.NumPlanets] = append(templates[row.NumPlanets], p)
		planetByKey[tplKey{numPlanets: row.NumPlanets, orbit: row.Orbit}] = p
	}

	for _, g := range gasRows {
		if g.Slot < 1 || g.Slot > 4 {
			continue
		}
		p := planetByKey[tplKey{numPlanets: g.NumPlanets, orbit: g.Orbit}]
		if p == nil {
			continue
		}
		p.Gas[g.Slot-1] = g.Gas
		p.GasPercent[g.Slot-1] = g.Percent
	}

	w.HomeSystemTemplates = templates
	return nil
}

func loadWorldSpecies(ctx context.Context, gameID int64, turnNo int, spIndex speciesIndex, w *enginemodel.World) (map[int]*enginemodel.Species, error) {
	wsRows, err := selectAsOf[models.WorldSpecies](ctx, tableWorldSpecies, gameID, turnNo, nil)
	if err != nil {
		return nil, fmt.Errorf("load world species: %w", err)
	}

	spByID := make(map[int64]*enginemodel.Species, len(wsRows))
	spByNo := make(map[int]*enginemodel.Species, len(wsRows))
	if len(wsRows) > 0 {
		w.Species = make([]*enginemodel.Species, 0, len(wsRows))
	}
	for _, row := range wsRows {
		// Unassigned species slots keep pn = 0 from turn 0 setup; exclude them once turns run...
		if turnNo > 0 && row.PN == 0 {
			continue
		}
		spNo, ok := spIndex.noByID[row.SpeciesID]
		if !ok {
			return nil, fmt.Errorf("world store: world_species row references species_id %d without species_no", row.SpeciesID)
		}
		sp := &enginemodel.Species{
			ID:               spNo,
			Name:             row.Name,
			GovtName:         row.GovtName,
			GovtType:         row.GovtType,
			X:                row.X,
			Y:                row.Y,
			Z:                row.Z,
			PN:               row.PN,
			RequiredGas:      row.RequiredGas,
			RequiredGasMin:   row.RequiredGasMin,
			RequiredGasMax:   row.RequiredGasMax,
			AutoOrders:       row.AutoOrders != 0,
			HpOriginalBase:   row.HPOriginalBase,
			EconUnits:        row.EconUnits,
			FleetCost:        row.FleetCost,
			FleetPercentCost: row.FleetPercentCost,
			NumNamplas:       row.NumNamplas,
			NumShips:         row.NumShips,
		}
		w.Species = append(w.Species, sp)
		spByID[row.SpeciesID] = sp
		spByNo[spNo] = sp
	}
	slices.SortFunc(w.Species, func(a, b *enginemodel.Species) int {
		return a.ID - b.ID
	})

	neutralRows, err := selectAsOf[models.WorldSpeciesNeutralGas](ctx, tableWorldSpeciesNeutralGases, gameID, turnNo, nil, "species_id", "slot")
	if err != nil {
		return nil, fmt.Errorf("load species neutral gases: %w", err)
	}
	for _, g := range neutralRows {
		if g.Slot < 1 || g.Slot > 6 {
			continue
		}
		if sp := spByID[g.SpeciesID]; sp != nil {
			sp.NeutralGas[g.Slot-1] = g.Gas
		}
	}

	poisonRows, err := selectAsOf[models.WorldSpeciesPoisonGas](ctx, tableWorldSpeciesPoisonGases, gameID, turnNo, nil, "species_id", "slot")
	if err != nil {
		return nil, fmt.Errorf("load species poison gases: %w", err)
	}
	for _, g := range poisonRows {
		if g.Slot < 1 || g.Slot > 6 {
			continue
		}
		if sp := spByID[g.SpeciesID]; sp != nil {
			sp.PoisonGas[g.Slot-1] = g.Gas
		}
	}

	techRows, err := selectAsOf[models.WorldSpeciesTech](ctx, tableWorldSpeciesTechs, gameID, turnNo, nil, "species_id", "tech")
	if err != nil {
		return nil, fmt.Errorf("load species techs: %w", err)
	}
	for _, t := range techRows {
		if t.Tech < 0 || t.Tech >= 6 {
			continue
		}
		if sp := spByID[t.SpeciesID]; sp != nil {
			sp.TechLevel[t.Tech] = t.Level
			sp.InitTechLevel[t.Tech] = t.InitLevel
			sp.TechKnowledge[t.Tech] = t.Knowledge
			sp.TechEps[t.Tech] = t.EPs
		}
	}

	allyRows, err := selectAsOf[models.WorldSpeciesAlly](ctx, tableWorldSpeciesAllies, gameID, turnNo, nil)
	if err != nil {
		return nil, fmt.Errorf("load species allies: %w", err)
	}
	for _, r := range allyRows {
		if !r.IsActive {
			continue
		}
		sp := spByID[r.SpeciesID]
		allyNo, ok := spIndex.noByID[r.AllyID]
		if sp != nil && ok {
			enginemodel.SetSpeciesBit(&sp.Ally, allyNo)
		}
	}

	enemyRows, err := selectAsOf[models.WorldSpeciesEnemy](ctx, tableWorldSpeciesEnemies, gameID, turnNo, nil)
	if err != nil {
		return nil, fmt.Errorf("load species enemies: %w", err)
	}
	for _, r := range enemyRows {
		if !r.IsActive {
			continue
		}
		sp := spByID[r.SpeciesID]
		enemyNo, ok := spIndex.noByID[r.EnemyID]
		if sp != nil && ok {
			enginemodel.SetSpeciesBit(&sp.Enemy, enemyNo)
		}
	}

	type slotKey struct {
		speciesID int64
		idx       int
	}

	namplaRows, err := selectAsOf[models.WorldNampla](ctx, tableWorldNamplas, gameID, turnNo, nil, "species_id", "idx")
	if err != nil {
		return nil, fmt.Errorf("load world namplas: %w", err)
	}
	namplaByKey := make(map[slotKey]*enginemodel.Nampla, len(namplaRows))
	for _, row := range namplaRows {
		sp := spByID[row.SpeciesID]
		if sp == nil {
			continue
		}
		np := &enginemodel.Nampla{
			Name:         row.Name,
			X:            row.X,
			Y:            row.Y,
			Z:            row.Z,
			PN:           row.PN,
			Status:       row.Status,
			Hiding:       row.Hiding,
			Hidden:       row.Hidden,
			SiegeEff:     row.SiegeEff,
			Shipyards:    row.Shipyards,
			IUsNeeded:    row.IUsNeeded,
			AUsNeeded:    row.AUsNeeded,
			AutoIUs:      row.AutoIUs,
			AutoAUs:      row.AutoAUs,
			IUsToInstall: row.IUsToInstall,
			AUsToInstall: row.AUsToInstall,
			MiBase:       row.MIBase,
			MaBase:       row.MABase,
			PopUnits:     row.PopUnits,
			UseOnAmbush:  row.UseOnAmbush,
			Message:      row.Message,
			Special:      row.Special,
		}
		sp.Namplas = append(sp.Namplas, np)
		namplaByKey[slotKey{speciesID: row.SpeciesID, idx: row.Idx}] = np
	}

	namplaItemRows, err := selectAsOf[models.WorldNamplaItem](ctx, tableWorldNamplaItems, gameID, turnNo, nil)
	if err != nil {
		return nil, fmt.Errorf("load world nampla items: %w", err)
	}
	for _, row := range namplaItemRows {
		if row.Item < 0 || row.Item >= enginemodel.MaxItems {
			continue
		}
		if np := namplaByKey[slotKey{speciesID: row.SpeciesID, idx: row.Idx}]; np != nil {
			np.ItemQuantity[row.Item] = row.Quantity
		}
	}

	shipRows, err := selectAsOf[models.WorldShip](ctx, tableWorldShips, gameID, turnNo, nil, "species_id", "idx")
	if err != nil {
		return nil, fmt.Errorf("load world ships: %w", err)
	}
	shipByKey := make(map[slotKey]*enginemodel.Ship, len(shipRows))
	for _, row := range shipRows {
		sp := spByID[row.SpeciesID]
		if sp == nil {
			continue
		}
		sh := &enginemodel.Ship{
			Name:               row.Name,
			X:                  row.X,
			Y:                  row.Y,
			Z:                  row.Z,
			PN:                 row.PN,
			Status:             row.Status,
			ShipType:           row.ShipType,
			DestX:              row.DestX,
			DestY:              row.DestY,
			DestZ:              row.DestZ,
			JustJumped:         row.JustJumped,
			ArrivedViaWormhole: row.ArrivedViaWormhole,
			Class:              row.Class,
			Tonnage:            row.Tonnage,
			Age:                row.Age,
			RemainingCost:      row.RemainingCost,
			LoadingPoint:       row.LoadingPoint,
			UnloadingPoint:     row.UnloadingPoint,
			Special:            row.Special,
		}
		sp.Ships = append(sp.Ships, sh)
		shipByKey[slotKey{speciesID: row.SpeciesID, idx: row.Idx}] = sh
	}

	shipItemRows, err := selectAsOf[models.WorldShipItem](ctx, tableWorldShipItems, gameID, turnNo, nil)
	if err != nil {
		return nil, fmt.Errorf("load world ship items: %w", err)
	}
	for _, row := range shipItemRows {
		if row.Item < 0 || row.Item >= enginemodel.MaxItems {
			continue
		}
		if sh := shipByKey[slotKey{speciesID: row.SpeciesID, idx: row.Idx}]; sh != nil {
			sh.ItemQuantity[row.Item] = row.Quantity
		}
	}

	logRows, err := db.Table("world_species_logs").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		Get[models.WorldSpeciesLog](ctx)
	if err != nil {
		return nil, fmt.Errorf("load species logs: %w", err)
	}
	for _, row := range logRows {
		if len(row.Text) == 0 {
			continue
		}
		if sp := spByID[row.SpeciesID]; sp != nil {
			sp.Log = []byte(row.Text)
		}
	}

	return spByNo, nil
}

func loadWorldMessages(ctx context.Context, gameID int64, turnNo int, w *enginemodel.World) error {
	rows, err := db.Select[models.WorldMessage](
		ctx,
		"SELECT * FROM world_messages WHERE game_id = ? AND turn_no <= ? ORDER BY number",
		gameID, turnNo,
	)
	if err != nil {
		return fmt.Errorf("load world messages: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}
	w.Messages = make(map[int]string, len(rows))
	for _, row := range rows {
		w.Messages[row.Number] = row.Text
	}
	return nil
}

func loadWorldTurnEvents(
	ctx context.Context,
	gameID int64,
	turnNo int,
	spIndex speciesIndex,
	sysByCoord map[systemCoord]*enginemodel.System,
	spByNo map[int]*enginemodel.Species,
	w *enginemodel.World,
) error {
	txRows, err := db.Table("world_transactions").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		OrderBy("seq").
		Get[models.WorldTransaction](ctx)
	if err != nil {
		return fmt.Errorf("load world transactions: %w", err)
	}
	if len(txRows) > 0 {
		w.Transactions = make([]enginemodel.Transaction, len(txRows))
		for i, r := range txRows {
			w.Transactions[i] = enginemodel.Transaction{
				Type:      r.Type,
				Donor:     r.Donor,
				Recipient: r.Recipient,
				Value:     r.Value,
				X:         r.X,
				Y:         r.Y,
				Z:         r.Z,
				PN:        r.PN,
				Number1:   r.Number1,
				Name1:     r.Name1,
				Number2:   r.Number2,
				Name2:     r.Name2,
				Number3:   r.Number3,
				Name3:     r.Name3,
			}
		}
	}

	locRows, err := db.Table("world_locations").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		OrderBy("seq").
		Get[models.WorldLocation](ctx)
	if err != nil {
		return fmt.Errorf("load world locations: %w", err)
	}
	if len(locRows) > 0 {
		w.Locations = make([]enginemodel.Location, 0, len(locRows))
		for _, r := range locRows {
			spNo, ok := spIndex.noByID[r.SpeciesID]
			if !ok {
				return fmt.Errorf("world store: location references species_id %d without species_no", r.SpeciesID)
			}
			w.Locations = append(w.Locations, enginemodel.Location{
				S: spNo,
				X: r.X,
				Y: r.Y,
				Z: r.Z,
			})
		}
	}

	visitRows, err := db.Select[models.KnowledgeSystemVisit](
		ctx,
		"SELECT * FROM knowledge_system_visits WHERE game_id = ? AND turn_no <= ? ORDER BY turn_no, seq",
		gameID, turnNo,
	)
	if err != nil {
		return fmt.Errorf("load system visits: %w", err)
	}
	for _, r := range visitRows {
		spNo, ok := spIndex.noByID[r.SpeciesID]
		if !ok {
			return fmt.Errorf("world store: visit references species_id %d without species_no", r.SpeciesID)
		}
		if sys := sysByCoord[systemCoord{x: r.X, y: r.Y, z: r.Z}]; sys != nil {
			enginemodel.SetSpeciesBit(&sys.VisitedBy, spNo)
		}
		if r.TurnNo == turnNo {
			w.SystemVisits = append(w.SystemVisits, enginemodel.SystemVisit{
				Species: spNo,
				X:       r.X,
				Y:       r.Y,
				Z:       r.Z,
				Source:  enginemodel.VisitSource(r.Source),
			})
		}
	}

	contactRows, err := db.Select[models.KnowledgeSpeciesContact](
		ctx,
		"SELECT * FROM knowledge_species_contacts WHERE game_id = ? AND turn_no <= ? ORDER BY turn_no, seq",
		gameID, turnNo,
	)
	if err != nil {
		return fmt.Errorf("load species contacts: %w", err)
	}
	for _, r := range contactRows {
		spNo, ok := spIndex.noByID[r.SpeciesID]
		if !ok {
			return fmt.Errorf("world store: contact references species_id %d without species_no", r.SpeciesID)
		}
		contactNo, ok := spIndex.noByID[r.ContactID]
		if !ok {
			return fmt.Errorf("world store: contact references contact_id %d without species_no", r.ContactID)
		}
		if sp := spByNo[spNo]; sp != nil {
			enginemodel.SetSpeciesBit(&sp.Contact, contactNo)
		}
		if r.TurnNo == turnNo {
			w.SpeciesContacts = append(w.SpeciesContacts, enginemodel.SpeciesContact{
				Species: spNo,
				Contact: contactNo,
				Source:  enginemodel.ContactSource(r.Source),
			})
		}
	}

	return nil
}

// IngestWorld persists w as the open turn's state in one transaction.
// It refuses released turns with ErrTurnReleased, refuses worlds whose visit or
// contact bitfields disagree with events, deletes any prior rows for the bound
// turnNo, and writes only the changes from turnNo-1 for dated tables.
func (s *WorldStore) IngestWorld(ctx context.Context, gameIDStr string, w *enginemodel.World) error {
	if w == nil {
		return fmt.Errorf("world store: cannot ingest nil world")
	}
	gameID, err := s.resolveGameID(gameIDStr)
	if err != nil {
		return err
	}
	if s.turnNo < 0 {
		return fmt.Errorf("world store: invalid turn %d", s.turnNo)
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := ensureTurnWritable(ctx, gameID, s.turnNo); err != nil {
			return err
		}

		spIndex, err := loadSpeciesIndex(ctx, gameID)
		if err != nil {
			return err
		}
		if err := validateWorldSpeciesAnchors(gameID, w, spIndex); err != nil {
			return err
		}

		if err := validateWorldVisitsAndContacts(ctx, gameID, s.turnNo, w, spIndex); err != nil {
			return err
		}

		if err := deleteStoreTurnRows(ctx, gameID, s.turnNo); err != nil {
			return err
		}

		if s.turnNo == 0 {
			if err := syncWorldSystems(ctx, gameID, w.Systems); err != nil {
				return err
			}
			if err := replaceWorldTemplates(ctx, gameID, w.HomeSystemTemplates); err != nil {
				return err
			}
		}

		if err := writeWorldGalaxyDiff(ctx, gameID, s.turnNo, w.Galaxy); err != nil {
			return err
		}
		if err := writeWorldPlanetsDiff(ctx, gameID, s.turnNo, w.Systems); err != nil {
			return err
		}
		if err := writeWorldSpeciesDiff(ctx, gameID, s.turnNo, spIndex, w.Species); err != nil {
			return err
		}
		if err := writeWorldMessages(ctx, gameID, s.turnNo, w.Messages); err != nil {
			return err
		}
		if err := writeWorldTurnEvents(ctx, gameID, s.turnNo, spIndex, w); err != nil {
			return err
		}

		return nil
	})
}

func validateWorldSpeciesAnchors(gameID int64, w *enginemodel.World, spIndex speciesIndex) error {
	seen := make(map[int]bool, len(w.Species))
	for _, sp := range w.Species {
		if sp == nil {
			return fmt.Errorf("world store: nil species in world")
		}
		if seen[sp.ID] {
			return fmt.Errorf("world store: duplicate species number %d", sp.ID)
		}
		seen[sp.ID] = true
		if _, ok := spIndex.idByNo[sp.ID]; !ok {
			return fmt.Errorf("world store: species %d has no species row in game %d", sp.ID, gameID)
		}
	}
	return nil
}

type visitKey struct {
	speciesNo int
	x, y, z   int
}

type contactKey struct {
	speciesNo int
	contactNo int
}

func validateWorldVisitsAndContacts(
	ctx context.Context,
	gameID int64,
	turnNo int,
	w *enginemodel.World,
	spIndex speciesIndex,
) error {
	priorVisitRows, err := db.Select[models.KnowledgeSystemVisit](
		ctx,
		"SELECT * FROM knowledge_system_visits WHERE game_id = ? AND turn_no < ?",
		gameID, turnNo,
	)
	if err != nil {
		return fmt.Errorf("load prior system visits: %w", err)
	}

	sysSet := make(map[systemCoord]bool, len(w.Systems))
	for _, sys := range w.Systems {
		sysSet[systemCoord{x: sys.X, y: sys.Y, z: sys.Z}] = true
	}

	expectedVisits := make(map[visitKey]bool, len(priorVisitRows)+len(w.SystemVisits))
	for _, r := range priorVisitRows {
		spNo, ok := spIndex.noByID[r.SpeciesID]
		if !ok {
			return fmt.Errorf("world store: prior visit references species_id %d without species_no", r.SpeciesID)
		}
		expectedVisits[visitKey{speciesNo: spNo, x: r.X, y: r.Y, z: r.Z}] = true
	}

	for _, ev := range w.SystemVisits {
		if _, ok := spIndex.idByNo[ev.Species]; !ok {
			return fmt.Errorf("%w: visit event references unknown species %d", ErrVisitMismatch, ev.Species)
		}
		if ev.Source == "" {
			return fmt.Errorf("%w: visit event for species %d at (%d,%d,%d) has empty source", ErrVisitMismatch, ev.Species, ev.X, ev.Y, ev.Z)
		}
		if !sysSet[systemCoord{x: ev.X, y: ev.Y, z: ev.Z}] {
			return fmt.Errorf("%w: visit event for species %d references missing system (%d,%d,%d)", ErrVisitMismatch, ev.Species, ev.X, ev.Y, ev.Z)
		}
		k := visitKey{speciesNo: ev.Species, x: ev.X, y: ev.Y, z: ev.Z}
		if expectedVisits[k] {
			return fmt.Errorf("%w: duplicate visit event for species %d at (%d,%d,%d)", ErrVisitMismatch, ev.Species, ev.X, ev.Y, ev.Z)
		}
		expectedVisits[k] = true
	}

	actualVisits := make(map[visitKey]bool, len(expectedVisits))
	for _, sys := range w.Systems {
		for _, spNo := range activeBitSpeciesNumbers(sys.VisitedBy) {
			k := visitKey{speciesNo: spNo, x: sys.X, y: sys.Y, z: sys.Z}
			if !expectedVisits[k] {
				return fmt.Errorf("%w: system (%d,%d,%d) VisitedBy bit set for species %d without visit event", ErrVisitMismatch, sys.X, sys.Y, sys.Z, spNo)
			}
			actualVisits[k] = true
		}
	}
	if len(actualVisits) != len(expectedVisits) {
		for k := range expectedVisits {
			if !actualVisits[k] {
				return fmt.Errorf("%w: visit event for species %d at (%d,%d,%d) missing VisitedBy bit", ErrVisitMismatch, k.speciesNo, k.x, k.y, k.z)
			}
		}
	}

	priorContactRows, err := db.Select[models.KnowledgeSpeciesContact](
		ctx,
		"SELECT * FROM knowledge_species_contacts WHERE game_id = ? AND turn_no < ?",
		gameID, turnNo,
	)
	if err != nil {
		return fmt.Errorf("load prior species contacts: %w", err)
	}

	expectedContacts := make(map[contactKey]bool, len(priorContactRows)+len(w.SpeciesContacts))
	for _, r := range priorContactRows {
		spNo, ok := spIndex.noByID[r.SpeciesID]
		if !ok {
			return fmt.Errorf("world store: prior contact references species_id %d without species_no", r.SpeciesID)
		}
		contactNo, ok := spIndex.noByID[r.ContactID]
		if !ok {
			return fmt.Errorf("world store: prior contact references contact_id %d without species_no", r.ContactID)
		}
		expectedContacts[contactKey{speciesNo: spNo, contactNo: contactNo}] = true
	}

	for _, ev := range w.SpeciesContacts {
		if _, ok := spIndex.idByNo[ev.Species]; !ok {
			return fmt.Errorf("%w: contact event references unknown species %d", ErrContactMismatch, ev.Species)
		}
		if _, ok := spIndex.idByNo[ev.Contact]; !ok {
			return fmt.Errorf("%w: contact event references unknown contact species %d", ErrContactMismatch, ev.Contact)
		}
		if ev.Source == "" {
			return fmt.Errorf("%w: contact event (%d -> %d) has empty source", ErrContactMismatch, ev.Species, ev.Contact)
		}
		k := contactKey{speciesNo: ev.Species, contactNo: ev.Contact}
		if expectedContacts[k] {
			return fmt.Errorf("%w: duplicate contact event (%d -> %d)", ErrContactMismatch, ev.Species, ev.Contact)
		}
		expectedContacts[k] = true
	}

	actualContacts := make(map[contactKey]bool, len(expectedContacts))
	for _, sp := range w.Species {
		for _, contactNo := range activeBitSpeciesNumbers(sp.Contact) {
			k := contactKey{speciesNo: sp.ID, contactNo: contactNo}
			if !expectedContacts[k] {
				return fmt.Errorf("%w: species %d Contact bit set for species %d without contact event", ErrContactMismatch, sp.ID, contactNo)
			}
			actualContacts[k] = true
		}
	}
	if len(actualContacts) != len(expectedContacts) {
		for k := range expectedContacts {
			if !actualContacts[k] {
				return fmt.Errorf("%w: contact event (%d -> %d) missing Contact bit", ErrContactMismatch, k.speciesNo, k.contactNo)
			}
		}
	}

	return nil
}

func syncWorldSystems(ctx context.Context, gameID int64, systems []*enginemodel.System) error {
	existingRows, err := db.Table("world_systems").
		WhereEq("game_id", gameID).
		Get[models.WorldSystem](ctx)
	if err != nil {
		return fmt.Errorf("load existing world systems: %w", err)
	}
	existingByCoord := make(map[systemCoord]models.WorldSystem, len(existingRows))
	for _, r := range existingRows {
		existingByCoord[systemCoord{x: r.X, y: r.Y, z: r.Z}] = r
	}

	seen := make(map[systemCoord]bool, len(systems))
	toInsert := make([]db.Values, 0)
	for _, sys := range systems {
		coord := systemCoord{x: sys.X, y: sys.Y, z: sys.Z}
		seen[coord] = true
		cur := models.WorldSystem{
			GameID:     gameID,
			X:          sys.X,
			Y:          sys.Y,
			Z:          sys.Z,
			StarType:   sys.Type,
			Color:      sys.Color,
			Size:       sys.Size,
			HomeSystem: boolToInt(sys.HomeSystem),
			WormHere:   boolToInt(sys.WormHere),
			WormX:      sys.WormX,
			WormY:      sys.WormY,
			WormZ:      sys.WormZ,
			Message:    sys.Message,
		}
		prev, ok := existingByCoord[coord]
		if !ok {
			toInsert = append(toInsert, db.Values{
				"game_id":     cur.GameID,
				"x":           cur.X,
				"y":           cur.Y,
				"z":           cur.Z,
				"star_type":   cur.StarType,
				"color":       cur.Color,
				"size":        cur.Size,
				"home_system": cur.HomeSystem,
				"worm_here":   cur.WormHere,
				"worm_x":      cur.WormX,
				"worm_y":      cur.WormY,
				"worm_z":      cur.WormZ,
				"message":     cur.Message,
			})
			continue
		}
		if prev != cur {
			if _, err := db.Table("world_systems").
				WhereEq("game_id", gameID).
				WhereEq("x", cur.X).
				WhereEq("y", cur.Y).
				WhereEq("z", cur.Z).
				Update(ctx, db.Values{
					"star_type":   cur.StarType,
					"color":       cur.Color,
					"size":        cur.Size,
					"home_system": cur.HomeSystem,
					"worm_here":   cur.WormHere,
					"worm_x":      cur.WormX,
					"worm_y":      cur.WormY,
					"worm_z":      cur.WormZ,
					"message":     cur.Message,
				}); err != nil {
				return fmt.Errorf("update world system (%d,%d,%d): %w", cur.X, cur.Y, cur.Z, err)
			}
		}
	}

	for coord := range existingByCoord {
		if seen[coord] {
			continue
		}
		if _, err := db.Table("world_systems").
			WhereEq("game_id", gameID).
			WhereEq("x", coord.x).
			WhereEq("y", coord.y).
			WhereEq("z", coord.z).
			Delete(ctx); err != nil {
			return fmt.Errorf("delete removed world system (%d,%d,%d): %w", coord.x, coord.y, coord.z, err)
		}
	}

	if err := insertChunks(ctx, "world_systems", toInsert); err != nil {
		return fmt.Errorf("insert world systems: %w", err)
	}
	return nil
}

func replaceWorldTemplates(ctx context.Context, gameID int64, templates map[int][]*enginemodel.Planet) error {
	if _, err := db.Table("world_template_planets").WhereEq("game_id", gameID).Delete(ctx); err != nil {
		return fmt.Errorf("clear template planets: %w", err)
	}
	if len(templates) == 0 {
		return nil
	}

	keys := make([]int, 0, len(templates))
	for k := range templates {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var planetRows []db.Values
	var gasRows []db.Values
	for _, numPlanets := range keys {
		for _, p := range templates[numPlanets] {
			planetRows = append(planetRows, db.Values{
				"game_id":           gameID,
				"num_planets":       numPlanets,
				"orbit":             p.Orbit,
				"temperature_class": p.TemperatureClass,
				"pressure_class":    p.PressureClass,
				"special":           p.Special,
				"diameter":          p.Diameter,
				"gravity":           p.Gravity,
				"mining_difficulty": p.MiningDifficulty,
				"md_increase":       p.MdIncrease,
				"econ_efficiency":   p.EconEfficiency,
				"message":           p.Message,
			})
			for i := 0; i < 4; i++ {
				if p.Gas[i] == 0 && p.GasPercent[i] == 0 {
					continue
				}
				gasRows = append(gasRows, db.Values{
					"game_id":     gameID,
					"num_planets": numPlanets,
					"orbit":       p.Orbit,
					"slot":        i + 1,
					"gas":         p.Gas[i],
					"percent":     p.GasPercent[i],
				})
			}
		}
	}

	if err := insertChunks(ctx, "world_template_planets", planetRows); err != nil {
		return fmt.Errorf("insert template planets: %w", err)
	}
	if err := insertChunks(ctx, "world_template_planet_gases", gasRows); err != nil {
		return fmt.Errorf("insert template planet gases: %w", err)
	}
	return nil
}

func writeWorldGalaxyDiff(ctx context.Context, gameID int64, turnNo int, gal enginemodel.Galaxy) error {
	changed := true
	if turnNo > 0 {
		prev, err := selectOneAsOf[models.WorldGalaxy](ctx, tableWorldGalaxies, gameID, turnNo-1, nil)
		if err != nil && !db.IsNotFound(err) {
			return fmt.Errorf("load baseline galaxy: %w", err)
		}
		if err == nil &&
			prev.TurnNumber == gal.TurnNumber &&
			prev.NumSpecies == gal.NumSpecies &&
			prev.DNumSpecies == gal.DNumSpecies &&
			prev.Radius == gal.Radius {
			changed = false
		}
	}
	if !changed {
		return nil
	}

	if err := db.Table("world_galaxies").Insert(ctx, db.Values{
		"game_id":       gameID,
		"turn_no":       turnNo,
		"turn_number":   gal.TurnNumber,
		"num_species":   gal.NumSpecies,
		"d_num_species": gal.DNumSpecies,
		"radius":        gal.Radius,
	}); err != nil {
		return fmt.Errorf("insert world galaxy: %w", err)
	}
	return nil
}

func writeWorldPlanetsDiff(ctx context.Context, gameID int64, turnNo int, systems []*enginemodel.System) error {
	type planetGasKey struct {
		x, y, z, orbit, slot int
	}
	type planetGasVal struct {
		gas, percent int
	}

	prevPlanets := make(map[planetCoord]models.WorldPlanet)
	prevGases := make(map[planetGasKey]planetGasVal)
	if turnNo > 0 {
		pRows, err := selectAsOf[models.WorldPlanet](ctx, tableWorldPlanets, gameID, turnNo-1, nil)
		if err != nil {
			return fmt.Errorf("load baseline planets: %w", err)
		}
		for _, r := range pRows {
			prevPlanets[planetCoord{x: r.X, y: r.Y, z: r.Z, orbit: r.Orbit}] = r
		}

		gRows, err := selectAsOf[models.WorldPlanetGas](ctx, tableWorldPlanetGases, gameID, turnNo-1, nil)
		if err != nil {
			return fmt.Errorf("load baseline planet gases: %w", err)
		}
		for _, r := range gRows {
			prevGases[planetGasKey{x: r.X, y: r.Y, z: r.Z, orbit: r.Orbit, slot: r.Slot}] = planetGasVal{
				gas:     r.Gas,
				percent: r.Percent,
			}
		}
	}

	var planetInserts []db.Values
	var gasInserts []db.Values
	for _, sys := range systems {
		for _, p := range sys.Planets {
			pk := planetCoord{x: sys.X, y: sys.Y, z: sys.Z, orbit: p.Orbit}
			prev, ok := prevPlanets[pk]
			if !ok ||
				prev.TemperatureClass != p.TemperatureClass ||
				prev.PressureClass != p.PressureClass ||
				prev.Special != p.Special ||
				prev.Diameter != p.Diameter ||
				prev.Gravity != p.Gravity ||
				prev.MiningDifficulty != p.MiningDifficulty ||
				prev.MDIncrease != p.MdIncrease ||
				prev.EconEfficiency != p.EconEfficiency ||
				prev.Message != p.Message {
				planetInserts = append(planetInserts, db.Values{
					"game_id":           gameID,
					"x":                 sys.X,
					"y":                 sys.Y,
					"z":                 sys.Z,
					"orbit":             p.Orbit,
					"turn_no":           turnNo,
					"temperature_class": p.TemperatureClass,
					"pressure_class":    p.PressureClass,
					"special":           p.Special,
					"diameter":          p.Diameter,
					"gravity":           p.Gravity,
					"mining_difficulty": p.MiningDifficulty,
					"md_increase":       p.MdIncrease,
					"econ_efficiency":   p.EconEfficiency,
					"message":           p.Message,
				})
			}

			for i := 0; i < 4; i++ {
				slot := i + 1
				gk := planetGasKey{x: sys.X, y: sys.Y, z: sys.Z, orbit: p.Orbit, slot: slot}
				cur := planetGasVal{gas: p.Gas[i], percent: p.GasPercent[i]}
				if prevGases[gk] != cur {
					gasInserts = append(gasInserts, db.Values{
						"game_id": gameID,
						"x":       sys.X,
						"y":       sys.Y,
						"z":       sys.Z,
						"orbit":   p.Orbit,
						"slot":    slot,
						"turn_no": turnNo,
						"gas":     cur.gas,
						"percent": cur.percent,
					})
				}
			}
		}
	}

	if err := insertChunks(ctx, "world_planets", planetInserts); err != nil {
		return fmt.Errorf("insert world planets: %w", err)
	}
	if err := insertChunks(ctx, "world_planet_gases", gasInserts); err != nil {
		return fmt.Errorf("insert world planet gases: %w", err)
	}
	return nil
}

func writeWorldSpeciesDiff(
	ctx context.Context,
	gameID int64,
	turnNo int,
	spIndex speciesIndex,
	species []*enginemodel.Species,
) error {
	type speciesSlotKey struct {
		speciesID int64
		slot      int
	}
	type techKey struct {
		speciesID int64
		tech      int
	}
	type pairKey struct {
		speciesID int64
		otherID   int64
	}
	type entityKey struct {
		speciesID int64
		idx       int
	}
	type itemKey struct {
		speciesID int64
		idx       int
		item      int
	}

	prevSpecies := make(map[int64]models.WorldSpecies)
	prevNeutral := make(map[speciesSlotKey]int)
	prevPoison := make(map[speciesSlotKey]int)
	prevTechs := make(map[techKey]models.WorldSpeciesTech)
	prevAllies := make(map[pairKey]bool)
	prevEnemies := make(map[pairKey]bool)
	prevNamplas := make(map[entityKey]models.WorldNampla)
	prevNamplaItems := make(map[itemKey]int)
	prevShips := make(map[entityKey]models.WorldShip)
	prevShipItems := make(map[itemKey]int)

	if turnNo > 0 {
		prevTurn := turnNo - 1

		wsRows, err := selectAsOf[models.WorldSpecies](ctx, tableWorldSpecies, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline species: %w", err)
		}
		for _, r := range wsRows {
			prevSpecies[r.SpeciesID] = r
		}

		nRows, err := selectAsOf[models.WorldSpeciesNeutralGas](ctx, tableWorldSpeciesNeutralGases, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline neutral gases: %w", err)
		}
		for _, r := range nRows {
			prevNeutral[speciesSlotKey{speciesID: r.SpeciesID, slot: r.Slot}] = r.Gas
		}

		pRows, err := selectAsOf[models.WorldSpeciesPoisonGas](ctx, tableWorldSpeciesPoisonGases, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline poison gases: %w", err)
		}
		for _, r := range pRows {
			prevPoison[speciesSlotKey{speciesID: r.SpeciesID, slot: r.Slot}] = r.Gas
		}

		tRows, err := selectAsOf[models.WorldSpeciesTech](ctx, tableWorldSpeciesTechs, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline species techs: %w", err)
		}
		for _, r := range tRows {
			prevTechs[techKey{speciesID: r.SpeciesID, tech: r.Tech}] = r
		}

		aRows, err := selectAsOf[models.WorldSpeciesAlly](ctx, tableWorldSpeciesAllies, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline species allies: %w", err)
		}
		for _, r := range aRows {
			if r.IsActive {
				prevAllies[pairKey{speciesID: r.SpeciesID, otherID: r.AllyID}] = true
			}
		}

		eRows, err := selectAsOf[models.WorldSpeciesEnemy](ctx, tableWorldSpeciesEnemies, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline species enemies: %w", err)
		}
		for _, r := range eRows {
			if r.IsActive {
				prevEnemies[pairKey{speciesID: r.SpeciesID, otherID: r.EnemyID}] = true
			}
		}

		npRows, err := selectAsOf[models.WorldNampla](ctx, tableWorldNamplas, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline namplas: %w", err)
		}
		for _, r := range npRows {
			prevNamplas[entityKey{speciesID: r.SpeciesID, idx: r.Idx}] = r
		}

		npiRows, err := selectAsOf[models.WorldNamplaItem](ctx, tableWorldNamplaItems, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline nampla items: %w", err)
		}
		for _, r := range npiRows {
			prevNamplaItems[itemKey{speciesID: r.SpeciesID, idx: r.Idx, item: r.Item}] = r.Quantity
		}

		shRows, err := selectAsOf[models.WorldShip](ctx, tableWorldShips, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline ships: %w", err)
		}
		for _, r := range shRows {
			prevShips[entityKey{speciesID: r.SpeciesID, idx: r.Idx}] = r
		}

		shiRows, err := selectAsOf[models.WorldShipItem](ctx, tableWorldShipItems, gameID, prevTurn, nil)
		if err != nil {
			return fmt.Errorf("load baseline ship items: %w", err)
		}
		for _, r := range shiRows {
			prevShipItems[itemKey{speciesID: r.SpeciesID, idx: r.Idx, item: r.Item}] = r.Quantity
		}
	}

	var (
		speciesInserts    []db.Values
		neutralInserts    []db.Values
		poisonInserts     []db.Values
		techInserts       []db.Values
		namplaInserts     []db.Values
		namplaItemInserts []db.Values
		shipInserts       []db.Values
		shipItemInserts   []db.Values
	)

	curAllies := make(map[pairKey]bool)
	curEnemies := make(map[pairKey]bool)

	for _, sp := range species {
		spID := spIndex.idByNo[sp.ID]
		autoOrders := boolToInt(sp.AutoOrders)

		prev, ok := prevSpecies[spID]
		if !ok ||
			prev.Name != sp.Name ||
			prev.GovtName != sp.GovtName ||
			prev.GovtType != sp.GovtType ||
			prev.X != sp.X ||
			prev.Y != sp.Y ||
			prev.Z != sp.Z ||
			prev.PN != sp.PN ||
			prev.RequiredGas != sp.RequiredGas ||
			prev.RequiredGasMin != sp.RequiredGasMin ||
			prev.RequiredGasMax != sp.RequiredGasMax ||
			prev.AutoOrders != autoOrders ||
			prev.HPOriginalBase != sp.HpOriginalBase ||
			prev.EconUnits != sp.EconUnits ||
			prev.FleetCost != sp.FleetCost ||
			prev.FleetPercentCost != sp.FleetPercentCost ||
			prev.NumNamplas != sp.NumNamplas ||
			prev.NumShips != sp.NumShips {
			speciesInserts = append(speciesInserts, db.Values{
				"game_id":            gameID,
				"species_id":         spID,
				"turn_no":            turnNo,
				"name":               sp.Name,
				"govt_name":          sp.GovtName,
				"govt_type":          sp.GovtType,
				"x":                  sp.X,
				"y":                  sp.Y,
				"z":                  sp.Z,
				"pn":                 sp.PN,
				"required_gas":       sp.RequiredGas,
				"required_gas_min":   sp.RequiredGasMin,
				"required_gas_max":   sp.RequiredGasMax,
				"auto_orders":        autoOrders,
				"hp_original_base":   sp.HpOriginalBase,
				"econ_units":         sp.EconUnits,
				"fleet_cost":         sp.FleetCost,
				"fleet_percent_cost": sp.FleetPercentCost,
				"num_namplas":        sp.NumNamplas,
				"num_ships":          sp.NumShips,
			})
		}

		for i := 0; i < 6; i++ {
			slot := i + 1
			sk := speciesSlotKey{speciesID: spID, slot: slot}
			if prevNeutral[sk] != sp.NeutralGas[i] {
				neutralInserts = append(neutralInserts, db.Values{
					"game_id":    gameID,
					"species_id": spID,
					"slot":       slot,
					"turn_no":    turnNo,
					"gas":        sp.NeutralGas[i],
				})
			}
			if prevPoison[sk] != sp.PoisonGas[i] {
				poisonInserts = append(poisonInserts, db.Values{
					"game_id":    gameID,
					"species_id": spID,
					"slot":       slot,
					"turn_no":    turnNo,
					"gas":        sp.PoisonGas[i],
				})
			}

			tk := techKey{speciesID: spID, tech: i}
			pt, tok := prevTechs[tk]
			if !tok ||
				pt.Level != sp.TechLevel[i] ||
				pt.InitLevel != sp.InitTechLevel[i] ||
				pt.Knowledge != sp.TechKnowledge[i] ||
				pt.EPs != sp.TechEps[i] {
				techInserts = append(techInserts, db.Values{
					"game_id":    gameID,
					"species_id": spID,
					"tech":       i,
					"turn_no":    turnNo,
					"level":      sp.TechLevel[i],
					"init_level": sp.InitTechLevel[i],
					"knowledge":  sp.TechKnowledge[i],
					"eps":        sp.TechEps[i],
				})
			}
		}

		// ENEMY ALL sets every bit in the bitfield, including numbers with no
		// species row; only bits for species in this game can be stored...
		for _, allyNo := range activeBitSpeciesNumbers(sp.Ally) {
			if allyID, ok := spIndex.idByNo[allyNo]; ok {
				curAllies[pairKey{speciesID: spID, otherID: allyID}] = true
			}
		}
		for _, enemyNo := range activeBitSpeciesNumbers(sp.Enemy) {
			if enemyID, ok := spIndex.idByNo[enemyNo]; ok {
				curEnemies[pairKey{speciesID: spID, otherID: enemyID}] = true
			}
		}

		for idx, np := range sp.Namplas {
			ek := entityKey{speciesID: spID, idx: idx}
			pnp, npok := prevNamplas[ek]
			if !npok ||
				pnp.Name != np.Name ||
				pnp.X != np.X ||
				pnp.Y != np.Y ||
				pnp.Z != np.Z ||
				pnp.PN != np.PN ||
				pnp.Status != np.Status ||
				pnp.Hiding != np.Hiding ||
				pnp.Hidden != np.Hidden ||
				pnp.SiegeEff != np.SiegeEff ||
				pnp.Shipyards != np.Shipyards ||
				pnp.IUsNeeded != np.IUsNeeded ||
				pnp.AUsNeeded != np.AUsNeeded ||
				pnp.AutoIUs != np.AutoIUs ||
				pnp.AutoAUs != np.AutoAUs ||
				pnp.IUsToInstall != np.IUsToInstall ||
				pnp.AUsToInstall != np.AUsToInstall ||
				pnp.MIBase != np.MiBase ||
				pnp.MABase != np.MaBase ||
				pnp.PopUnits != np.PopUnits ||
				pnp.UseOnAmbush != np.UseOnAmbush ||
				pnp.Message != np.Message ||
				pnp.Special != np.Special {
				namplaInserts = append(namplaInserts, db.Values{
					"game_id":        gameID,
					"species_id":     spID,
					"idx":            idx,
					"turn_no":        turnNo,
					"name":           np.Name,
					"x":              np.X,
					"y":              np.Y,
					"z":              np.Z,
					"pn":             np.PN,
					"status":         np.Status,
					"hiding":         np.Hiding,
					"hidden":         np.Hidden,
					"siege_eff":      np.SiegeEff,
					"shipyards":      np.Shipyards,
					"ius_needed":     np.IUsNeeded,
					"aus_needed":     np.AUsNeeded,
					"auto_ius":       np.AutoIUs,
					"auto_aus":       np.AutoAUs,
					"ius_to_install": np.IUsToInstall,
					"aus_to_install": np.AUsToInstall,
					"mi_base":        np.MiBase,
					"ma_base":        np.MaBase,
					"pop_units":      np.PopUnits,
					"use_on_ambush":  np.UseOnAmbush,
					"message":        np.Message,
					"special":        np.Special,
				})
			}

			for item := 0; item < enginemodel.MaxItems; item++ {
				ik := itemKey{speciesID: spID, idx: idx, item: item}
				if prevNamplaItems[ik] != np.ItemQuantity[item] {
					namplaItemInserts = append(namplaItemInserts, db.Values{
						"game_id":    gameID,
						"species_id": spID,
						"idx":        idx,
						"item":       item,
						"turn_no":    turnNo,
						"quantity":   np.ItemQuantity[item],
					})
				}
			}
		}

		for idx, sh := range sp.Ships {
			ek := entityKey{speciesID: spID, idx: idx}
			psh, shok := prevShips[ek]
			if !shok ||
				psh.Name != sh.Name ||
				psh.X != sh.X ||
				psh.Y != sh.Y ||
				psh.Z != sh.Z ||
				psh.PN != sh.PN ||
				psh.Status != sh.Status ||
				psh.ShipType != sh.ShipType ||
				psh.DestX != sh.DestX ||
				psh.DestY != sh.DestY ||
				psh.DestZ != sh.DestZ ||
				psh.JustJumped != sh.JustJumped ||
				psh.ArrivedViaWormhole != sh.ArrivedViaWormhole ||
				psh.Class != sh.Class ||
				psh.Tonnage != sh.Tonnage ||
				psh.Age != sh.Age ||
				psh.RemainingCost != sh.RemainingCost ||
				psh.LoadingPoint != sh.LoadingPoint ||
				psh.UnloadingPoint != sh.UnloadingPoint ||
				psh.Special != sh.Special {
				shipInserts = append(shipInserts, db.Values{
					"game_id":              gameID,
					"species_id":           spID,
					"idx":                  idx,
					"turn_no":              turnNo,
					"name":                 sh.Name,
					"x":                    sh.X,
					"y":                    sh.Y,
					"z":                    sh.Z,
					"pn":                   sh.PN,
					"status":               sh.Status,
					"ship_type":            sh.ShipType,
					"dest_x":               sh.DestX,
					"dest_y":               sh.DestY,
					"dest_z":               sh.DestZ,
					"just_jumped":          sh.JustJumped,
					"arrived_via_wormhole": sh.ArrivedViaWormhole,
					"class":                sh.Class,
					"tonnage":              sh.Tonnage,
					"age":                  sh.Age,
					"remaining_cost":       sh.RemainingCost,
					"loading_point":        sh.LoadingPoint,
					"unloading_point":      sh.UnloadingPoint,
					"special":              sh.Special,
				})
			}

			for item := 0; item < enginemodel.MaxItems; item++ {
				ik := itemKey{speciesID: spID, idx: idx, item: item}
				if prevShipItems[ik] != sh.ItemQuantity[item] {
					shipItemInserts = append(shipItemInserts, db.Values{
						"game_id":    gameID,
						"species_id": spID,
						"idx":        idx,
						"item":       item,
						"turn_no":    turnNo,
						"quantity":   sh.ItemQuantity[item],
					})
				}
			}
		}
	}

	allyInserts := buildRelationDiffRows(gameID, turnNo, "ally_id", prevAllies, curAllies)
	enemyInserts := buildRelationDiffRows(gameID, turnNo, "enemy_id", prevEnemies, curEnemies)

	if err := insertChunks(ctx, "world_species", speciesInserts); err != nil {
		return fmt.Errorf("insert world species: %w", err)
	}
	if err := insertChunks(ctx, "world_species_neutral_gases", neutralInserts); err != nil {
		return fmt.Errorf("insert species neutral gases: %w", err)
	}
	if err := insertChunks(ctx, "world_species_poison_gases", poisonInserts); err != nil {
		return fmt.Errorf("insert species poison gases: %w", err)
	}
	if err := insertChunks(ctx, "world_species_techs", techInserts); err != nil {
		return fmt.Errorf("insert species techs: %w", err)
	}
	if err := insertChunks(ctx, "world_species_allies", allyInserts); err != nil {
		return fmt.Errorf("insert species allies: %w", err)
	}
	if err := insertChunks(ctx, "world_species_enemies", enemyInserts); err != nil {
		return fmt.Errorf("insert species enemies: %w", err)
	}
	if err := insertChunks(ctx, "world_namplas", namplaInserts); err != nil {
		return fmt.Errorf("insert world namplas: %w", err)
	}
	if err := insertChunks(ctx, "world_nampla_items", namplaItemInserts); err != nil {
		return fmt.Errorf("insert world nampla items: %w", err)
	}
	if err := insertChunks(ctx, "world_ships", shipInserts); err != nil {
		return fmt.Errorf("insert world ships: %w", err)
	}
	if err := insertChunks(ctx, "world_ship_items", shipItemInserts); err != nil {
		return fmt.Errorf("insert world ship items: %w", err)
	}

	return nil
}

func buildRelationDiffRows[K interface {
	~struct {
		speciesID int64
		otherID   int64
	}
}](gameID int64, turnNo int, otherCol string, prevActive, curActive map[K]bool) []db.Values {
	type pair struct {
		speciesID int64
		otherID   int64
		active    bool
	}
	var changed []pair
	for k := range curActive {
		if !prevActive[k] {
			p := struct {
				speciesID int64
				otherID   int64
			}(k)
			changed = append(changed, pair{speciesID: p.speciesID, otherID: p.otherID, active: true})
		}
	}
	for k := range prevActive {
		if !curActive[k] {
			p := struct {
				speciesID int64
				otherID   int64
			}(k)
			changed = append(changed, pair{speciesID: p.speciesID, otherID: p.otherID, active: false})
		}
	}
	slices.SortFunc(changed, func(a, b pair) int {
		if a.speciesID != b.speciesID {
			if a.speciesID < b.speciesID {
				return -1
			}
			return 1
		}
		if a.otherID < b.otherID {
			return -1
		}
		if a.otherID > b.otherID {
			return 1
		}
		return 0
	})

	rows := make([]db.Values, len(changed))
	for i, c := range changed {
		rows[i] = db.Values{
			"game_id":    gameID,
			"species_id": c.speciesID,
			otherCol:     c.otherID,
			"turn_no":    turnNo,
			"is_active":  c.active,
		}
	}
	return rows
}

func writeWorldMessages(ctx context.Context, gameID int64, turnNo int, messages map[int]string) error {
	if len(messages) == 0 {
		return nil
	}

	existingRows, err := db.Select[models.WorldMessage](
		ctx,
		"SELECT * FROM world_messages WHERE game_id = ? AND turn_no < ?",
		gameID, turnNo,
	)
	if err != nil {
		return fmt.Errorf("load prior world messages: %w", err)
	}
	existing := make(map[int]string, len(existingRows))
	for _, r := range existingRows {
		existing[r.Number] = r.Text
	}

	nums := make([]int, 0, len(messages))
	for num := range messages {
		nums = append(nums, num)
	}
	slices.Sort(nums)

	var inserts []db.Values
	for _, num := range nums {
		text := messages[num]
		if prev, ok := existing[num]; ok {
			if prev != text {
				return fmt.Errorf("world store: message %d differs from earlier turn", num)
			}
			continue
		}
		inserts = append(inserts, db.Values{
			"game_id": gameID,
			"number":  num,
			"turn_no": turnNo,
			"text":    text,
		})
	}

	if err := insertChunks(ctx, "world_messages", inserts); err != nil {
		return fmt.Errorf("insert world messages: %w", err)
	}
	return nil
}

func writeWorldTurnEvents(
	ctx context.Context,
	gameID int64,
	turnNo int,
	spIndex speciesIndex,
	w *enginemodel.World,
) error {
	var logInserts []db.Values
	for _, sp := range w.Species {
		if len(sp.Log) == 0 {
			continue
		}
		logInserts = append(logInserts, db.Values{
			"game_id":    gameID,
			"species_id": spIndex.idByNo[sp.ID],
			"turn_no":    turnNo,
			"text":       string(sp.Log),
		})
	}
	if err := insertChunks(ctx, "world_species_logs", logInserts); err != nil {
		return fmt.Errorf("insert world species logs: %w", err)
	}

	if len(w.Transactions) > 0 {
		txInserts := make([]db.Values, len(w.Transactions))
		for i, tr := range w.Transactions {
			txInserts[i] = db.Values{
				"game_id":   gameID,
				"turn_no":   turnNo,
				"seq":       i + 1,
				"type":      tr.Type,
				"donor":     tr.Donor,
				"recipient": tr.Recipient,
				"value":     tr.Value,
				"x":         tr.X,
				"y":         tr.Y,
				"z":         tr.Z,
				"pn":        tr.PN,
				"number1":   tr.Number1,
				"name1":     tr.Name1,
				"number2":   tr.Number2,
				"name2":     tr.Name2,
				"number3":   tr.Number3,
				"name3":     tr.Name3,
			}
		}
		if err := insertChunks(ctx, "world_transactions", txInserts); err != nil {
			return fmt.Errorf("insert world transactions: %w", err)
		}
	}

	if len(w.Locations) > 0 {
		locInserts := make([]db.Values, len(w.Locations))
		for i, loc := range w.Locations {
			spID, ok := spIndex.idByNo[loc.S]
			if !ok {
				return fmt.Errorf("world store: location references unknown species %d", loc.S)
			}
			locInserts[i] = db.Values{
				"game_id":    gameID,
				"turn_no":    turnNo,
				"seq":        i + 1,
				"species_id": spID,
				"x":          loc.X,
				"y":          loc.Y,
				"z":          loc.Z,
			}
		}
		if err := insertChunks(ctx, "world_locations", locInserts); err != nil {
			return fmt.Errorf("insert world locations: %w", err)
		}
	}

	if len(w.SystemVisits) > 0 {
		visitInserts := make([]db.Values, len(w.SystemVisits))
		for i, ev := range w.SystemVisits {
			visitInserts[i] = db.Values{
				"game_id":    gameID,
				"species_id": spIndex.idByNo[ev.Species],
				"x":          ev.X,
				"y":          ev.Y,
				"z":          ev.Z,
				"turn_no":    turnNo,
				"seq":        i + 1,
				"source":     string(ev.Source),
			}
		}
		if err := insertChunks(ctx, "knowledge_system_visits", visitInserts); err != nil {
			return fmt.Errorf("insert system visits: %w", err)
		}
	}

	if len(w.SpeciesContacts) > 0 {
		contactInserts := make([]db.Values, len(w.SpeciesContacts))
		for i, ev := range w.SpeciesContacts {
			contactInserts[i] = db.Values{
				"game_id":    gameID,
				"species_id": spIndex.idByNo[ev.Species],
				"contact_id": spIndex.idByNo[ev.Contact],
				"turn_no":    turnNo,
				"seq":        i + 1,
				"source":     string(ev.Source),
			}
		}
		if err := insertChunks(ctx, "knowledge_species_contacts", contactInserts); err != nil {
			return fmt.Errorf("insert species contacts: %w", err)
		}
	}

	return nil
}

func activeBitSpeciesNumbers(bits [enginemodel.NumContactWords]uint32) []int {
	var out []int
	for idx := 0; idx < 32*enginemodel.NumContactWords; idx++ {
		if enginemodel.ContactBit(bits, idx) {
			out = append(out, idx+1)
		}
	}
	return out
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
