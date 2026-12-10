package actions

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	enginemodel "app/engine/model"
	"app/engine/orders"
	"app/models"
)

func ValidateOrderRevision(
	ctx context.Context,
	gameID int64,
	turnNo int,
	species *models.Species,
	revisionID int64,
) (OrderValidationResult, error) {
	asOfTurn := max(0, turnNo-1)
	snapshot, err := loadSpeciesOrderSnapshot(ctx, gameID, asOfTurn, species)
	if err != nil {
		return OrderValidationResult{}, err
	}

	entries, err := loadRevisionEntries(ctx, revisionID)
	if err != nil {
		return OrderValidationResult{}, err
	}

	formatted, fmtErr := FormatOrderRevision(ctx, gameID, turnNo, species.ID, revisionID)
	result := validateOrderEntriesWithSnapshot(snapshot, entries, formatted)
	if fmtErr != nil {
		result.Errors = append(result.Errors, OrderValidationIssue{
			Phase:    OrderPhaseProduction,
			Severity: "error",
			Message:  fmt.Sprintf("Could not format canonical orders: %v", fmtErr),
		})
		result.Valid = false
	}
	return result, nil
}

type sectorPos struct {
	x int
	y int
	z int
}

type namedPlanetDraft struct {
	name string
	x    int
	y    int
	z    int
	pn   int
}

type createdShipDraft struct {
	name       string
	isStarbase bool
	x          int
	y          int
	z          int
}

type orderValidationState struct {
	snap                  speciesOrderSnapshot
	itemByCode            map[string]OrderItemSpec
	classByCode           map[string]OrderShipClassSpec
	techVals              map[string]int
	effectiveRelation     map[int64]string
	namedPlanets          map[string]namedPlanetDraft
	createdShips          map[string]createdShipDraft
	shipProjectedSector   map[int]*sectorPos
	destroyedShips        map[int]bool
	telescopedBases       map[string]bool
	totalSentEUs          int
	autoSeen              bool
	shipyardUsed          map[int]int
	shipyardBuilt         map[int]bool
	colonySpent           map[int]int
	colonyPlanetOnlySpend map[int]int
	colonyTreasuryDraw    map[int]int
	colonyHasOrders       map[int]bool
	newShipNames          map[string]bool
	jumpedShips           map[int]bool

	battlePhase   string
	battle        *sectorPos
	battleSectors map[sectorPos]bool
	engageCount   int
}

// maxBattleEngageOptions mirrors maxEngageOptions in engine/combat.go.
const maxBattleEngageOptions = 20

func validateOrderEntriesWithSnapshot(
	snap speciesOrderSnapshot,
	entries []OrderEntry,
	formatted FormattedOrders,
) OrderValidationResult {
	res := OrderValidationResult{
		Valid:    true,
		Errors:   []OrderValidationIssue{},
		Warnings: []OrderValidationIssue{},
	}

	addErr := func(e OrderEntry, field, msg string) {
		res.Errors = append(res.Errors, OrderValidationIssue{
			OrderID:  e.ID,
			Phase:    e.Phase,
			Seq:      e.Seq,
			Kind:     e.Kind,
			Field:    field,
			Severity: "error",
			Message:  msg,
		})
	}
	addWarn := func(e OrderEntry, field, msg string) {
		res.Warnings = append(res.Warnings, OrderValidationIssue{
			OrderID:  e.ID,
			Phase:    e.Phase,
			Seq:      e.Seq,
			Kind:     e.Kind,
			Field:    field,
			Severity: "warning",
			Message:  msg,
		})
	}

	itemByCode := make(map[string]OrderItemSpec, len(snap.catalog.Items))
	for _, it := range snap.catalog.Items {
		itemByCode[it.Code] = it
	}
	classByCode := make(map[string]OrderShipClassSpec, len(snap.catalog.ShipClasses))
	for _, sc := range snap.catalog.ShipClasses {
		classByCode[sc.Code] = sc
	}

	techVals := map[string]int{
		"MI": snap.species.Techs.MI,
		"MA": snap.species.Techs.MA,
		"ML": snap.species.Techs.ML,
		"GV": snap.species.Techs.GV,
		"LS": snap.species.Techs.LS,
		"BI": snap.species.Techs.BI,
	}

	effectiveRelation := make(map[int64]string, len(snap.knownSpecies))
	for _, sp := range snap.knownSpecies {
		effectiveRelation[sp.SpeciesID] = sp.Relation
	}
	shipProjectedSector := make(map[int]*sectorPos, len(snap.ships))
	for _, sh := range snap.ships {
		pos := sectorPos{x: sh.X, y: sh.Y, z: sh.Z}
		shipProjectedSector[sh.Idx] = &pos
	}

	st := &orderValidationState{
		snap:                  snap,
		itemByCode:            itemByCode,
		classByCode:           classByCode,
		techVals:              techVals,
		effectiveRelation:     effectiveRelation,
		namedPlanets:          make(map[string]namedPlanetDraft),
		createdShips:          make(map[string]createdShipDraft),
		shipProjectedSector:   shipProjectedSector,
		destroyedShips:        make(map[int]bool),
		telescopedBases:       make(map[string]bool),
		shipyardUsed:          make(map[int]int),
		shipyardBuilt:         make(map[int]bool),
		colonySpent:           make(map[int]int),
		colonyPlanetOnlySpend: make(map[int]int),
		colonyTreasuryDraw:    make(map[int]int),
		colonyHasOrders:       make(map[int]bool),
		newShipNames:          make(map[string]bool),
		jumpedShips:           make(map[int]bool),
	}

	for _, e := range entries {
		phase := normalizeOrderPhase(e.Phase)
		kind := strings.ToLower(strings.TrimSpace(e.Kind))

		sec, ok := sectionForPhase(phase)
		if !ok {
			addErr(e, "phase", fmt.Sprintf("Unknown order phase %q.", e.Phase))
			continue
		}
		if !isVerbAllowedInSection(sec, kind) || (phase == OrderPhasePostArrival && kind == "tech") {
			addErr(e, "kind", fmt.Sprintf("Order %q is not allowed in the %s phase.", kind, phase))
			continue
		}

		switch phase {
		case OrderPhasePreDeparture:
			validateSequencePhaseEntry(st, e, OrderPhasePreDeparture, kind, addErr, addWarn)
		case OrderPhaseJumps:
			validateJumpEntry(st, e, kind, addErr, addWarn)
		case OrderPhaseProduction:
			validateProductionEntry(st, e, kind, addErr, addWarn)
		case OrderPhasePostArrival:
			validateSequencePhaseEntry(st, e, OrderPhasePostArrival, kind, addErr, addWarn)
		case OrderPhaseCombat, OrderPhaseStrikes:
			validateBattleEntry(st, e, phase, kind, addErr, addWarn)
		}
	}

	// Colony spend and treasury budget warnings.
	totalTreasuryDraw := st.totalSentEUs
	for _, col := range snap.colonies {
		if col.IsMining || col.IsResort {
			continue
		}
		spent := st.colonySpent[col.Idx]
		if col.MaxSpend != nil && spent > *col.MaxSpend {
			addWarn(OrderEntry{Phase: OrderPhaseProduction, Kind: "production"}, "budget",
				fmt.Sprintf("PL %s estimated spend (%d) exceeds its turn spending cap (%d).", col.Name, spent, *col.MaxSpend))
		}
		totalTreasuryDraw += st.colonyTreasuryDraw[col.Idx]
		if col.AvailableToSpend > 0 && !st.colonyHasOrders[col.Idx] && len(entries) > 0 {
			addWarn(OrderEntry{Phase: OrderPhaseProduction, Kind: "production"}, "budget",
				fmt.Sprintf("PL %s has %d available production with no production orders (will bank as EUs).", col.Name, col.AvailableToSpend))
		}
	}
	if totalTreasuryDraw > snap.species.EconUnits {
		addWarn(OrderEntry{Phase: OrderPhaseProduction, Kind: "production"}, "treasury",
			fmt.Sprintf("Estimated treasury draw (%d EUs) exceeds your starting balance (%d EUs).", totalTreasuryDraw, snap.species.EconUnits))
	}

	// Unordered active FTL ships warning when the player has entered orders.
	if len(entries) > 0 {
		unorderedFTL := 0
		for _, sh := range snap.ships {
			if sh.IsStarbase || sh.SubLight || sh.StatusCode == enginemodel.UnderConstruction ||
				sh.StatusCode == enginemodel.JumpedInCombat || sh.StatusCode == enginemodel.ForcedJump {
				continue
			}
			if !st.jumpedShips[sh.Idx] {
				unorderedFTL++
			}
		}
		if unorderedFTL > 0 {
			addWarn(OrderEntry{Phase: OrderPhaseJumps, Kind: "jump"}, "ships",
				fmt.Sprintf("%d active FTL %s currently have no jump order.", unorderedFTL, pluralize(unorderedFTL, "ship", "ships")))
		}
	}

	// Stateless syntax parity check via engine/orders parser.
	if len(formatted.Text) > 0 {
		validateFormattedOrdersWithParser(formatted, addErr)
	}

	res.Valid = len(res.Errors) == 0
	return res
}

