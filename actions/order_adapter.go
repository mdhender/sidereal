package actions

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/engine"
	enginemodel "app/engine/model"
	"app/models"
)

const (
	OrderPhaseCombat       = "combat"
	OrderPhasePreDeparture = "pre_departure"
	OrderPhaseJumps        = "jumps"
	OrderPhaseProduction   = "production"
	OrderPhasePostArrival  = "post_arrival"
	OrderPhaseStrikes      = "strikes"
)

var canonicalOrderPhases = []struct {
	key          string
	section      string
	alwaysOutput bool
}{
	{key: OrderPhaseCombat, section: "COMBAT", alwaysOutput: false},
	{key: OrderPhasePreDeparture, section: "PRE-DEPARTURE", alwaysOutput: true},
	{key: OrderPhaseJumps, section: "JUMPS", alwaysOutput: true},
	{key: OrderPhaseProduction, section: "PRODUCTION", alwaysOutput: true},
	{key: OrderPhasePostArrival, section: "POST-ARRIVAL", alwaysOutput: true},
	{key: OrderPhaseStrikes, section: "STRIKES", alwaysOutput: false},
}

type FormattedOrderLine struct {
	OrderID int64  `json:"order_id"`
	Phase   string `json:"phase"`
	Seq     int    `json:"seq"`
	Kind    string `json:"kind"`
	Line    string `json:"line"`
}

type FormattedOrders struct {
	RevisionID int64                `json:"revision_id"`
	Text       []byte               `json:"-"`
	Lines      []FormattedOrderLine `json:"lines"`
}

type RejectedOrder struct {
	OrderID int64  `json:"order_id"`
	Phase   string `json:"phase"`
	Seq     int    `json:"seq"`
	Kind    string `json:"kind"`
	Line    string `json:"line"`
	Reason  string `json:"reason"`
}

type orderFormatContext struct {
	speciesID     int64
	speciesNames  map[int64]string
	namplaNames   map[int]string
	ships         map[int]models.WorldShip
	shipsByName   map[string]models.WorldShip
	builtShipRefs map[string]string
	otherShips    map[int64]map[int]models.WorldShip
}

type revisionDetails struct {
	combats       map[int64]models.OrderCombat
	movements     map[int64]models.OrderMovement
	shipActions   map[int64]models.OrderShipAction
	shipBuilds    map[int64]models.OrderShipBuild
	itemActions   map[int64]models.OrderItemAction
	colonyActions map[int64]models.OrderColonyAction
	techActions   map[int64]models.OrderTechAction
	diplomacy     map[int64]models.OrderDiplomacy
}

// FormatOrderRevision renders a stored order revision into the engine's exact
// text format and records which order row produced each command line.
func FormatOrderRevision(ctx context.Context, gameID int64, turnNo int, speciesID int64, revisionID int64) (FormattedOrders, error) {
	orderRows, err := model.Query[models.Order]().
		WhereEq("order_revision_id", revisionID).
		OrderBy("seq").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return FormattedOrders{}, fmt.Errorf("load orders for revision %d: %w", revisionID, err)
	}

	details, err := loadRevisionDetails(ctx, orderRows)
	if err != nil {
		return FormattedOrders{}, err
	}

	asOfTurn := max(0, turnNo-1)
	fctx, err := loadOrderFormatContext(ctx, gameID, asOfTurn, speciesID)
	if err != nil {
		return FormattedOrders{}, err
	}

	byPhase := make(map[string][]models.Order, len(canonicalOrderPhases))
	for _, ord := range orderRows {
		phase := normalizeOrderPhase(ord.Phase)
		byPhase[phase] = append(byPhase[phase], ord)
	}

	var (
		buf   bytes.Buffer
		lines []FormattedOrderLine
	)

	for _, phaseSpec := range canonicalOrderPhases {
		phaseOrders := byPhase[phaseSpec.key]
		if len(phaseOrders) == 0 && !phaseSpec.alwaysOutput {
			continue
		}

		fmt.Fprintf(&buf, "START %s\n", phaseSpec.section)
		currentProducing := ""

		for _, ord := range phaseOrders {
			if phaseSpec.key == OrderPhaseProduction && strings.ToLower(ord.Kind) != "production" {
				if prodPlanet := fctx.producingPlanetFor(ord, &details); prodPlanet != "" && !strings.EqualFold(prodPlanet, currentProducing) {
					fmt.Fprintf(&buf, "    Production PL %s\n", prodPlanet)
					currentProducing = prodPlanet
				}
			}

			cmdLine, bodyLines, err := fctx.formatOrder(phaseSpec.key, ord, &details)
			if err != nil {
				return FormattedOrders{}, fmt.Errorf("format order %d (%s/%s): %w", ord.ID, phaseSpec.key, ord.Kind, err)
			}

			if phaseSpec.key == OrderPhaseProduction && strings.ToLower(ord.Kind) == "production" {
				if c, ok := details.colonyActions[ord.ID]; ok {
					currentProducing = fctx.resolveNamplaName(c.NamplaIdx, c.NamplaName)
				}
			}

			indented := "    " + cmdLine
			buf.WriteString(indented)
			buf.WriteByte('\n')
			for _, bodyLine := range bodyLines {
				buf.WriteString(bodyLine)
				buf.WriteByte('\n')
			}

			lines = append(lines, FormattedOrderLine{
				OrderID: ord.ID,
				Phase:   phaseSpec.key,
				Seq:     ord.Seq,
				Kind:    strings.ToLower(ord.Kind),
				Line:    indented,
			})
		}

		buf.WriteString("END\n\n")
	}

	return FormattedOrders{
		RevisionID: revisionID,
		Text:       buf.Bytes(),
		Lines:      lines,
	}, nil
}

