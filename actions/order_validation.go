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

	// Track per-colony and per-ship constraints across the revision.
	shipyardUsed := make(map[int]int)
	shipyardBuilt := make(map[int]bool)
	colonySpent := make(map[int]int)
	colonyPlanetOnlySpend := make(map[int]int)
	colonyTreasuryDraw := make(map[int]int)
	colonyHasOrders := make(map[int]bool)
	newShipNames := make(map[string]bool)
	jumpedShips := make(map[int]bool)

	for _, e := range entries {
		phase := normalizeOrderPhase(e.Phase)
		kind := strings.ToLower(strings.TrimSpace(e.Kind))

		sec, ok := sectionForPhase(phase)
		if !ok {
			addErr(e, "phase", fmt.Sprintf("Unknown order phase %q.", e.Phase))
			continue
		}
		if !isVerbAllowedInSection(sec, kind) {
			addErr(e, "kind", fmt.Sprintf("Order %q is not allowed in the %s phase.", kind, phase))
			continue
		}

		switch phase {
		case OrderPhaseProduction:
			validateProductionEntry(
				e, kind, snap, itemByCode, classByCode, techVals,
				shipyardUsed, shipyardBuilt, colonySpent, colonyPlanetOnlySpend,
				colonyTreasuryDraw, colonyHasOrders, newShipNames,
				addErr, addWarn,
			)
		case OrderPhaseJumps:
			validateJumpEntry(e, kind, snap, jumpedShips, addErr, addWarn)
		}
	}

	// Colony spend and treasury budget warnings.
	totalTreasuryDraw := 0
	for _, col := range snap.colonies {
		if col.IsMining || col.IsResort {
			continue
		}
		spent := colonySpent[col.Idx]
		if col.MaxSpend != nil && spent > *col.MaxSpend {
			addWarn(OrderEntry{Phase: OrderPhaseProduction, Kind: "production"}, "budget",
				fmt.Sprintf("PL %s estimated spend (%d) exceeds its turn spending cap (%d).", col.Name, spent, *col.MaxSpend))
		}
		totalTreasuryDraw += colonyTreasuryDraw[col.Idx]
		if col.AvailableToSpend > 0 && !colonyHasOrders[col.Idx] && len(entries) > 0 {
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
			if !jumpedShips[sh.Idx] {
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

func validateProductionEntry(
	e OrderEntry,
	kind string,
	snap speciesOrderSnapshot,
	itemByCode map[string]OrderItemSpec,
	classByCode map[string]OrderShipClassSpec,
	techVals map[string]int,
	shipyardUsed map[int]int,
	shipyardBuilt map[int]bool,
	colonySpent map[int]int,
	colonyPlanetOnlySpend map[int]int,
	colonyTreasuryDraw map[int]int,
	colonyHasOrders map[int]bool,
	newShipNames map[string]bool,
	addErr func(OrderEntry, string, string),
	addWarn func(OrderEntry, string, string),
) {
	if kind == "ally" || kind == "enemy" || kind == "neutral" {
		if kind == "ally" {
			if e.TargetSpeciesID == nil {
				addErr(e, "target_species_id", "Ally requires selecting a met species.")
			} else if _, ok := snap.knownByID[*e.TargetSpeciesID]; !ok {
				addErr(e, "target_species_id", "You can only declare a met species as an ally.")
			}
		}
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
		} else if targetSp.Relation == "enemy" {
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
	e OrderEntry,
	kind string,
	snap speciesOrderSnapshot,
	jumpedShips map[int]bool,
	addErr func(OrderEntry, string, string),
	addWarn func(OrderEntry, string, string),
) {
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
	if sh.StatusCode == enginemodel.UnderConstruction {
		addErr(e, "ship_idx", fmt.Sprintf("%s is still under construction and cannot move.", sh.ShipRef))
		return
	}
	if sh.StatusCode == enginemodel.JumpedInCombat || sh.StatusCode == enginemodel.ForcedJump {
		addErr(e, "ship_idx", fmt.Sprintf("%s cannot jump this turn due to its status.", sh.ShipRef))
		return
	}
	if jumpedShips[sh.Idx] {
		addErr(e, "ship_idx", fmt.Sprintf("%s already has a movement order in the Jumps phase.", sh.ShipRef))
		return
	}
	jumpedShips[sh.Idx] = true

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
		if dx == sh.X && dy == sh.Y && dz == sh.Z {
			addWarn(e, "dest_x", fmt.Sprintf("%s is already in sector (%d, %d, %d).", sh.ShipRef, dx, dy, dz))
			return
		}
		_, mishapHundredths := ComputeJumpMishapPercent(sh.X, sh.Y, sh.Z, dx, dy, dz, snap.species.Techs.GV, sh.Age)
		if mishapHundredths >= 2500 {
			addWarn(e, "dest_x", fmt.Sprintf("%s jump to (%d, %d, %d) has a %.2f%% mishap risk.", sh.ShipRef, dx, dy, dz, float64(mishapHundredths)/100))
		}

	case "pjump":
		if _, _, _, ok := resolveDest(); !ok {
			return
		}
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
		}

	case "wormhole":
		if e.DestNamplaIdx != nil {
			if _, found := snap.colonyByIdx[*e.DestNamplaIdx]; !found {
				addErr(e, "dest_nampla_idx", "Selected arrival colony does not exist.")
			}
		}
	}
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
	if name == "" {
		return "Ship name is required."
	}
	if len(name) > 31 {
		return "Ship name may not exceed 31 characters."
	}
	if unicode.IsDigit(rune(name[0])) {
		return "Ship name may not start with a digit."
	}
	if strings.ContainsAny(name, ",;\t$!\"") {
		return "Ship name contains invalid characters (, ; tab $ ! \")."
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