func validateDiplomacyDeclaration(
	st *orderValidationState,
	e OrderEntry,
	kind string,
	addErr func(OrderEntry, string, string),
) {
	switch kind {
	case "ally":
		if e.TargetSpeciesID == nil {
			addErr(e, "target_species_id", "Ally requires selecting a met species.")
			return
		}
		if _, ok := st.snap.knownByID[*e.TargetSpeciesID]; !ok {
			addErr(e, "target_species_id", "You can only declare a met species as an ally.")
			return
		}
		st.effectiveRelation[*e.TargetSpeciesID] = "ally"
	case "enemy", "neutral":
		if e.TargetSpeciesID == nil {
			for id := range st.effectiveRelation {
				st.effectiveRelation[id] = kind
			}
			return
		}
		if _, ok := st.snap.knownByID[*e.TargetSpeciesID]; !ok {
			addErr(e, "target_species_id", fmt.Sprintf("Selected species has not been met for %s.", kind))
			return
		}
		st.effectiveRelation[*e.TargetSpeciesID] = kind
	}
}

func validateProductionEntry(
	st *orderValidationState,
	e OrderEntry,
	kind string,
	addErr func(OrderEntry, string, string),
	addWarn func(OrderEntry, string, string),
) {
	snap := st.snap
	itemByCode := st.itemByCode
	classByCode := st.classByCode
	techVals := st.techVals
	shipyardUsed := st.shipyardUsed
	shipyardBuilt := st.shipyardBuilt
	colonySpent := st.colonySpent
	colonyPlanetOnlySpend := st.colonyPlanetOnlySpend
	colonyTreasuryDraw := st.colonyTreasuryDraw
	colonyHasOrders := st.colonyHasOrders
	newShipNames := st.newShipNames

	if kind == "ally" || kind == "enemy" || kind == "neutral" {
		validateDiplomacyDeclaration(st, e, kind, addErr)
		return
	}

	prodIdx := coalesceIntPtr(e.ProducingNamplaIdx, e.NamplaIdx)
	if prodIdx == nil {
		addErr(e, "producing_nampla_idx", "Select a producing colony.")
		return
	}
	col, ok := snap.colonyByIdx[*prodIdx]
	if !ok {
		addErr(e, "producing_nampla_idx", "Selected producing colony does not exist.")
		return
	}
	colonyHasOrders[col.Idx] = true

	recordSpend := func(cost int, planetOnly bool) {
		if cost <= 0 {
			return
		}
		prev := colonySpent[col.Idx]
		colonySpent[col.Idx] = prev + cost
		if planetOnly {
			colonyPlanetOnlySpend[col.Idx] += cost
			return
		}
		availRemaining := max(0, col.AvailableToSpend-prev)
		if cost > availRemaining {
			colonyTreasuryDraw[col.Idx] += cost - availRemaining
		}
	}

	switch kind {
	case "production":
		return

	case "build":
		if col.IsMining || col.IsResort {
			addErr(e, "producing_nampla_idx", "Mining and resort colonies cannot build items or ships.")
			return
		}
		if isItemTarget(e) {
			code := strings.ToUpper(strings.TrimSpace(derefString(e.Item)))
			spec, ok := itemByCode[code]
			if !ok || !spec.Buildable {
				addErr(e, "item", fmt.Sprintf("Item %q cannot be built.", code))
				return
			}
			if !spec.Unlocked {
				addErr(e, "item", fmt.Sprintf("%s requires %s %d (you have %d).", spec.Code, spec.TechCode, spec.TechReq, techVals[spec.TechCode]))
			}
			if e.Quantity == nil || *e.Quantity < 0 {
				addErr(e, "quantity", "Quantity must be 0 or greater.")
				return
			}
			qty := *e.Quantity
			if (code == "CU" || code == "PD") && qty > col.PopUnits {
				addWarn(e, "quantity", fmt.Sprintf("Building %d %s exceeds PL %s available population (%d).", qty, code, col.Name, col.PopUnits))
			}
			if e.DstShipIdx != nil {
				dstShip, exists := snap.shipByIdx[*e.DstShipIdx]
				if !exists {
					addErr(e, "dst_ship_idx", "Destination ship does not exist.")
				} else if dstShip.X != col.X || dstShip.Y != col.Y || dstShip.Z != col.Z {
					addErr(e, "dst_ship_idx", fmt.Sprintf("Destination ship %s is not in PL %s's sector.", dstShip.ShipRef, col.Name))
				}
			}
			if e.DstNamplaIdx != nil {
				dstCol, exists := snap.colonyByIdx[*e.DstNamplaIdx]
				if !exists {
					addErr(e, "dst_nampla_idx", "Destination colony does not exist.")
				} else if dstCol.X != col.X || dstCol.Y != col.Y || dstCol.Z != col.Z {
					addErr(e, "dst_nampla_idx", fmt.Sprintf("Destination PL %s is not in PL %s's sector.", dstCol.Name, col.Name))
				}
			}
			if qty > 0 {
				recordSpend(qty*spec.Cost, false)
			}
			return
		}

		// Ship build.
		clsCode := strings.ToUpper(strings.TrimSpace(derefString(e.ShipClass)))
		clsSpec, ok := classByCode[clsCode]
		if !ok {
			addErr(e, "ship_class", fmt.Sprintf("Unknown ship class %q.", clsCode))
			return
		}
		shipName := strings.TrimSpace(derefString(e.ShipName))
		if msg := validateOrderShipName(shipName); msg != "" {
			addErr(e, "ship_name", msg)
		} else {
			upper := strings.ToUpper(shipName)
			if existing, exists := snap.shipByName[upper]; exists {
				if existing.StatusCode != enginemodel.UnderConstruction && !existing.IsStarbase {
					addErr(e, "ship_name", fmt.Sprintf("Ship name %q is already in use.", shipName))
				}
			} else if newShipNames[upper] {
				addErr(e, "ship_name", fmt.Sprintf("Duplicate new ship name %q in this revision.", shipName))
			} else {
				newShipNames[upper] = true
				st.createdShips[upper] = createdShipDraft{
					name:       shipName,
					isStarbase: clsSpec.IsStarbase,
					x:          col.X,
					y:          col.Y,
					z:          col.Z,
				}
			}
		}

		tonnage := clsSpec.BaseTonnage
		if clsSpec.VariableTonnage {
			if e.Tonnage == nil || *e.Tonnage < 1 {
				addErr(e, "tonnage", "Transport tonnage must be at least 1.")
				tonnage = 1
			} else {
				tonnage = *e.Tonnage
			}
		}
		if clsSpec.IsStarbase {
			if e.Amount == nil {
				addErr(e, "amount", "Starbase construction requires an amount (0 for planet balance, or a multiple of 100).")
			} else if *e.Amount < 0 || (*e.Amount > 0 && *e.Amount%enginemodel.ShipCost[enginemodel.BA] != 0) {
				addErr(e, "amount", "Starbase spend must be 0 or a positive multiple of 100.")
			} else if *e.Amount > 0 {
				tonnage = *e.Amount / enginemodel.ShipCost[enginemodel.BA]
			}
		} else if e.Amount != nil && *e.Amount < 0 {
			addErr(e, "amount", "Amount must be 0 or greater.")
		}

		maxTonnage := snap.species.Techs.MA / 2
		if tonnage > maxTonnage {
			addErr(e, "tonnage", fmt.Sprintf("Tonnage %d exceeds your MA/2 maximum (%d).", tonnage, maxTonnage))
		}
		if !clsSpec.IsStarbase && !e.SubLight && snap.species.Techs.GV < 1 {
			addErr(e, "sub_light", "Gravitics (GV >= 1) is required to build FTL ships; choose Sub-Light instead.")
		}

		shipyardUsed[col.Idx]++
		if shipyardUsed[col.Idx] > col.Shipyards {
			addErr(e, "ship_class", fmt.Sprintf("PL %s has %d %s, but %d ship builds are queued.", col.Name, col.Shipyards, pluralize(col.Shipyards, "shipyard", "shipyards"), shipyardUsed[col.Idx]))
		}

		fullCost := clsSpec.BaseCost
		if clsSpec.VariableTonnage {
			fullCost = enginemodel.ShipCost[enginemodel.TR] * tonnage
		}
		if !clsSpec.IsStarbase && e.SubLight {
			fullCost = (3 * fullCost) / 4
		}
		if clsSpec.IsStarbase {
			if e.Amount != nil && *e.Amount > 0 {
				recordSpend(*e.Amount, false)
			}
		} else if e.Amount == nil {
			recordSpend(fullCost, false)
		} else if *e.Amount == 0 {
			recordSpend(min(fullCost, max(0, col.AvailableToSpend-colonySpent[col.Idx])), true)
		} else {
			recordSpend(min(fullCost, *e.Amount), false)
		}

	case "continue":
		if col.IsMining || col.IsResort {
			addErr(e, "producing_nampla_idx", "Mining and resort colonies cannot continue ship construction.")
			return
		}
		shipIdx := coalesceIntPtr(e.TargetShipIdx, e.ShipIdx)
		if shipIdx == nil {
			addErr(e, "target_ship_idx", "Select a ship or starbase to continue.")
			return
		}
		sh, exists := snap.shipByIdx[*shipIdx]
		if !exists {
			addErr(e, "target_ship_idx", "Selected ship does not exist.")
			return
		}
		if sh.StatusCode != enginemodel.UnderConstruction && !sh.IsStarbase {
			addErr(e, "target_ship_idx", fmt.Sprintf("%s is already complete and is not a starbase.", sh.ShipRef))
		}
		if sh.X != col.X || sh.Y != col.Y || sh.Z != col.Z || sh.PN != col.PN {
			addErr(e, "target_ship_idx", fmt.Sprintf("%s is not at PL %s.", sh.ShipRef, col.Name))
		}
		if sh.IsStarbase {
			if e.Amount == nil {
				addErr(e, "amount", "Continuing a starbase requires an amount (0 or a multiple of 100).")
			} else if *e.Amount < 0 || (*e.Amount > 0 && *e.Amount%enginemodel.ShipCost[enginemodel.BA] != 0) {
				addErr(e, "amount", "Starbase spend must be 0 or a positive multiple of 100.")
			}
		} else if e.Amount != nil && *e.Amount < 0 {
			addErr(e, "amount", "Amount must be 0 or greater.")
		}
		shipyardUsed[col.Idx]++
		if shipyardUsed[col.Idx] > col.Shipyards {
			addErr(e, "target_ship_idx", fmt.Sprintf("PL %s shipyard capacity (%d) exceeded.", col.Name, col.Shipyards))
		}
		if sh.IsStarbase {
			if e.Amount != nil && *e.Amount > 0 {
				recordSpend(*e.Amount, false)
			}
		} else if e.Amount == nil {
			recordSpend(sh.RemainingCost, false)
		} else if *e.Amount == 0 {
			recordSpend(min(sh.RemainingCost, max(0, col.AvailableToSpend-colonySpent[col.Idx])), true)
		} else {
			recordSpend(min(sh.RemainingCost, *e.Amount), false)
		}

	case "research":
		if col.IsMining || col.IsResort {
			addErr(e, "producing_nampla_idx", "Mining and resort colonies cannot perform research.")
			return
		}
		tech := strings.ToUpper(strings.TrimSpace(derefString(e.Tech)))
		lvl, valid := techVals[tech]
		if !valid {
			addErr(e, "tech", "Select a valid technology (MI, MA, ML, GV, LS, or BI).")
			return
		}
		if lvl <= 0 {
			addErr(e, "tech", fmt.Sprintf("Cannot research %s while its tech level is 0.", tech))
		}
		if e.Amount == nil || *e.Amount < 0 {
			addErr(e, "amount", "Research spend must be 0 (remaining planet balance) or a positive amount.")
			return
		}
		if *e.Amount == 0 {
			recordSpend(max(0, col.AvailableToSpend-colonySpent[col.Idx]), true)
		} else {
			recordSpend(*e.Amount, false)
		}

	case "develop":
		if col.IsMining || col.IsResort {
			addErr(e, "producing_nampla_idx", "Mining and resort colonies cannot run Develop orders.")
			return
		}
		if e.Amount != nil && *e.Amount < 0 {
			addErr(e, "amount", "Develop amount must be 0 or greater.")
		}
		if e.TargetNamplaIdx != nil {
			targetCol, exists := snap.colonyByIdx[*e.TargetNamplaIdx]
			if !exists {
				addErr(e, "target_nampla_idx", "Target colony does not exist.")
			} else if e.ShipIdx == nil && (targetCol.X != col.X || targetCol.Y != col.Y || targetCol.Z != col.Z) {
				addErr(e, "target_nampla_idx", fmt.Sprintf("PL %s is in another sector; choose a transport ship to load units onto.", targetCol.Name))
			}
		}
		if e.ShipIdx != nil {
			if _, exists := snap.shipByIdx[*e.ShipIdx]; !exists {
				addErr(e, "ship_idx", "Selected transport ship does not exist.")
			}
		}
		if e.Amount != nil && *e.Amount > 0 {
			recordSpend(*e.Amount, false)
		}

	case "shipyard":
		if col.IsMining || col.IsResort {
			addErr(e, "producing_nampla_idx", "You may not build shipyards on a mining or resort colony.")
			return
		}
		if shipyardBuilt[col.Idx] {
			addErr(e, "kind", fmt.Sprintf("Only one shipyard can be built on PL %s per turn.", col.Name))
			return
		}
		shipyardBuilt[col.Idx] = true
		recordSpend(10*snap.species.Techs.MA, false)

	case "hide":
		if col.IsHomeworld {
			addErr(e, "producing_nampla_idx", "You may not hide your homeworld.")
			return
		}
		if col.IsResort {
			addErr(e, "producing_nampla_idx", "You may not hide a resort colony.")
			return
		}
		if col.IsBesieged {
			addErr(e, "producing_nampla_idx", "A besieged colony cannot hide.")
			return
		}
		cost := (col.MIBase + col.MABase) / 10
		if col.IsMining {
			colonyTreasuryDraw[col.Idx] += cost
		} else {
			recordSpend(cost, false)
		}

	case "upgrade":
		if col.IsMining || col.IsResort {
			addErr(e, "producing_nampla_idx", "Mining and resort colonies cannot upgrade ships.")
			return
		}
		if e.ShipIdx == nil {
			addErr(e, "ship_idx", "Select a ship or starbase to upgrade.")
			return
		}
		sh, exists := snap.shipByIdx[*e.ShipIdx]
		if !exists {
			addErr(e, "ship_idx", "Selected ship does not exist.")
			return
		}
		if sh.X != col.X || sh.Y != col.Y || sh.Z != col.Z {
			addErr(e, "ship_idx", fmt.Sprintf("%s is not in PL %s's sector.", sh.ShipRef, col.Name))
		}
		if e.Amount != nil && *e.Amount < 0 {
			addErr(e, "amount", "Upgrade amount must be 0 or greater.")
		}
		if e.Amount != nil && *e.Amount > 0 {
			recordSpend(*e.Amount, false)
		}

	case "recycle":
		if col.IsMining || col.IsResort {
			addErr(e, "producing_nampla_idx", "Mining and resort colonies cannot recycle.")
			return
		}
		if isItemTarget(e) {
			code := strings.ToUpper(strings.TrimSpace(derefString(e.Item)))
			if _, ok := itemByCode[code]; !ok {
				addErr(e, "item", fmt.Sprintf("Unknown item %q.", code))
				return
			}
			if e.Quantity == nil || *e.Quantity < 0 {
				addErr(e, "quantity", "Recycle quantity must be 0 (all) or a positive count.")
				return
			}
			have := col.Items[code]
			if have == 0 {
				addWarn(e, "quantity", fmt.Sprintf("PL %s currently holds no %s to recycle.", col.Name, code))
			} else if *e.Quantity > have {
				addWarn(e, "quantity", fmt.Sprintf("Recycling %d %s exceeds PL %s inventory (%d).", *e.Quantity, code, col.Name, have))
			}
			return
		}
		shipIdx := coalesceIntPtr(e.ShipIdx, e.SrcShipIdx)
		if shipIdx == nil {
			addErr(e, "ship_idx", "Select a ship or starbase to recycle.")
			return
		}
		sh, exists := snap.shipByIdx[*shipIdx]
		if !exists {
			addErr(e, "ship_idx", "Selected ship does not exist.")
			return
		}
		if sh.X != col.X || sh.Y != col.Y || sh.Z != col.Z {
			addErr(e, "ship_idx", fmt.Sprintf("%s is not in PL %s's sector.", sh.ShipRef, col.Name))
		}

	case "ambush", "intercept":
		if col.IsMining || col.IsResort {
			addErr(e, "producing_nampla_idx", fmt.Sprintf("Mining and resort colonies cannot execute %s.", kind))
			return
		}
		if e.Amount == nil || *e.Amount < 0 {
			addErr(e, "amount", "Spend amount must be 0 (remaining balance) or positive.")
			return
		}
		if *e.Amount == 0 {
			recordSpend(max(0, col.AvailableToSpend-colonySpent[col.Idx]), true)
		} else {
			recordSpend(*e.Amount, false)
		}

	case "ibuild", "icontinue":
		if snap.species.Techs.MA < 25 {
			addErr(e, "kind", fmt.Sprintf("Interspecies construction requires MA 25 (you have MA %d).", snap.species.Techs.MA))
		}
		if e.TargetSpeciesID == nil {
			addErr(e, "target_species_id", "Select a target species.")
			return
		}
		targetSp, met := snap.knownByID[*e.TargetSpeciesID]
		if !met {
			addErr(e, "target_species_id", "Target species has not been met.")
		} else if st.effectiveRelation[*e.TargetSpeciesID] == "enemy" {
			addErr(e, "target_species_id", fmt.Sprintf("Cannot build for enemy species SP %s.", targetSp.Name))
		}
		if kind == "ibuild" && isItemTarget(e) {
			code := strings.ToUpper(strings.TrimSpace(derefString(e.Item)))
			if code == "CU" || code == "PD" {
				addErr(e, "item", "You cannot build CUs or PDs for another species.")
			}
		}

	case "estimate":
		if e.TargetSpeciesID == nil {
			addErr(e, "target_species_id", "Select a met species to estimate.")
		} else if _, met := snap.knownByID[*e.TargetSpeciesID]; !met {
			addErr(e, "target_species_id", "You can only estimate a species you have met.")
		}
	}
}