// LoadTurnRunOrders loads the orders bound to run via turn_run_orders, returning
// the engine.Orders map keyed by 1-based species number and the formatted line
// mappings for species that submitted typed order rows.
func LoadTurnRunOrders(ctx context.Context, run *models.TurnRun) (engine.Orders, map[int]FormattedOrders, error) {
	runOrders, err := model.Query[models.TurnRunOrder]().
		WhereEq("game_id", run.GameID).
		WhereEq("turn_no", run.TurnNo).
		WhereEq("run_no", run.RunNo).
		OrderBy("species_id").
		Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load turn run orders: %w", err)
	}

	spIndex, err := loadSpeciesIndex(ctx, run.GameID)
	if err != nil {
		return nil, nil, err
	}

	orders := make(engine.Orders, len(runOrders))
	formatted := make(map[int]FormattedOrders, len(runOrders))
	for _, row := range runOrders {
		spNo, ok := spIndex.noByID[row.SpeciesID]
		if !ok {
			continue
		}
		if row.OrderRevisionID != nil {
			f, err := FormatOrderRevision(ctx, run.GameID, run.TurnNo, row.SpeciesID, *row.OrderRevisionID)
			if err != nil {
				return nil, nil, err
			}
			orders[spNo] = f.Text
			formatted[spNo] = f
		} else if row.DefaultBody != nil {
			orders[spNo] = []byte(*row.DefaultBody)
		}
	}

	return orders, formatted, nil
}

// ParseRejectedOrders scans an engine species log for "!!! Order ignored:"
// blocks and maps each rejected command back to the order row that emitted it.
func ParseRejectedOrders(logText string, formatted FormattedOrders) []RejectedOrder {
	return parseRejectedOrders(logText, "", formatted)
}

// ParsePhaseRejectedOrders scans a single phase's log output and maps each
// rejected command back to the order row in that phase that emitted it.
func ParsePhaseRejectedOrders(phase string, logText string, formatted FormattedOrders) []RejectedOrder {
	return parseRejectedOrders(logText, normalizeOrderPhase(phase), formatted)
}

func parseRejectedOrders(logText string, initialPhase string, formatted FormattedOrders) []RejectedOrder {
	rawLines := strings.Split(strings.ReplaceAll(logText, "\r\n", "\n"), "\n")
	currentPhase := initialPhase

	byPhase := make(map[string][]FormattedOrderLine)
	for _, line := range formatted.Lines {
		byPhase[line.Phase] = append(byPhase[line.Phase], line)
	}
	cursors := make(map[string]int, len(byPhase))
	globalMatched := make(map[int]bool, len(formatted.Lines))

	var rejected []RejectedOrder
	for i := 0; i < len(rawLines); i++ {
		trimmed := strings.TrimSpace(rawLines[i])
		if phase, ok := phaseFromLogHeader(trimmed); ok {
			currentPhase = phase
			continue
		}

		if trimmed != "!!! Order ignored:" || i+2 >= len(rawLines) {
			continue
		}
		if !strings.HasPrefix(rawLines[i+1], "!!! ") || !strings.HasPrefix(rawLines[i+2], "!!! ") {
			continue
		}

		quoted := strings.TrimPrefix(rawLines[i+1], "!!! ")
		reason := strings.TrimSpace(strings.TrimPrefix(rawLines[i+2], "!!! "))
		i += 2

		entry := RejectedOrder{
			Phase:  currentPhase,
			Line:   strings.TrimSpace(quoted),
			Reason: reason,
		}

		if matched, ok := matchRejectedLine(currentPhase, quoted, byPhase, cursors, formatted.Lines, globalMatched); ok {
			entry.OrderID = matched.OrderID
			entry.Phase = matched.Phase
			entry.Seq = matched.Seq
			entry.Kind = matched.Kind
		}

		rejected = append(rejected, entry)
	}

	return rejected
}

func phaseFromLogHeader(line string) (string, bool) {
	switch line {
	case "Combat orders:":
		return OrderPhaseCombat, true
	case "Pre-departure orders:":
		return OrderPhasePreDeparture, true
	case "Jump orders:":
		return OrderPhaseJumps, true
	case "Production orders:":
		return OrderPhaseProduction, true
	case "Post-arrival orders:":
		return OrderPhasePostArrival, true
	case "Strike orders:":
		return OrderPhaseStrikes, true
	default:
		return "", false
	}
}

func matchRejectedLine(
	phase string,
	quoted string,
	byPhase map[string][]FormattedOrderLine,
	cursors map[string]int,
	all []FormattedOrderLine,
	globalMatched map[int]bool,
) (FormattedOrderLine, bool) {
	if phase != "" {
		candidates := byPhase[phase]
		for idx := cursors[phase]; idx < len(candidates); idx++ {
			if orderLineMatches(candidates[idx].Line, quoted) {
				cursors[phase] = idx + 1
				return candidates[idx], true
			}
		}
		for idx := 0; idx < cursors[phase] && idx < len(candidates); idx++ {
			if orderLineMatches(candidates[idx].Line, quoted) {
				return candidates[idx], true
			}
		}
	}

	for idx, cand := range all {
		if globalMatched[idx] {
			continue
		}
		if orderLineMatches(cand.Line, quoted) {
			globalMatched[idx] = true
			return cand, true
		}
	}

	for _, cand := range all {
		if orderLineMatches(cand.Line, quoted) {
			return cand, true
		}
	}

	return FormattedOrderLine{}, false
}