func validateJumpEntry(
	st *orderValidationState,
	e OrderEntry,
	kind string,
	addErr func(OrderEntry, string, string),
	addWarn func(OrderEntry, string, string),
) {
	snap := st.snap
	if kind == "visited" {
		if e.X == nil || e.Y == nil || e.Z == nil || *e.X < 0 || *e.Y < 0 || *e.Z < 0 {
			addErr(e, "x", "Visited requires non-negative (X, Y, Z) sector coordinates.")
		}
		return
	}

	if e.ShipIdx == nil {
		addErr(e, "ship_idx", "Select a ship.")
		return
	}
	sh, exists := snap.shipByIdx[*e.ShipIdx]
	if !exists {
		addErr(e, "ship_idx", "Selected ship does not exist.")
		return
	}
	if st.destroyedShips[sh.Idx] {
		addWarn(e, "ship_idx", fmt.Sprintf("%s was ordered destroyed earlier in this turn.", sh.ShipRef))
	}
	if sh.StatusCode == enginemodel.UnderConstruction {
		addErr(e, "ship_idx", fmt.Sprintf("%s is still under construction and cannot move.", sh.ShipRef))
		return
	}
	if sh.StatusCode == enginemodel.JumpedInCombat || sh.StatusCode == enginemodel.ForcedJump {
		addErr(e, "ship_idx", fmt.Sprintf("%s cannot jump this turn due to its status.", sh.ShipRef))
		return
	}
	if st.jumpedShips[sh.Idx] {
		addErr(e, "ship_idx", fmt.Sprintf("%s already has a movement order in the Jumps phase.", sh.ShipRef))
		return
	}
	st.jumpedShips[sh.Idx] = true

	resolveDest := func() (x, y, z int, ok bool) {
		if e.DestNamplaIdx != nil {
			col, found := snap.colonyByIdx[*e.DestNamplaIdx]
			if !found {
				addErr(e, "dest_nampla_idx", "Destination colony does not exist.")
				return 0, 0, 0, false
			}
			return col.X, col.Y, col.Z, true
		}
		if e.DestX == nil || e.DestY == nil || e.DestZ == nil {
			addErr(e, "dest_x", "Specify destination coordinates (X, Y, Z) or select a colony.")
			return 0, 0, 0, false
		}
		if *e.DestX < 0 || *e.DestY < 0 || *e.DestZ < 0 {
			addErr(e, "dest_x", "Destination coordinates must be non-negative.")
			return 0, 0, 0, false
		}
		if e.DestPN != nil && (*e.DestPN < 1 || *e.DestPN > 9) {
			addErr(e, "dest_pn", "Destination orbit must be between 1 and 9.")
			return 0, 0, 0, false
		}
		return *e.DestX, *e.DestY, *e.DestZ, true
	}

	switch kind {
	case "jump":
		if sh.IsStarbase || sh.SubLight {
			addErr(e, "ship_idx", fmt.Sprintf("%s is not an FTL ship and cannot Jump (use Move or Pjump).", sh.ShipRef))
			return
		}
		dx, dy, dz, ok := resolveDest()
		if !ok {
			return
		}
		st.shipProjectedSector[sh.Idx] = &sectorPos{x: dx, y: dy, z: dz}
		if dx == sh.X && dy == sh.Y && dz == sh.Z {
			addWarn(e, "dest_x", fmt.Sprintf("%s is already in sector (%d, %d, %d).", sh.ShipRef, dx, dy, dz))
			return
		}
		_, mishapHundredths := ComputeJumpMishapPercent(sh.X, sh.Y, sh.Z, dx, dy, dz, snap.species.Techs.GV, sh.Age)
		if mishapHundredths >= 2500 {
			addWarn(e, "dest_x", fmt.Sprintf("%s jump to (%d, %d, %d) has a %.2f%% mishap risk.", sh.ShipRef, dx, dy, dz, float64(mishapHundredths)/100))
		}

	case "pjump":
		dx, dy, dz, ok := resolveDest()
		if !ok {
			return
		}
		st.shipProjectedSector[sh.Idx] = &sectorPos{x: dx, y: dy, z: dz}
		if e.PortalShipIdx == nil && strings.TrimSpace(derefString(e.PortalShipName)) == "" {
			addErr(e, "portal_ship_idx", "Select a jump-portal starbase.")
			return
		}
		if e.PortalSpeciesID == nil && e.PortalShipIdx != nil {
			portal, found := snap.shipByIdx[*e.PortalShipIdx]
			if !found || !portal.IsStarbase {
				addErr(e, "portal_ship_idx", "Selected jump portal must be one of your starbases.")
			} else if portal.X != sh.X || portal.Y != sh.Y || portal.Z != sh.Z {
				addErr(e, "portal_ship_idx", fmt.Sprintf("Portal %s is not in %s's sector.", portal.ShipRef, sh.ShipRef))
			}
		}

	case "move":
		if e.DestX == nil || e.DestY == nil || e.DestZ == nil {
			addErr(e, "dest_x", "Move requires destination sector coordinates (X, Y, Z).")
			return
		}
		if *e.DestX < 0 || *e.DestY < 0 || *e.DestZ < 0 {
			addErr(e, "dest_x", "Destination coordinates must be non-negative.")
			return
		}
		dx := absInt(*e.DestX - sh.X)
		dy := absInt(*e.DestY - sh.Y)
		dz := absInt(*e.DestZ - sh.Z)
		if dx == 0 && dy == 0 && dz == 0 {
			addErr(e, "dest_x", fmt.Sprintf("%s is already at (%d, %d, %d).", sh.ShipRef, sh.X, sh.Y, sh.Z))
		} else if dx > 1 || dy > 1 || dz > 1 {
			addErr(e, "dest_x", "Move can travel at most 1 parsec on each axis from the ship's current sector.")
		} else {
			st.shipProjectedSector[sh.Idx] = &sectorPos{x: *e.DestX, y: *e.DestY, z: *e.DestZ}
		}

	case "wormhole":
		if e.DestNamplaIdx != nil {
			if col, found := snap.colonyByIdx[*e.DestNamplaIdx]; !found {
				addErr(e, "dest_nampla_idx", "Selected arrival colony does not exist.")
			} else {
				st.shipProjectedSector[sh.Idx] = &sectorPos{x: col.X, y: col.Y, z: col.Z}
			}
		} else {
			st.shipProjectedSector[sh.Idx] = nil
		}
	}
}

type resolvedShip struct {
	existing   *OrderShipContext
	created    *createdShipDraft
	label      string
	isStarbase bool
	sector     *sectorPos
	key        string
}

type resolvedColony struct {
	existing *OrderColonyContext
	named    *namedPlanetDraft
	name     string
	sector   sectorPos
	key      string
}

type resolvedTransferPoint struct {
	isShip bool
	ship   *resolvedShip
	colony *resolvedColony
	label  string
	sector *sectorPos
	key    string
}

func (st *orderValidationState) resolveShipForPhase(phase string, idx *int, name *string) (*resolvedShip, bool) {
	if idx != nil {
		sh, ok := st.snap.shipByIdx[*idx]
		if !ok {
			return nil, false
		}
		var sec *sectorPos
		if phase == OrderPhasePostArrival || phase == OrderPhaseStrikes {
			sec = st.shipProjectedSector[sh.Idx]
		} else {
			pos := sectorPos{x: sh.X, y: sh.Y, z: sh.Z}
			sec = &pos
		}
		return &resolvedShip{
			existing:   &sh,
			label:      sh.ShipRef,
			isStarbase: sh.IsStarbase,
			sector:     sec,
			key:        fmt.Sprintf("ship:%d", sh.Idx),
		}, true
	}
	trimmed := strings.TrimSpace(derefString(name))
	if trimmed == "" {
		return nil, false
	}
	upper := strings.ToUpper(trimmed)
	if created, ok := st.createdShips[upper]; ok {
		pos := sectorPos{x: created.x, y: created.y, z: created.z}
		return &resolvedShip{
			created:    &created,
			label:      created.name,
			isStarbase: created.isStarbase,
			sector:     &pos,
			key:        "newship:" + upper,
		}, true
	}
	if sh, ok := st.snap.shipByName[upper]; ok {
		var sec *sectorPos
		if phase == OrderPhasePostArrival || phase == OrderPhaseStrikes {
			sec = st.shipProjectedSector[sh.Idx]
		} else {
			pos := sectorPos{x: sh.X, y: sh.Y, z: sh.Z}
			sec = &pos
		}
		return &resolvedShip{
			existing:   &sh,
			label:      sh.ShipRef,
			isStarbase: sh.IsStarbase,
			sector:     sec,
			key:        fmt.Sprintf("ship:%d", sh.Idx),
		}, true
	}
	return nil, false
}