func orderLineMatches(emitted, quoted string) bool {
	if emitted == quoted {
		return true
	}
	if strings.TrimSpace(emitted) == strings.TrimSpace(quoted) {
		return true
	}
	// The engine truncates quoted lines at 254 bytes plus newline...
	if len(emitted) > 254 && emitted[:254] == quoted {
		return true
	}
	return false
}

func normalizeOrderPhase(phase string) string {
	switch strings.ToLower(strings.TrimSpace(phase)) {
	case "combat":
		return OrderPhaseCombat
	case "pre_departure", "pre-departure":
		return OrderPhasePreDeparture
	case "jumps", "jump":
		return OrderPhaseJumps
	case "production":
		return OrderPhaseProduction
	case "post_arrival", "post-arrival":
		return OrderPhasePostArrival
	case "strikes", "strike":
		return OrderPhaseStrikes
	default:
		return strings.ToLower(strings.TrimSpace(phase))
	}
}

func loadRevisionDetails(ctx context.Context, orderRows []models.Order) (revisionDetails, error) {
	d := revisionDetails{
		combats:       make(map[int64]models.OrderCombat),
		movements:     make(map[int64]models.OrderMovement),
		shipActions:   make(map[int64]models.OrderShipAction),
		shipBuilds:    make(map[int64]models.OrderShipBuild),
		itemActions:   make(map[int64]models.OrderItemAction),
		colonyActions: make(map[int64]models.OrderColonyAction),
		techActions:   make(map[int64]models.OrderTechAction),
		diplomacy:     make(map[int64]models.OrderDiplomacy),
	}
	if len(orderRows) == 0 {
		return d, nil
	}

	ids := make([]int64, len(orderRows))
	for i, o := range orderRows {
		ids[i] = o.ID
	}

	loadTable := func(table string, dest func([]int64) error) error {
		for chunk := range slices.Chunk(ids, 200) {
			if err := dest(chunk); err != nil {
				return fmt.Errorf("load %s: %w", table, err)
			}
		}
		return nil
	}

	if err := loadTable("order_combats", func(chunk []int64) error {
		rows, err := db.Table("order_combats").WhereIn("order_id", chunk).Get[models.OrderCombat](ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d.combats[r.OrderID] = r
		}
		return nil
	}); err != nil {
		return d, err
	}

	if err := loadTable("order_movements", func(chunk []int64) error {
		rows, err := db.Table("order_movements").WhereIn("order_id", chunk).Get[models.OrderMovement](ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d.movements[r.OrderID] = r
		}
		return nil
	}); err != nil {
		return d, err
	}

	if err := loadTable("order_ship_actions", func(chunk []int64) error {
		rows, err := db.Table("order_ship_actions").WhereIn("order_id", chunk).Get[models.OrderShipAction](ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d.shipActions[r.OrderID] = r
		}
		return nil
	}); err != nil {
		return d, err
	}

	if err := loadTable("order_ship_builds", func(chunk []int64) error {
		rows, err := db.Table("order_ship_builds").WhereIn("order_id", chunk).Get[models.OrderShipBuild](ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d.shipBuilds[r.OrderID] = r
		}
		return nil
	}); err != nil {
		return d, err
	}

	if err := loadTable("order_item_actions", func(chunk []int64) error {
		rows, err := db.Table("order_item_actions").WhereIn("order_id", chunk).Get[models.OrderItemAction](ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d.itemActions[r.OrderID] = r
		}
		return nil
	}); err != nil {
		return d, err
	}

	if err := loadTable("order_colony_actions", func(chunk []int64) error {
		rows, err := db.Table("order_colony_actions").WhereIn("order_id", chunk).Get[models.OrderColonyAction](ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d.colonyActions[r.OrderID] = r
		}
		return nil
	}); err != nil {
		return d, err
	}

	if err := loadTable("order_tech_actions", func(chunk []int64) error {
		rows, err := db.Table("order_tech_actions").WhereIn("order_id", chunk).Get[models.OrderTechAction](ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d.techActions[r.OrderID] = r
		}
		return nil
	}); err != nil {
		return d, err
	}

	if err := loadTable("order_diplomacy", func(chunk []int64) error {
		rows, err := db.Table("order_diplomacy").WhereIn("order_id", chunk).Get[models.OrderDiplomacy](ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d.diplomacy[r.OrderID] = r
		}
		return nil
	}); err != nil {
		return d, err
	}

	return d, nil
}