func (st *orderValidationState) resolveColony(idx *int, name *string) (*resolvedColony, bool) {
	if idx != nil {
		col, ok := st.snap.colonyByIdx[*idx]
		if !ok {
			return nil, false
		}
		return &resolvedColony{
			existing: &col,
			name:     col.Name,
			sector:   sectorPos{x: col.X, y: col.Y, z: col.Z},
			key:      fmt.Sprintf("col:%d", col.Idx),
		}, true
	}
	trimmed := strings.TrimSpace(derefString(name))
	if trimmed == "" {
		return nil, false
	}
	upper := strings.ToUpper(trimmed)
	if named, ok := st.namedPlanets[upper]; ok {
		return &resolvedColony{
			named:  &named,
			name:   named.name,
			sector: sectorPos{x: named.x, y: named.y, z: named.z},
			key:    "named:" + upper,
		}, true
	}
	for _, col := range st.snap.colonies {
		if strings.EqualFold(col.Name, trimmed) {
			c := col
			return &resolvedColony{
				existing: &c,
				name:     c.Name,
				sector:   sectorPos{x: c.X, y: c.Y, z: c.Z},
				key:      fmt.Sprintf("col:%d", c.Idx),
			}, true
		}
	}
	return nil, false
}

func (st *orderValidationState) resolveTransferPoint(
	phase string,
	shipIdx *int, shipName *string,
	namplaIdx *int, namplaName *string,
) (*resolvedTransferPoint, bool) {
	if shipIdx != nil || strings.TrimSpace(derefString(shipName)) != "" {
		sh, ok := st.resolveShipForPhase(phase, shipIdx, shipName)
		if !ok {
			return nil, false
		}
		return &resolvedTransferPoint{
			isShip: true,
			ship:   sh,
			label:  sh.label,
			sector: sh.sector,
			key:    sh.key,
		}, true
	}
	if namplaIdx != nil || strings.TrimSpace(derefString(namplaName)) != "" {
		col, ok := st.resolveColony(namplaIdx, namplaName)
		if !ok {
			return nil, false
		}
		pos := col.sector
		return &resolvedTransferPoint{
			isShip: false,
			colony: col,
			label:  "PL " + col.name,
			sector: &pos,
			key:    col.key,
		}, true
	}
	return nil, false
}

func validateShipReadyForOrder(
	st *orderValidationState,
	e OrderEntry,
	field string,
	sh *resolvedShip,
	addErr func(OrderEntry, string, string),
	addWarn func(OrderEntry, string, string),
) bool {
	if sh.existing == nil {
		return true
	}
	if st.destroyedShips[sh.existing.Idx] {
		addWarn(e, field, fmt.Sprintf("%s was ordered destroyed earlier in this turn.", sh.label))
	}
	if sh.existing.StatusCode == enginemodel.UnderConstruction {
		addErr(e, field, fmt.Sprintf("%s is still under construction.", sh.label))
		return false
	}
	if sh.existing.StatusCode == enginemodel.JumpedInCombat || sh.existing.StatusCode == enginemodel.ForcedJump {
		addErr(e, field, fmt.Sprintf("%s jumped during combat and is still in transit.", sh.label))
		return false
	}
	return true
}

func validateSequencePhaseEntry(
	st *orderValidationState,
	e OrderEntry,
	phase string,
	kind string,
	addErr func(OrderEntry, string, string),
	addWarn func(OrderEntry, string, string),
) {
	snap := st.snap

	switch kind {
	case "ally", "enemy", "neutral":
		validateDiplomacyDeclaration(st, e, kind, addErr)

	case "send":
		if e.TargetSpeciesID == nil {
			addErr(e, "target_species_id", "Select a met species to send EUs to.")
			return
		}
		targetSp, met := snap.knownByID[*e.TargetSpeciesID]
		if !met {
			addErr(e, "target_species_id", "You can only send EUs to a species you have met.")
			return
		}
		if st.effectiveRelation[*e.TargetSpeciesID] == "enemy" {
			addErr(e, "target_species_id", fmt.Sprintf("You may not send EUs to enemy species SP %s.", targetSp.Name))
		}
		if e.Amount == nil || *e.Amount <= 0 {
			addErr(e, "amount", "Send amount must be greater than 0 EUs.")
			return
		}
		st.totalSentEUs += *e.Amount

	case "message":
		if e.TargetSpeciesID == nil {
			addErr(e, "target_species_id", "Select a met species to send a message to.")
		} else if _, met := snap.knownByID[*e.TargetSpeciesID]; !met {
			addErr(e, "target_species_id", "You can only message a species you have met.")
		}
		if msg := validateMessageText(derefString(e.MessageText)); msg != "" {
			addErr(e, "message_text", msg)
		}

	case "deep":
		sh, ok := st.resolveShipForPhase(phase, e.ShipIdx, e.ShipName)
		if !ok {
			addErr(e, "ship_idx", "Select a ship.")
			return
		}
		if sh.isStarbase {
			addErr(e, "ship_idx", "Deep space orders cannot be given to a starbase.")
			return
		}
		validateShipReadyForOrder(st, e, "ship_idx", sh, addErr, addWarn)

	case "destroy":
		sh, ok := st.resolveShipForPhase(phase, e.ShipIdx, e.ShipName)
		if !ok {
			addErr(e, "ship_idx", "Select a ship or starbase to destroy.")
			return
		}
		if sh.existing != nil {
			if st.destroyedShips[sh.existing.Idx] {
				addWarn(e, "ship_idx", fmt.Sprintf("%s is already scheduled for destruction.", sh.label))
			}
			st.destroyedShips[sh.existing.Idx] = true
		}

	case "scan":
		sh, ok := st.resolveShipForPhase(phase, e.ShipIdx, e.ShipName)
		if !ok {
			addErr(e, "ship_idx", "Select a ship to scan with.")
			return
		}
		validateShipReadyForOrder(st, e, "ship_idx", sh, addErr, addWarn)

	case "unload":
		sh, ok := st.resolveShipForPhase(phase, e.ShipIdx, e.ShipName)
		if !ok {
			addErr(e, "ship_idx", "Select a ship to unload.")
			return
		}
		if !validateShipReadyForOrder(st, e, "ship_idx", sh, addErr, addWarn) {
			return
		}
		if sh.existing != nil {
			hasCargo := sh.existing.Items["CU"] > 0 || sh.existing.Items["IU"] > 0 || sh.existing.Items["AU"] > 0
			if !hasCargo {
				addWarn(e, "ship_idx", fmt.Sprintf("%s carries no CU, IU, or AU at start of turn.", sh.label))
			}
		}

	case "orbit", "land":
		sh, ok := st.resolveShipForPhase(phase, e.ShipIdx, e.ShipName)
		if !ok {
			addErr(e, "ship_idx", "Select a ship.")
			return
		}
		if kind == "land" && sh.isStarbase {
			addErr(e, "ship_idx", "A starbase cannot land on a planet.")
			return
		}
		if !validateShipReadyForOrder(st, e, "ship_idx", sh, addErr, addWarn) {
			return
		}
		hasColonyTarget := e.DestNamplaIdx != nil || strings.TrimSpace(derefString(e.DestNamplaName)) != ""
		if hasColonyTarget {
			col, found := st.resolveColony(e.DestNamplaIdx, e.DestNamplaName)
			if !found {
				addErr(e, "dest_nampla_idx", "Selected target planet does not exist.")
				return
			}
			if sh.sector != nil && (*sh.sector != col.sector) {
				addErr(e, "dest_nampla_idx", fmt.Sprintf("%s and PL %s are not in the same sector.", sh.label, col.name))
			}
			return
		}
		if e.DestPN != nil {
			if *e.DestPN < 1 || *e.DestPN > 9 {
				addErr(e, "dest_pn", "Planet orbit number must be between 1 and 9.")
			}
			return
		}
		if sh.existing != nil && sh.existing.StatusCode != enginemodel.InOrbit && sh.existing.StatusCode != enginemodel.OnSurface {
			addErr(e, "dest_pn", "Specify a planet or orbit number (1–9) for a ship in deep space.")
		}

	case "repair":
		hasShip := e.ShipIdx != nil || strings.TrimSpace(derefString(e.ShipName)) != ""
		hasCoords := e.X != nil && e.Y != nil && e.Z != nil
		if hasShip {
			sh, ok := st.resolveShipForPhase(phase, e.ShipIdx, e.ShipName)
			if !ok {
				addErr(e, "ship_idx", "Selected ship does not exist.")
				return
			}
			if sh.existing != nil {
				if st.destroyedShips[sh.existing.Idx] {
					addWarn(e, "ship_idx", fmt.Sprintf("%s was ordered destroyed earlier in this turn.", sh.label))
				}
				if sh.existing.StatusCode == enginemodel.UnderConstruction {
					addErr(e, "ship_idx", fmt.Sprintf("%s is still under construction and cannot be repaired.", sh.label))
					return
				}
				if sh.existing.Age < 1 {
					addWarn(e, "ship_idx", fmt.Sprintf("%s is at age 0 and does not need repair.", sh.label))
				}
				if sh.existing.Items["DR"] <= 0 {
					addWarn(e, "ship_idx", fmt.Sprintf("%s carries no DRs at start of turn.", sh.label))
				}
			}
			if e.Amount != nil && *e.Amount < 0 {
				addErr(e, "amount", "DR count must be 0 (all carried) or positive.")
			}
			return
		}
		if hasCoords {
			if *e.X < 0 || *e.Y < 0 || *e.Z < 0 {
				addErr(e, "x", "Repair sector coordinates must be non-negative.")
			}
			if e.Amount != nil && (*e.Amount < 0 || *e.Amount > 99) {
				addErr(e, "amount", "Target repair age must be between 0 and 99.")
			}
			return
		}
		addErr(e, "ship_idx", "Select a ship or specify sector coordinates (X, Y, Z) to repair.")

	case "base":
		src, ok := st.resolveTransferPoint(phase, e.SrcShipIdx, e.SrcShipName, e.SrcNamplaIdx, e.SrcNamplaName)
		if !ok {
			addErr(e, "src_ship_idx", "Select a source ship or colony holding starbase units (SU).")
			return
		}
		if src.isShip && !validateShipReadyForOrder(st, e, "src_ship_idx", src.ship, addErr, addWarn) {
			return
		}
		if e.Quantity != nil && *e.Quantity < 0 {
			addErr(e, "quantity", "Starbase unit count must be 0 (all available) or positive.")
		}
		maxTonnage := snap.species.Techs.MA / 2
		haveSU := 0
		if src.isShip && src.ship.existing != nil {
			haveSU = src.ship.existing.Items["SU"]
		} else if !src.isShip && src.colony.existing != nil {
			haveSU = src.colony.existing.Items["SU"]
		}
		if haveSU == 0 {
			addWarn(e, "quantity", fmt.Sprintf("%s holds no SUs at start of turn.", src.label))
		} else if e.Quantity != nil && *e.Quantity > haveSU {
			addWarn(e, "quantity", fmt.Sprintf("Requested %d SU exceeds %s starting inventory (%d).", *e.Quantity, src.label, haveSU))
		}

		if e.TargetShipIdx != nil {
			baseShip, exists := snap.shipByIdx[*e.TargetShipIdx]
			if !exists || !baseShip.IsStarbase {
				addErr(e, "target_ship_idx", "Target must be an existing starbase.")
				return
			}
			if src.sector != nil && (baseShip.X != src.sector.x || baseShip.Y != src.sector.y || baseShip.Z != src.sector.z) {
				addErr(e, "target_ship_idx", fmt.Sprintf("%s is not in %s's sector.", baseShip.ShipRef, src.label))
			}
			if e.Quantity != nil && *e.Quantity > 0 && baseShip.Tonnage+*e.Quantity > maxTonnage {
				addErr(e, "quantity", fmt.Sprintf("Enlarging %s by %d SU exceeds your MA/2 tonnage limit (%d).", baseShip.ShipRef, *e.Quantity, maxTonnage))
			}
			return
		}

		baseName := strings.TrimSpace(derefString(e.ShipName))
		if msg := validateOrderShipName(baseName); msg != "" {
			addErr(e, "ship_name", msg)
			return
		}
		upper := strings.ToUpper(baseName)
		if existing, exists := snap.shipByName[upper]; exists {
			if !existing.IsStarbase {
				addErr(e, "ship_name", fmt.Sprintf("Ship name %q is already used by a non-starbase ship.", baseName))
				return
			}
			if src.sector != nil && (existing.X != src.sector.x || existing.Y != src.sector.y || existing.Z != src.sector.z) {
				addErr(e, "ship_name", fmt.Sprintf("%s is not in %s's sector.", existing.ShipRef, src.label))
			}
			if e.Quantity != nil && *e.Quantity > 0 && existing.Tonnage+*e.Quantity > maxTonnage {
				addErr(e, "quantity", fmt.Sprintf("Enlarging %s by %d SU exceeds your MA/2 tonnage limit (%d).", existing.ShipRef, *e.Quantity, maxTonnage))
			}
			return
		}
		if e.Quantity != nil && *e.Quantity > maxTonnage {
			addErr(e, "quantity", fmt.Sprintf("Starbase tonnage %d exceeds your MA/2 limit (%d).", *e.Quantity, maxTonnage))
		}
		if src.sector != nil {
			st.createdShips[upper] = createdShipDraft{
				name:       baseName,
				isStarbase: true,
				x:          src.sector.x,
				y:          src.sector.y,
				z:          src.sector.z,
			}
		}

	case "transfer":
		code := strings.ToUpper(strings.TrimSpace(derefString(e.Item)))
		if _, ok := st.itemByCode[code]; !ok {
			addErr(e, "item", fmt.Sprintf("Select a valid item to transfer (%q is unknown).", code))
			return
		}
		if e.Quantity == nil || *e.Quantity < 0 {
			addErr(e, "quantity", "Transfer quantity must be 0 (all available) or positive.")
		}
		src, srcOK := st.resolveTransferPoint(phase, e.SrcShipIdx, e.SrcShipName, e.SrcNamplaIdx, e.SrcNamplaName)
		if !srcOK {
			addErr(e, "src_ship_idx", "Select a valid transfer source (ship or colony).")
			return
		}
		dst, dstOK := st.resolveTransferPoint(phase, e.DstShipIdx, e.DstShipName, e.DstNamplaIdx, e.DstNamplaName)
		if !dstOK {
			addErr(e, "dst_ship_idx", "Select a valid transfer destination (ship or colony).")
			return
		}
		if src.isShip && !validateShipReadyForOrder(st, e, "src_ship_idx", src.ship, addErr, addWarn) {
			return
		}
		if dst.isShip && !validateShipReadyForOrder(st, e, "dst_ship_idx", dst.ship, addErr, addWarn) {
			return
		}
		if src.key == dst.key {
			addErr(e, "dst_ship_idx", "Transfer source and destination cannot be the same.")
			return
		}
		if src.sector != nil && dst.sector != nil && (*src.sector != *dst.sector) {
			addErr(e, "dst_ship_idx", fmt.Sprintf("%s and %s are not in the same sector.", src.label, dst.label))
		}
		if src.isShip && src.ship.existing != nil {
			have := src.ship.existing.Items[code]
			if have == 0 {
				addWarn(e, "quantity", fmt.Sprintf("%s holds no %s at start of turn.", src.label, code))
			} else if e.Quantity != nil && *e.Quantity > have {
				addWarn(e, "quantity", fmt.Sprintf("Transferring %d %s exceeds %s starting inventory (%d).", *e.Quantity, code, src.label, have))
			}
		} else if !src.isShip && src.colony.existing != nil {
			have := src.colony.existing.Items[code]
			if have == 0 {
				addWarn(e, "quantity", fmt.Sprintf("%s holds no %s at start of turn.", src.label, code))
			} else if e.Quantity != nil && *e.Quantity > have {
				addWarn(e, "quantity", fmt.Sprintf("Transferring %d %s exceeds %s starting inventory (%d).", *e.Quantity, code, src.label, have))
			}
		}

	case "install":
		col, ok := st.resolveColony(e.DstNamplaIdx, e.DstNamplaName)
		if !ok {
			addErr(e, "dst_nampla_idx", "Select a planet to install units on.")
			return
		}
		if col.existing != nil && col.existing.IsHomeworld && snap.species.HPOriginalBase <= col.existing.MIBase+col.existing.MABase {
			addErr(e, "dst_nampla_idx", "Installation is not allowed on a healthy homeworld.")
		}
		if e.Item != nil && strings.TrimSpace(*e.Item) != "" {
			code := strings.ToUpper(strings.TrimSpace(*e.Item))
			if code != "IU" && code != "AU" {
				addErr(e, "item", "Install only accepts IU or AU (or leave blank to install all).")
			}
			if e.Quantity != nil && *e.Quantity < 0 {
				addErr(e, "quantity", "Install quantity must be 0 (all) or positive.")
			}
		}

	case "disband":
		col, ok := st.resolveColony(e.NamplaIdx, e.NamplaName)
		if !ok {
			addErr(e, "nampla_idx", "Select a colony to disband.")
			return
		}
		if col.existing != nil {
			if col.existing.IsHomeworld {
				addErr(e, "nampla_idx", "You cannot disband your homeworld.")
			}
			if col.existing.IsBesieged {
				addErr(e, "nampla_idx", "You cannot disband a colony that is under siege.")
			}
		}

	case "name":
		if e.X == nil || e.Y == nil || e.Z == nil || *e.X < 0 || *e.Y < 0 || *e.Z < 0 {
			addErr(e, "x", "Name requires non-negative (X, Y, Z) sector coordinates.")
			return
		}
		if e.PN == nil || *e.PN < 1 || *e.PN > 9 {
			addErr(e, "pn", "Planet orbit number must be between 1 and 9.")
			return
		}
		pName := strings.TrimSpace(derefString(e.PlanetName))
		if msg := validateOrderPlanetName(pName); msg != "" {
			addErr(e, "planet_name", msg)
			return
		}
		upper := strings.ToUpper(pName)
		for _, col := range snap.colonies {
			if col.X == *e.X && col.Y == *e.Y && col.Z == *e.Z && col.PN == *e.PN {
				addErr(e, "pn", fmt.Sprintf("Planet #%d at (%d, %d, %d) is already named PL %s.", *e.PN, *e.X, *e.Y, *e.Z, col.Name))
				return
			}
			if strings.EqualFold(col.Name, pName) {
				addErr(e, "planet_name", fmt.Sprintf("Planet name %q is already in use.", pName))
				return
			}
		}
		for _, draft := range st.namedPlanets {
			if draft.x == *e.X && draft.y == *e.Y && draft.z == *e.Z && draft.pn == *e.PN {
				addErr(e, "pn", fmt.Sprintf("Planet #%d at (%d, %d, %d) is already named PL %s earlier in this turn.", *e.PN, *e.X, *e.Y, *e.Z, draft.name))
				return
			}
		}
		if _, dup := st.namedPlanets[upper]; dup {
			addErr(e, "planet_name", fmt.Sprintf("Duplicate planet name %q in this revision.", pName))
			return
		}
		st.namedPlanets[upper] = namedPlanetDraft{
			name: pName,
			x:    *e.X,
			y:    *e.Y,
			z:    *e.Z,
			pn:   *e.PN,
		}

	case "telescope":
		sh, ok := st.resolveShipForPhase(phase, e.ShipIdx, e.ShipName)
		if !ok {
			addErr(e, "ship_idx", "Select a starbase to operate its gravitic telescope.")
			return
		}
		if !sh.isStarbase {
			addErr(e, "ship_idx", fmt.Sprintf("%s is not a starbase; only starbases can run Telescope.", sh.label))
			return
		}
		if st.telescopedBases[sh.key] {
			addErr(e, "ship_idx", fmt.Sprintf("%s can only execute one Telescope order per turn.", sh.label))
			return
		}
		st.telescopedBases[sh.key] = true
		if sh.existing != nil {
			if st.destroyedShips[sh.existing.Idx] {
				addWarn(e, "ship_idx", fmt.Sprintf("%s was ordered destroyed earlier in this turn.", sh.label))
			}
			if sh.existing.Items["GT"] < 2 {
				addWarn(e, "ship_idx", fmt.Sprintf("%s carries %d GT at start of turn (at least 2 GT needed for 1 parsec range).", sh.label, sh.existing.Items["GT"]))
			}
		}
		if snap.species.Techs.GV < 10 {
			addWarn(e, "ship_idx", fmt.Sprintf("Gravitic telescope max range is GV/10 (you have GV %d).", snap.species.Techs.GV))
		}

	case "terraform":
		col, ok := st.resolveColony(e.NamplaIdx, e.NamplaName)
		if !ok {
			addErr(e, "nampla_idx", "Select a colony to terraform.")
			return
		}
		if col.existing != nil {
			if col.existing.IsHomeworld {
				addErr(e, "nampla_idx", "You may not terraform your homeworld.")
				return
			}
			if col.existing.Items["TP"] < 3 {
				addWarn(e, "nampla_idx", fmt.Sprintf("PL %s holds %d TP at start of turn (at least 3 TPs required to terraform).", col.name, col.existing.Items["TP"]))
			}
		}
		if e.Amount != nil {
			if *e.Amount < 0 {
				addErr(e, "amount", "Terraforming plant count must be 0 (all needed) or at least 3.")
			} else if *e.Amount > 0 && *e.Amount < 3 {
				addErr(e, "amount", "At least 3 terraforming plants (TP) are needed to terraform.")
			}
		}

	case "teach":
		if e.TargetSpeciesID == nil {
			addErr(e, "target_species_id", "Select a met species to teach.")
			return
		}
		targetSp, met := snap.knownByID[*e.TargetSpeciesID]
		if !met {
			addErr(e, "target_species_id", "You can only teach a species you have met.")
			return
		}
		if st.effectiveRelation[*e.TargetSpeciesID] == "enemy" {
			addErr(e, "target_species_id", fmt.Sprintf("You cannot teach enemy species SP %s.", targetSp.Name))
		}
		tech := strings.ToUpper(strings.TrimSpace(derefString(e.Tech)))
		ownLevel, valid := st.techVals[tech]
		if !valid {
			addErr(e, "tech", "Select a valid technology (MI, MA, ML, GV, LS, or BI).")
			return
		}
		if ownLevel <= 0 {
			addErr(e, "tech", fmt.Sprintf("You cannot teach %s while your tech level is 0.", tech))
		}
		if e.Amount != nil {
			if *e.Amount < 1 {
				addErr(e, "amount", "Teach cap level must be at least 1 (or leave blank for your full level).")
			} else if ownLevel > 0 && *e.Amount > ownLevel {
				addWarn(e, "amount", fmt.Sprintf("Requested level %d exceeds your %s %d (engine will cap at %d).", *e.Amount, tech, ownLevel, ownLevel))
			}
		}

	case "auto":
		if st.autoSeen {
			addWarn(e, "kind", "Duplicate Auto order in Post-Arrival.")
		}
		st.autoSeen = true
	}
}