func loadOrderFormatContext(ctx context.Context, gameID int64, turnNo int, speciesID int64) (*orderFormatContext, error) {
	wsRows, err := selectAsOf[models.WorldSpecies](ctx, tableWorldSpecies, gameID, turnNo, nil)
	if err != nil {
		return nil, fmt.Errorf("load species names for orders: %w", err)
	}
	speciesNames := make(map[int64]string, len(wsRows))
	for _, r := range wsRows {
		speciesNames[r.SpeciesID] = r.Name
	}

	namplaRows, err := selectAsOf[models.WorldNampla](ctx, tableWorldNamplas, gameID, turnNo, []asOfFilter{
		{column: "species_id", value: speciesID},
	})
	if err != nil {
		return nil, fmt.Errorf("load nampla names for orders: %w", err)
	}
	namplaNames := make(map[int]string, len(namplaRows))
	for _, np := range namplaRows {
		namplaNames[np.Idx] = np.Name
	}

	shipRows, err := selectAsOf[models.WorldShip](ctx, tableWorldShips, gameID, turnNo, nil)
	if err != nil {
		return nil, fmt.Errorf("load ships for orders: %w", err)
	}
	ships := make(map[int]models.WorldShip)
	shipsByName := make(map[string]models.WorldShip)
	otherShips := make(map[int64]map[int]models.WorldShip)
	for _, sh := range shipRows {
		if sh.SpeciesID == speciesID {
			ships[sh.Idx] = sh
			if sh.PN != 99 {
				shipsByName[strings.ToUpper(sh.Name)] = sh
			}
			continue
		}
		if otherShips[sh.SpeciesID] == nil {
			otherShips[sh.SpeciesID] = make(map[int]models.WorldShip)
		}
		otherShips[sh.SpeciesID][sh.Idx] = sh
	}

	return &orderFormatContext{
		speciesID:     speciesID,
		speciesNames:  speciesNames,
		namplaNames:   namplaNames,
		ships:         ships,
		shipsByName:   shipsByName,
		builtShipRefs: make(map[string]string),
		otherShips:    otherShips,
	}, nil
}

func (f *orderFormatContext) producingPlanetFor(ord models.Order, d *revisionDetails) string {
	if r, ok := d.shipBuilds[ord.ID]; ok {
		return f.resolveNamplaName(r.ProducingNamplaIdx, r.ProducingNamplaName)
	}
	if r, ok := d.itemActions[ord.ID]; ok {
		return f.resolveNamplaName(r.ProducingNamplaIdx, r.ProducingNamplaName)
	}
	if r, ok := d.shipActions[ord.ID]; ok {
		return f.resolveNamplaName(r.ProducingNamplaIdx, r.ProducingNamplaName)
	}
	if r, ok := d.techActions[ord.ID]; ok {
		return f.resolveNamplaName(r.ProducingNamplaIdx, r.ProducingNamplaName)
	}
	if r, ok := d.colonyActions[ord.ID]; ok {
		return f.resolveNamplaName(r.NamplaIdx, r.NamplaName)
	}
	return ""
}

func (f *orderFormatContext) resolveSpeciesName(speciesID *int64) string {
	if speciesID == nil {
		return ""
	}
	return f.speciesNames[*speciesID]
}

func (f *orderFormatContext) resolveNamplaName(idx *int, name *string) string {
	if idx != nil {
		if resolved, ok := f.namplaNames[*idx]; ok && resolved != "" {
			return resolved
		}
	}
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if len(trimmed) >= 3 && strings.EqualFold(trimmed[:3], "PL ") {
			trimmed = strings.TrimSpace(trimmed[3:])
		}
		return trimmed
	}
	return ""
}

func (f *orderFormatContext) resolveShipRef(idx *int, name *string) string {
	return f.resolveShipRefFor(f.speciesID, idx, name)
}

func (f *orderFormatContext) resolveShipRefFor(ownerSpeciesID int64, idx *int, name *string) string {
	shipMap := f.ships
	if ownerSpeciesID != f.speciesID {
		shipMap = f.otherShips[ownerSpeciesID]
	}
	if idx != nil && shipMap != nil {
		if sh, ok := shipMap[*idx]; ok {
			return formatWorldShipRef(sh)
		}
	}
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if ownerSpeciesID == f.speciesID {
			if sh, ok := f.shipsByName[strings.ToUpper(trimmed)]; ok {
				return formatWorldShipRef(sh)
			}
			if built, ok := f.builtShipRefs[strings.ToUpper(trimmed)]; ok {
				return built
			}
		} else if shipMap != nil {
			for _, sh := range shipMap {
				if sh.PN != 99 && strings.EqualFold(sh.Name, trimmed) {
					return formatWorldShipRef(sh)
				}
			}
		}
		return trimmed
	}
	return ""
}

func formatWorldShipRef(sh models.WorldShip) string {
	abbr := "TR"
	if sh.Class >= 0 && sh.Class < len(enginemodel.ShipAbbr) {
		abbr = enginemodel.ShipAbbr[sh.Class]
	}
	suffix := ""
	if sh.ShipType >= 0 && sh.ShipType < len(enginemodel.ShipType) {
		suffix = enginemodel.ShipType[sh.ShipType]
	}
	if sh.Class == enginemodel.TR {
		return fmt.Sprintf("%s%d%s %s", abbr, sh.Tonnage, suffix, sh.Name)
	}
	return fmt.Sprintf("%s%s %s", abbr, suffix, sh.Name)
}

func formatShipClassCode(shipClass *string, tonnage *int, subLight bool) string {
	if shipClass == nil {
		return ""
	}
	cls := strings.ToUpper(strings.TrimSpace(*shipClass))
	if cls == "TR" && tonnage != nil && *tonnage > 0 {
		cls = fmt.Sprintf("TR%d", *tonnage)
	}
	if subLight && (len(cls) == 2 || (strings.HasPrefix(cls, "TR") && !strings.HasSuffix(cls, "S"))) {
		cls += "S"
	}
	return cls
}