// validateBattleEntry checks a Combat or Strikes order against the battle
// opened by the most recent Battle order in the same phase, as the engine's
// combat order loop reads them.
func validateBattleEntry(
	st *orderValidationState,
	e OrderEntry,
	phase, kind string,
	addErr func(OrderEntry, string, string),
	addWarn func(OrderEntry, string, string),
) {
	if st.battlePhase != phase {
		st.battlePhase = phase
		st.battle = nil
		st.battleSectors = make(map[sectorPos]bool)
	}

	if kind == "battle" {
		st.battle = nil
		if e.BattleX == nil || e.BattleY == nil || e.BattleZ == nil {
			addErr(e, "battle", "Battle requires sector coordinates.")
			return
		}
		pos := sectorPos{x: *e.BattleX, y: *e.BattleY, z: *e.BattleZ}
		st.battle = &pos
		st.engageCount = 0
		if pos.x < 0 || pos.y < 0 || pos.z < 0 {
			addErr(e, "battle", "Battle coordinates cannot be negative.")
			return
		}
		if st.battleSectors[pos] {
			addErr(e, "battle", fmt.Sprintf("Sector %d %d %d already has a battle in this phase; combine its orders into one battle.", pos.x, pos.y, pos.z))
			return
		}
		st.battleSectors[pos] = true

		present, certain := st.presentInSector(phase, pos)
		switch {
		case present:
		case phase == OrderPhaseCombat:
			addErr(e, "battle", fmt.Sprintf("You have no ships or populated colonies in sector %d %d %d, so the engine ignores this battle and its orders.", pos.x, pos.y, pos.z))
		case certain:
			addWarn(e, "battle", fmt.Sprintf("None of your ships or populated colonies are expected in sector %d %d %d after jumps, so the engine will likely ignore this battle.", pos.x, pos.y, pos.z))
		}
		return
	}

	if st.battle == nil {
		addErr(e, "battle", "Combat orders must follow a Battle order.")
		return
	}
	if e.BattleX != nil && e.BattleY != nil && e.BattleZ != nil &&
		(sectorPos{x: *e.BattleX, y: *e.BattleY, z: *e.BattleZ}) != *st.battle {
		addErr(e, "battle", "Order is filed under a different sector than the Battle order before it.")
	}

	switch kind {
	case "engage":
		if e.EngageOption == nil {
			addErr(e, "engage_option", "Engage requires an option.")
			return
		}
		opt := orders.EngageOption(*e.EngageOption)
		if phase == OrderPhaseStrikes && (opt < orders.DefenseInPlace || opt > orders.PlanetAttack) {
			addErr(e, "engage_option", "Strikes allow only Engage options 0–4.")
			return
		}
		if opt < orders.DefenseInPlace || opt > orders.Siege {
			addErr(e, "engage_option", "Engage option must be 0–7.")
			return
		}
		if opt.NeedsPlanet() && (e.PN == nil || *e.PN < 1 || *e.PN > 9) {
			addErr(e, "pn", fmt.Sprintf("Engage option %d needs a planet orbit from 1 to 9.", opt))
			return
		}
		st.engageCount++
		if st.engageCount > maxBattleEngageOptions {
			addErr(e, "engage_option", fmt.Sprintf("A battle accepts at most %d Engage orders.", maxBattleEngageOptions))
		}

	case "target":
		if e.Target == nil || *e.Target < 1 || *e.Target > 4 {
			addErr(e, "target", "Target must be 1 (warships), 2 (transports), 3 (starbases) or 4 (planetary defenses).")
		}

	case "withdraw":
		for _, v := range []struct {
			field string
			val   *int
		}{
			{"transport_age", e.TransportAge},
			{"warship_age", e.WarshipAge},
			{"fleet_percent", e.FleetPercent},
		} {
			if v.val == nil || *v.val < 0 || *v.val > 100 {
				addErr(e, v.field, "Withdraw conditions must each be from 0 to 100.")
				return
			}
		}

	case "haven":
		if e.HavenX == nil || e.HavenY == nil || e.HavenZ == nil {
			addErr(e, "haven", "Haven requires sector coordinates.")
			return
		}
		if *e.HavenX < 0 || *e.HavenY < 0 || *e.HavenZ < 0 {
			addErr(e, "haven", "Haven coordinates cannot be negative.")
		}

	case "attack", "hijack":
		switch {
		case e.TargetSpeciesID != nil:
			sp, ok := st.snap.knownByID[*e.TargetSpeciesID]
			if !ok {
				addErr(e, "target_species_id", fmt.Sprintf("You can only %s a species you have met.", kind))
				return
			}
			if len(sp.Name) < 5 {
				addErr(e, "target_species_id", fmt.Sprintf("The engine cannot match species names shorter than 5 letters, so it ignores %s SP %s; target all declared enemies instead.", kind, sp.Name))
				return
			}
			if st.effectiveRelation[sp.SpeciesID] == "ally" {
				addWarn(e, "target_species_id", fmt.Sprintf("SP %s is declared your ally.", sp.Name))
			}
		case e.DistortedNo != nil:
			if *e.DistortedNo < 1 {
				addErr(e, "distorted_no", "A distorted species number must be positive.")
			}
		default:
			hasEnemy := false
			for _, rel := range st.effectiveRelation {
				if rel == "enemy" {
					hasEnemy = true
					break
				}
			}
			if !hasEnemy {
				addWarn(e, "target_species_id", fmt.Sprintf("You have no declared enemies, so %s all declared enemies has no targets.", kind))
			}
		}

	case "hide":
		sh, ok := st.resolveShipForPhase(phase, e.ShipIdx, e.ShipName)
		if !ok {
			addErr(e, "ship", "Hide requires one of your ships.")
			return
		}
		if sh.existing != nil && sh.existing.StatusCode != enginemodel.OnSurface {
			if phase == OrderPhaseCombat {
				addErr(e, "ship", fmt.Sprintf("%s must be landed to hide.", sh.label))
				return
			}
			addWarn(e, "ship", fmt.Sprintf("%s is not landed now; it must be landed when strikes run to hide.", sh.label))
		}
		if sh.sector != nil && *sh.sector != *st.battle {
			addWarn(e, "ship", fmt.Sprintf("%s is not expected in the battle sector.", sh.label))
		}
	}
}