func (f *orderFormatContext) formatTransferPoint(shipIdx *int, shipName *string, namplaIdx *int, namplaName *string) string {
	if shipIdx != nil || (shipName != nil && strings.TrimSpace(*shipName) != "") {
		return f.resolveShipRef(shipIdx, shipName)
	}
	if planet := f.resolveNamplaName(namplaIdx, namplaName); planet != "" {
		return "PL " + planet
	}
	return ""
}

func (f *orderFormatContext) formatLocation(m models.OrderMovement) string {
	if planet := f.resolveNamplaName(m.DestNamplaIdx, m.DestNamplaName); planet != "" {
		return "PL " + planet
	}
	if m.DestX != nil && m.DestY != nil && m.DestZ != nil {
		if m.DestPN != nil && *m.DestPN > 0 {
			return fmt.Sprintf("%d %d %d %d", *m.DestX, *m.DestY, *m.DestZ, *m.DestPN)
		}
		return fmt.Sprintf("%d %d %d", *m.DestX, *m.DestY, *m.DestZ)
	}
	return ""
}

func (f *orderFormatContext) formatOrder(phase string, ord models.Order, d *revisionDetails) (string, []string, error) {
	kind := strings.ToLower(strings.TrimSpace(ord.Kind))

	switch kind {
	case "battle":
		c, ok := d.combats[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_combats row")
		}
		return fmt.Sprintf("Battle %d %d %d", c.BattleX, c.BattleY, c.BattleZ), nil, nil

	case "haven":
		c, ok := d.combats[ord.ID]
		if !ok || c.HavenX == nil || c.HavenY == nil || c.HavenZ == nil {
			return "", nil, fmt.Errorf("missing haven coordinates")
		}
		return fmt.Sprintf("Haven %d %d %d", *c.HavenX, *c.HavenY, *c.HavenZ), nil, nil

	case "engage":
		c, ok := d.combats[ord.ID]
		if !ok || c.EngageOption == nil {
			return "", nil, fmt.Errorf("missing engage option")
		}
		if c.PN != nil && *c.PN > 0 {
			return fmt.Sprintf("Engage %d %d", *c.EngageOption, *c.PN), nil, nil
		}
		return fmt.Sprintf("Engage %d", *c.EngageOption), nil, nil

	case "target":
		c, ok := d.combats[ord.ID]
		if !ok || c.Target == nil {
			return "", nil, fmt.Errorf("missing target")
		}
		return fmt.Sprintf("Target %d", *c.Target), nil, nil

	case "withdraw":
		c, ok := d.combats[ord.ID]
		if !ok || c.TransportAge == nil || c.WarshipAge == nil || c.FleetPercent == nil {
			return "", nil, fmt.Errorf("missing withdraw parameters")
		}
		return fmt.Sprintf("Withdraw %d %d %d", *c.TransportAge, *c.WarshipAge, *c.FleetPercent), nil, nil

	case "attack", "hijack":
		verb := "Attack"
		if kind == "hijack" {
			verb = "Hijack"
		}
		c, ok := d.combats[ord.ID]
		if !ok {
			return verb + " 0", nil, nil
		}
		if c.TargetSpeciesID != nil {
			return fmt.Sprintf("%s SP %s", verb, f.resolveSpeciesName(c.TargetSpeciesID)), nil, nil
		}
		if c.DistortedNo != nil {
			return fmt.Sprintf("%s SP %d", verb, *c.DistortedNo), nil, nil
		}
		return verb + " 0", nil, nil

	case "summary":
		return "Summary", nil, nil

	case "hide":
		if phase == OrderPhaseCombat || phase == OrderPhaseStrikes {
			c, ok := d.combats[ord.ID]
			if !ok {
				return "", nil, fmt.Errorf("missing order_combats row for hide")
			}
			return fmt.Sprintf("Hide %s", f.resolveShipRef(c.ShipIdx, c.ShipName)), nil, nil
		}
		return "Hide", nil, nil

	case "ally":
		dip, ok := d.diplomacy[ord.ID]
		if !ok || dip.TargetSpeciesID == nil {
			return "", nil, fmt.Errorf("missing target species for ally")
		}
		return fmt.Sprintf("Ally SP %s", f.resolveSpeciesName(dip.TargetSpeciesID)), nil, nil

	case "enemy", "neutral":
		verb := "Enemy"
		if kind == "neutral" {
			verb = "Neutral"
		}
		if dip, ok := d.diplomacy[ord.ID]; ok && dip.TargetSpeciesID != nil {
			return fmt.Sprintf("%s SP %s", verb, f.resolveSpeciesName(dip.TargetSpeciesID)), nil, nil
		}
		return verb + " 0", nil, nil

	case "send":
		dip, ok := d.diplomacy[ord.ID]
		if !ok || dip.Amount == nil || dip.TargetSpeciesID == nil {
			return "", nil, fmt.Errorf("missing amount or target species for send")
		}
		return fmt.Sprintf("Send %d SP %s", *dip.Amount, f.resolveSpeciesName(dip.TargetSpeciesID)), nil, nil

	case "message":
		dip, ok := d.diplomacy[ord.ID]
		if !ok || dip.TargetSpeciesID == nil {
			return "", nil, fmt.Errorf("missing target species for message")
		}
		var body []string
		if dip.MessageText != nil && *dip.MessageText != "" {
			raw := strings.ReplaceAll(*dip.MessageText, "\r\n", "\n")
			raw = strings.TrimSuffix(raw, "\n")
			body = strings.Split(raw, "\n")
		}
		body = append(body, "ZZZ")
		return fmt.Sprintf("Message SP %s", f.resolveSpeciesName(dip.TargetSpeciesID)), body, nil

	case "jump":
		m, ok := d.movements[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_movements row for jump")
		}
		return fmt.Sprintf("Jump %s, %s", f.resolveShipRef(m.ShipIdx, m.ShipName), f.formatLocation(m)), nil, nil

	case "pjump":
		m, ok := d.movements[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_movements row for pjump")
		}
		portalOwner := f.speciesID
		if m.PortalSpeciesID != nil {
			portalOwner = *m.PortalSpeciesID
		}
		portal := f.resolveShipRefFor(portalOwner, m.PortalShipIdx, m.PortalShipName)
		return fmt.Sprintf("Pjump %s, %s, %s", f.resolveShipRef(m.ShipIdx, m.ShipName), f.formatLocation(m), portal), nil, nil

	case "move":
		m, ok := d.movements[ord.ID]
		if !ok || m.DestX == nil || m.DestY == nil || m.DestZ == nil {
			return "", nil, fmt.Errorf("missing destination for move")
		}
		return fmt.Sprintf("Move %s, %d %d %d", f.resolveShipRef(m.ShipIdx, m.ShipName), *m.DestX, *m.DestY, *m.DestZ), nil, nil

	case "wormhole":
		m, ok := d.movements[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_movements row for wormhole")
		}
		ship := f.resolveShipRef(m.ShipIdx, m.ShipName)
		if planet := f.resolveNamplaName(m.DestNamplaIdx, m.DestNamplaName); planet != "" {
			return fmt.Sprintf("Wormhole %s, PL %s", ship, planet), nil, nil
		}
		return fmt.Sprintf("Wormhole %s", ship), nil, nil

	case "land", "orbit":
		verb := "Land"
		if kind == "orbit" {
			verb = "Orbit"
		}
		m, ok := d.movements[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_movements row for %s", kind)
		}
		ship := f.resolveShipRef(m.ShipIdx, m.ShipName)
		if planet := f.resolveNamplaName(m.DestNamplaIdx, m.DestNamplaName); planet != "" {
			return fmt.Sprintf("%s %s, PL %s", verb, ship, planet), nil, nil
		}
		if m.DestPN != nil && *m.DestPN > 0 {
			return fmt.Sprintf("%s %s, %d", verb, ship, *m.DestPN), nil, nil
		}
		return fmt.Sprintf("%s %s", verb, ship), nil, nil

	case "deep":
		if m, ok := d.movements[ord.ID]; ok {
			return fmt.Sprintf("Deep %s", f.resolveShipRef(m.ShipIdx, m.ShipName)), nil, nil
		}
		if s, ok := d.shipActions[ord.ID]; ok {
			return fmt.Sprintf("Deep %s", f.resolveShipRef(s.ShipIdx, s.ShipName)), nil, nil
		}
		return "", nil, fmt.Errorf("missing ship for deep")

	case "destroy", "scan", "unload", "telescope":
		verb := strings.ToUpper(kind[:1]) + kind[1:]
		s, ok := d.shipActions[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_ship_actions row for %s", kind)
		}
		return fmt.Sprintf("%s %s", verb, f.resolveShipRef(s.ShipIdx, s.ShipName)), nil, nil

	case "upgrade":
		s, ok := d.shipActions[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_ship_actions row for upgrade")
		}
		ship := f.resolveShipRef(s.ShipIdx, s.ShipName)
		if s.Amount != nil {
			return fmt.Sprintf("Upgrade %s, %d", ship, *s.Amount), nil, nil
		}
		return fmt.Sprintf("Upgrade %s", ship), nil, nil

	case "repair":
		s, ok := d.shipActions[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_ship_actions row for repair")
		}
		if s.ShipIdx != nil || (s.ShipName != nil && strings.TrimSpace(*s.ShipName) != "") {
			ship := f.resolveShipRef(s.ShipIdx, s.ShipName)
			if s.Amount != nil {
				return fmt.Sprintf("Repair %s, %d", ship, *s.Amount), nil, nil
			}
			return fmt.Sprintf("Repair %s", ship), nil, nil
		}
		if s.X != nil && s.Y != nil && s.Z != nil {
			if s.Amount != nil {
				return fmt.Sprintf("Repair %d %d %d %d", *s.X, *s.Y, *s.Z, *s.Amount), nil, nil
			}
			return fmt.Sprintf("Repair %d %d %d", *s.X, *s.Y, *s.Z), nil, nil
		}
		return "", nil, fmt.Errorf("missing ship or coordinates for repair")

	case "production":
		c, ok := d.colonyActions[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_colony_actions row for production")
		}
		return fmt.Sprintf("Production PL %s", f.resolveNamplaName(c.NamplaIdx, c.NamplaName)), nil, nil

	case "build":
		if it, ok := d.itemActions[ord.ID]; ok {
			qty := 0
			if it.Quantity != nil {
				qty = *it.Quantity
			}
			item := ""
			if it.Item != nil {
				item = strings.ToUpper(strings.TrimSpace(*it.Item))
			}
			dst := f.formatTransferPoint(it.DstShipIdx, it.DstShipName, it.DstNamplaIdx, it.DstNamplaName)
			if dst != "" {
				return fmt.Sprintf("Build %d %s, %s", qty, item, dst), nil, nil
			}
			return fmt.Sprintf("Build %d %s", qty, item), nil, nil
		}
		sb, ok := d.shipBuilds[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_item_actions or order_ship_builds row for build")
		}
		cls := formatShipClassCode(sb.ShipClass, sb.Tonnage, sb.SubLight)
		name := ""
		if sb.ShipName != nil {
			name = strings.TrimSpace(*sb.ShipName)
		}
		if cls != "" && name != "" {
			f.builtShipRefs[strings.ToUpper(name)] = cls + " " + name
		}
		if sb.Amount != nil {
			return fmt.Sprintf("Build %s %s, %d", cls, name, *sb.Amount), nil, nil
		}
		return fmt.Sprintf("Build %s %s", cls, name), nil, nil

	case "continue":
		sb, ok := d.shipBuilds[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_ship_builds row for continue")
		}
		ship := f.resolveShipRef(sb.TargetShipIdx, sb.ShipName)
		if sb.ShipClass != nil && strings.TrimSpace(*sb.ShipClass) != "" && sb.TargetShipIdx == nil {
			ship = fmt.Sprintf("%s %s", formatShipClassCode(sb.ShipClass, sb.Tonnage, sb.SubLight), strings.TrimSpace(derefString(sb.ShipName)))
		}
		if sb.Amount != nil {
			return fmt.Sprintf("Continue %s, %d", ship, *sb.Amount), nil, nil
		}
		return fmt.Sprintf("Continue %s", ship), nil, nil

	case "ibuild":
		if it, ok := d.itemActions[ord.ID]; ok {
			qty := 0
			if it.Quantity != nil {
				qty = *it.Quantity
			}
			item := strings.ToUpper(strings.TrimSpace(derefString(it.Item)))
			return fmt.Sprintf("Ibuild SP %s, %d %s", f.resolveSpeciesName(it.TargetSpeciesID), qty, item), nil, nil
		}
		sb, ok := d.shipBuilds[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_item_actions or order_ship_builds row for ibuild")
		}
		cls := formatShipClassCode(sb.ShipClass, sb.Tonnage, sb.SubLight)
		name := strings.TrimSpace(derefString(sb.ShipName))
		if sb.Amount != nil {
			return fmt.Sprintf("Ibuild SP %s, %s %s, %d", f.resolveSpeciesName(sb.TargetSpeciesID), cls, name, *sb.Amount), nil, nil
		}
		return fmt.Sprintf("Ibuild SP %s, %s %s", f.resolveSpeciesName(sb.TargetSpeciesID), cls, name), nil, nil

	case "icontinue":
		sb, ok := d.shipBuilds[ord.ID]
		if !ok || sb.TargetSpeciesID == nil {
			return "", nil, fmt.Errorf("missing order_ship_builds row for icontinue")
		}
		ship := f.resolveShipRefFor(*sb.TargetSpeciesID, sb.TargetShipIdx, sb.ShipName)
		if sb.ShipClass != nil && strings.TrimSpace(*sb.ShipClass) != "" && sb.TargetShipIdx == nil {
			ship = fmt.Sprintf("%s %s", formatShipClassCode(sb.ShipClass, sb.Tonnage, sb.SubLight), strings.TrimSpace(derefString(sb.ShipName)))
		}
		if sb.Amount != nil {
			return fmt.Sprintf("Icontinue SP %s, %s, %d", f.resolveSpeciesName(sb.TargetSpeciesID), ship, *sb.Amount), nil, nil
		}
		return fmt.Sprintf("Icontinue SP %s, %s", f.resolveSpeciesName(sb.TargetSpeciesID), ship), nil, nil

	case "base":
		sb, ok := d.shipBuilds[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_ship_builds row for base")
		}
		src := f.formatTransferPoint(sb.SrcShipIdx, sb.SrcShipName, sb.SrcNamplaIdx, sb.SrcNamplaName)
		baseName := strings.TrimSpace(derefString(sb.ShipName))
		if sb.TargetShipIdx != nil {
			if sh, ok := f.ships[*sb.TargetShipIdx]; ok {
				baseName = sh.Name
			}
		}
		if baseName != "" {
			f.builtShipRefs[strings.ToUpper(baseName)] = "BA " + baseName
		}
		if sb.Quantity != nil {
			return fmt.Sprintf("Base %d %s, BA %s", *sb.Quantity, src, baseName), nil, nil
		}
		return fmt.Sprintf("Base %s, BA %s", src, baseName), nil, nil

	case "transfer":
		it, ok := d.itemActions[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_item_actions row for transfer")
		}
		qty := 0
		if it.Quantity != nil {
			qty = *it.Quantity
		}
		item := strings.ToUpper(strings.TrimSpace(derefString(it.Item)))
		src := f.formatTransferPoint(it.SrcShipIdx, it.SrcShipName, it.SrcNamplaIdx, it.SrcNamplaName)
		dst := f.formatTransferPoint(it.DstShipIdx, it.DstShipName, it.DstNamplaIdx, it.DstNamplaName)
		return fmt.Sprintf("Transfer %d %s, %s, %s", qty, item, src, dst), nil, nil

	case "install":
		it, ok := d.itemActions[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_item_actions row for install")
		}
		planet := f.resolveNamplaName(it.DstNamplaIdx, it.DstNamplaName)
		if it.Item != nil && strings.TrimSpace(*it.Item) != "" {
			qty := 0
			if it.Quantity != nil {
				qty = *it.Quantity
			}
			return fmt.Sprintf("Install %d %s, PL %s", qty, strings.ToUpper(strings.TrimSpace(*it.Item)), planet), nil, nil
		}
		return fmt.Sprintf("Install PL %s", planet), nil, nil

	case "recycle":
		if it, ok := d.itemActions[ord.ID]; ok {
			if it.Item != nil && strings.TrimSpace(*it.Item) != "" {
				qty := 0
				if it.Quantity != nil {
					qty = *it.Quantity
				}
				return fmt.Sprintf("Recycle %d %s", qty, strings.ToUpper(strings.TrimSpace(*it.Item))), nil, nil
			}
			if it.SrcShipIdx != nil || (it.SrcShipName != nil && strings.TrimSpace(*it.SrcShipName) != "") {
				return fmt.Sprintf("Recycle %s", f.resolveShipRef(it.SrcShipIdx, it.SrcShipName)), nil, nil
			}
		}
		if s, ok := d.shipActions[ord.ID]; ok {
			return fmt.Sprintf("Recycle %s", f.resolveShipRef(s.ShipIdx, s.ShipName)), nil, nil
		}
		return "", nil, fmt.Errorf("missing item or ship for recycle")

	case "develop":
		c, ok := d.colonyActions[ord.ID]
		if !ok {
			return "Develop", nil, nil
		}
		var parts []string
		if c.Amount != nil {
			parts = append(parts, fmt.Sprintf("%d", *c.Amount))
		}
		if target := f.resolveNamplaName(c.TargetNamplaIdx, c.TargetNamplaName); target != "" {
			parts = append(parts, "PL "+target)
			if c.ShipIdx != nil || (c.ShipName != nil && strings.TrimSpace(*c.ShipName) != "") {
				parts = append(parts, f.resolveShipRef(c.ShipIdx, c.ShipName))
			}
		}
		if len(parts) == 0 {
			return "Develop", nil, nil
		}
		return "Develop " + strings.Join(parts, ", "), nil, nil

	case "ambush", "intercept":
		verb := "Ambush"
		if kind == "intercept" {
			verb = "Intercept"
		}
		amount := 0
		if c, ok := d.colonyActions[ord.ID]; ok && c.Amount != nil {
			amount = *c.Amount
		}
		return fmt.Sprintf("%s %d", verb, amount), nil, nil

	case "shipyard":
		return "Shipyard", nil, nil

	case "disband":
		c, ok := d.colonyActions[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_colony_actions row for disband")
		}
		return fmt.Sprintf("Disband PL %s", f.resolveNamplaName(c.NamplaIdx, c.NamplaName)), nil, nil

	case "name":
		c, ok := d.colonyActions[ord.ID]
		if !ok || c.X == nil || c.Y == nil || c.Z == nil || c.PN == nil {
			return "", nil, fmt.Errorf("missing coordinates for name")
		}
		return fmt.Sprintf("Name %d %d %d %d, PL %s", *c.X, *c.Y, *c.Z, *c.PN, strings.TrimSpace(derefString(c.PlanetName))), nil, nil

	case "terraform":
		c, ok := d.colonyActions[ord.ID]
		if !ok {
			return "", nil, fmt.Errorf("missing order_colony_actions row for terraform")
		}
		planet := f.resolveNamplaName(c.NamplaIdx, c.NamplaName)
		if c.Amount != nil {
			return fmt.Sprintf("Terraform %d, PL %s", *c.Amount, planet), nil, nil
		}
		return fmt.Sprintf("Terraform PL %s", planet), nil, nil

	case "visited":
		c, ok := d.colonyActions[ord.ID]
		if !ok || c.X == nil || c.Y == nil || c.Z == nil {
			return "", nil, fmt.Errorf("missing coordinates for visited")
		}
		return fmt.Sprintf("Visited %d %d %d", *c.X, *c.Y, *c.Z), nil, nil

	case "research":
		t, ok := d.techActions[ord.ID]
		if !ok || t.Tech == nil {
			return "", nil, fmt.Errorf("missing order_tech_actions row for research")
		}
		amount := 0
		if t.Amount != nil {
			amount = *t.Amount
		}
		return fmt.Sprintf("Research %d %s", amount, strings.ToUpper(strings.TrimSpace(*t.Tech))), nil, nil

	case "teach":
		t, ok := d.techActions[ord.ID]
		if !ok || t.Tech == nil || t.TargetSpeciesID == nil {
			return "", nil, fmt.Errorf("missing order_tech_actions row for teach")
		}
		tech := strings.ToUpper(strings.TrimSpace(*t.Tech))
		sp := f.resolveSpeciesName(t.TargetSpeciesID)
		if t.Amount != nil {
			return fmt.Sprintf("Teach %s %d SP %s", tech, *t.Amount, sp), nil, nil
		}
		return fmt.Sprintf("Teach %s SP %s", tech, sp), nil, nil

	case "estimate":
		t, ok := d.techActions[ord.ID]
		if !ok || t.TargetSpeciesID == nil {
			return "", nil, fmt.Errorf("missing order_tech_actions row for estimate")
		}
		return fmt.Sprintf("Estimate SP %s", f.resolveSpeciesName(t.TargetSpeciesID)), nil, nil

	case "auto":
		return "Auto", nil, nil

	default:
		return "", nil, fmt.Errorf("unsupported order kind %q", ord.Kind)
	}
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