// presentInSector reports whether the species has a populated colony or a
// ship in the sector when the phase's battles start, as the engine's
// locations index counts them. certain is false when a ship's sector after
// jumps cannot be predicted.
func (st *orderValidationState) presentInSector(phase string, pos sectorPos) (present, certain bool) {
	for _, col := range st.snap.colonies {
		if col.IsPopulated && (sectorPos{x: col.X, y: col.Y, z: col.Z}) == pos {
			return true, true
		}
	}
	certain = true
	for _, sh := range st.snap.ships {
		transit := sh.StatusCode == enginemodel.ForcedJump || sh.StatusCode == enginemodel.JumpedInCombat
		if phase == OrderPhaseCombat {
			if !transit && (sectorPos{x: sh.X, y: sh.Y, z: sh.Z}) == pos {
				return true, true
			}
			continue
		}
		if st.destroyedShips[sh.Idx] {
			continue
		}
		sec := st.shipProjectedSector[sh.Idx]
		if transit || sec == nil {
			certain = false
			continue
		}
		if *sec == pos {
			return true, true
		}
	}
	if phase == OrderPhaseStrikes {
		for _, created := range st.createdShips {
			if (sectorPos{x: created.x, y: created.y, z: created.z}) == pos {
				return true, true
			}
		}
	}
	return false, certain
}

func validateFormattedOrdersWithParser(formatted FormattedOrders, addErr func(OrderEntry, string, string)) {
	byPhase := make(map[string][]FormattedOrderLine)
	for _, line := range formatted.Lines {
		byPhase[line.Phase] = append(byPhase[line.Phase], line)
	}
	cursors := make(map[string]int, len(byPhase))
	globalMatched := make(map[int]bool, len(formatted.Lines))

	for _, sec := range orders.Sections() {
		phase := phaseForSection(sec)
		parsed := orders.Parse(formatted.Text, orders.GrammarFor(sec))
		if !parsed.Found {
			continue
		}
		for _, entry := range parsed.Entries {
			if entry.Err == nil {
				continue
			}
			lineText := strings.TrimSpace(entry.Line)
			reason := entry.Err.Error()
			if ig, ok := entry.Err.(*orders.IgnoredError); ok {
				reason = ig.Reason
			}
			matched, ok := matchRejectedLine(phase, lineText, byPhase, cursors, formatted.Lines, globalMatched)
			ordEntry := OrderEntry{Phase: phase}
			if ok {
				ordEntry.ID = matched.OrderID
				ordEntry.Phase = matched.Phase
				ordEntry.Seq = matched.Seq
				ordEntry.Kind = matched.Kind
			}
			addErr(ordEntry, "", fmt.Sprintf("Order syntax rejected by engine parser: %s", reason))
		}
	}
}

func validateOrderShipName(name string) string {
	return validateOrderEntityName(name, "Ship name")
}

func validateOrderPlanetName(name string) string {
	return validateOrderEntityName(name, "Planet name")
}

func validateOrderEntityName(name, label string) string {
	if name == "" {
		return label + " is required."
	}
	if len(name) > 31 {
		return label + " may not exceed 31 characters."
	}
	if unicode.IsDigit(rune(name[0])) {
		return label + " may not start with a digit."
	}
	if strings.ContainsAny(name, ",;\t$!\"") {
		return label + " contains invalid characters (, ; tab $ ! \")."
	}
	return ""
}

func validateMessageText(text string) string {
	if strings.TrimSpace(text) == "" {
		return "Message text cannot be empty."
	}
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	for idx, line := range strings.Split(normalized, "\n") {
		trimmed := strings.TrimLeft(line, " \t,")
		if len(trimmed) >= 3 && strings.EqualFold(trimmed[:3], "ZZZ") {
			return fmt.Sprintf("Message line %d starts with ZZZ, which terminates messages in the engine format.", idx+1)
		}
	}
	return ""
}

func sectionForPhase(phase string) (orders.Section, bool) {
	switch normalizeOrderPhase(phase) {
	case OrderPhaseCombat:
		return orders.SectionCombat, true
	case OrderPhasePreDeparture:
		return orders.SectionPreDeparture, true
	case OrderPhaseJumps:
		return orders.SectionJump, true
	case OrderPhaseProduction:
		return orders.SectionProduction, true
	case OrderPhasePostArrival:
		return orders.SectionPostArrival, true
	case OrderPhaseStrikes:
		return orders.SectionStrike, true
	default:
		return 0, false
	}
}

func phaseForSection(sec orders.Section) string {
	switch sec {
	case orders.SectionCombat:
		return OrderPhaseCombat
	case orders.SectionPreDeparture:
		return OrderPhasePreDeparture
	case orders.SectionJump:
		return OrderPhaseJumps
	case orders.SectionProduction:
		return OrderPhaseProduction
	case orders.SectionPostArrival:
		return OrderPhasePostArrival
	case orders.SectionStrike:
		return OrderPhaseStrikes
	default:
		return ""
	}
}

func isVerbAllowedInSection(sec orders.Section, kind string) bool {
	target := strings.ToUpper(strings.TrimSpace(kind))
	for _, v := range sec.Verbs() {
		if strings.EqualFold(v.String(), target) {
			return true
		}
	}
	return false
}

func pluralize(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}
