package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOrderEntryAuthorizationAndLockedBoundaries(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm := client.Create(factories.User.State(factories.GameMaster))
	outsider := client.Create(factories.User.State(factories.Player))
	player1 := client.Create(factories.User.State(factories.Player))
	player2 := client.Create(factories.User.State(factories.Player))
	game := createGameWithMaster(t, client, gm)

	for _, u := range []models.User{player1, player2} {
		m := models.GameUser{GameID: game.ID, UserID: u.ID, Role: models.GameRolePlayer}
		if err := model.Create(ctx, &m); err != nil {
			t.Fatal(err)
		}
	}

	// Setup galaxy and assign two players, but do not launch yet (Turn 0).
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"16"},
			"star_count":       {"48"},
			"species_capacity": {"8"},
			"species_radius":   {"6"},
		}).
		AssertRedirect(client.Route("games.galaxy.show", "game", &game))
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.commit", "game", &game), nil).
		AssertRedirect(client.Route("games.galaxy.show", "game", &game))

	speciesList, err := model.Query[models.Species]().WhereEq("game_id", game.ID).OrderBy("species_no").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	homeSystems, err := db.Table("world_systems").
		WhereEq("game_id", game.ID).
		WhereEq("home_system", 1).
		OrderBy("x").OrderBy("y").OrderBy("z").
		Get[models.WorldSystem](ctx)
	if err != nil {
		t.Fatal(err)
	}

	sp1, sp2 := speciesList[0], speciesList[1]
	for i, pair := range []struct {
		u  models.User
		sp models.Species
	}{{player1, sp1}, {player2, sp2}} {
		client.ActingAs(&gm).
			Post(client.Route("games.species.assignment.store", "game", &game, "species", &pair.sp), url.Values{
				"user_id": {strconv.FormatInt(pair.u.ID, 10)},
				"x":       {strconv.Itoa(homeSystems[i].X)},
				"y":       {strconv.Itoa(homeSystems[i].Y)},
				"z":       {strconv.Itoa(homeSystems[i].Z)},
				"seed":    {strconv.Itoa(55000 + i*100)},
			}).
			AssertRedirect(client.Route("games.species.index", "game", &game))
	}

	ordersPath := client.Route("games.orders.show", "game", &game)
	draftPath := client.Route("games.orders.draft.update", "game", &game)
	submitPath := client.Route("games.orders.submission.store", "game", &game)

	// Unauthenticated redirects to login; outsider gets 404.
	client.Get(ordersPath).AssertRedirect("/login")
	client.ActingAs(&outsider).Get(ordersPath).AssertNotFound()

	// Unlaunched game forbids orders even for assigned players.
	client.ActingAs(&player1).Get(ordersPath).AssertForbidden()
	client.ActingAs(&player1).PutJSON(draftPath, map[string]any{"orders": []any{}}).AssertForbidden()

	// Launch Turn 0 -> Turn 1 opens.
	turnsPath := client.Route("games.turns.show", "game", &game)
	client.ActingAs(&gm).Post(client.Route("games.turns.lock.store", "game", &game), nil).AssertRedirect(turnsPath)
	if _, err := actions.RunRemainingTurnStages(ctx, &game); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&gm).Post(client.Route("games.turns.release.store", "game", &game), nil).AssertRedirect(turnsPath)

	// Assigned player can open their workbench; GM without species gets 403 on /orders
	// but can inspect any species via /turns/{turnNo}/orders/{species}.
	client.ActingAs(&player1).Get(ordersPath).AssertOK().AssertInertia("Games/Orders")
	client.ActingAs(&gm).Get(ordersPath).AssertForbidden()

	sp1Turn1Path := client.Route("games.turns.orders.show", "game", &game, "turnNo", 1, "species", &sp1)
	sp2Turn1Path := client.Route("games.turns.orders.show", "game", &game, "turnNo", 1, "species", &sp2)
	client.ActingAs(&gm).Get(sp1Turn1Path).AssertOK().AssertInertia("Games/Orders")
	client.ActingAs(&player1).Get(sp2Turn1Path).AssertNotFound()

	// Lock Turn 1 -> player can still view orders read-only, but cannot save or submit.
	client.ActingAs(&gm).Post(client.Route("games.turns.lock.store", "game", &game), nil).AssertRedirect(turnsPath)
	client.ActingAs(&player1).Get(ordersPath).AssertOK().AssertInertia("Games/Orders")
	client.ActingAs(&player1).PutJSON(draftPath, map[string]any{"orders": []any{}}).AssertForbidden()
	client.ActingAs(&player1).PostJSON(submitPath, map[string]any{"orders": []any{}}).AssertForbidden()
}

func TestOrderCopyOnEditWithdrawAndTier2Validation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm, game, assigned := setupLaunchedGameForTurnOne(t, client, 1)
	sp1 := assigned[0]
	player, err := model.Find[models.User](ctx, *sp1.UserID)
	if err != nil {
		t.Fatal(err)
	}

	ordersPath := client.Route("games.orders.show", "game", &game)
	draftPath := client.Route("games.orders.draft.update", "game", &game)
	draftStartPath := client.Route("games.orders.draft.store", "game", &game)
	draftDiscardPath := client.Route("games.orders.draft.destroy", "game", &game)
	submitPath := client.Route("games.orders.submission.store", "game", &game)
	withdrawPath := client.Route("games.orders.submission.destroy", "game", &game)

	// 1. Hard validation errors block submission (exceeding shipyard cap + item tech too low).
	invalidOrders := []map[string]any{
		{
			"phase":                "production",
			"kind":                 "build",
			"target_type":          "ship",
			"producing_nampla_idx": 0,
			"ship_class":           "TR",
			"tonnage":              1,
			"ship_name":            "ScoutOne",
		},
		{
			"phase":                "production",
			"kind":                 "build",
			"target_type":          "ship",
			"producing_nampla_idx": 0,
			"ship_class":           "TR",
			"tonnage":              1,
			"ship_name":            "ScoutTwo", // exceeds 1 homeworld shipyard
		},
		{
			"phase":                "production",
			"kind":                 "build",
			"target_type":          "item",
			"producing_nampla_idx": 0,
			"item":                 "GW", // requires BI 50
			"quantity":             1,
		},
	}

	client.ActingAs(&player).
		PostJSON(submitPath, map[string]any{"orders": invalidOrders}).
		AssertStatus(422)

	// Even when submission fails validation, the draft revision was saved (not submitted).
	rev1, err := model.Query[models.OrderRevision]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		WhereEq("species_id", sp1.ID).
		First(ctx)
	if err != nil {
		t.Fatalf("expected saved draft revision after rejected submit: %v", err)
	}
	if rev1.SubmittedAt != nil {
		t.Fatalf("expected rev1 to remain unsubmitted when validation failed")
	}

	validation, err := actions.ValidateOrderRevision(ctx, game.ID, 1, &sp1, rev1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if validation.Valid || len(validation.Errors) < 2 {
		t.Fatalf("expected >= 2 validation errors (shipyard + tech), got %+v", validation.Errors)
	}

	// 2. Fix draft to valid orders and submit Rev #1.
	validRev1Orders := []map[string]any{
		{
			"phase":                "production",
			"kind":                 "build",
			"target_type":          "ship",
			"producing_nampla_idx": 0,
			"ship_class":           "TR",
			"tonnage":              1,
			"ship_name":            "Pathfinder",
		},
		{
			"phase":                "production",
			"kind":                 "research",
			"producing_nampla_idx": 0,
			"tech":                 "GV",
			"amount":               50,
		},
	}

	client.ActingAs(&player).
		PutJSON(draftPath, map[string]any{"orders": validRev1Orders}).
		AssertRedirect(ordersPath)
	client.ActingAs(&player).
		PostJSON(submitPath, map[string]any{}).
		AssertRedirect(ordersPath)

	reloadedRev1, err := model.Find[models.OrderRevision](ctx, rev1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedRev1.SubmittedAt == nil || reloadedRev1.WithdrawnAt != nil {
		t.Fatalf("expected rev1 to be submitted and active, got submitted=%v withdrawn=%v", reloadedRev1.SubmittedAt, reloadedRev1.WithdrawnAt)
	}

	// 3. Copy-on-edit: starting a new draft clones Rev #1 into Draft Rev #2 while keeping Rev #1 active.
	client.ActingAs(&player).
		PostJSON(draftStartPath, map[string]any{}).
		AssertRedirect(ordersPath)

	revs, err := model.Query[models.OrderRevision]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		WhereEq("species_id", sp1.ID).
		OrderBy("revision_no").
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(revs) != 2 || revs[0].SubmittedAt == nil || revs[1].SubmittedAt != nil {
		t.Fatalf("expected Rev #1 submitted and Rev #2 draft, got %+v", revs)
	}

	// Modify Draft Rev #2 without submitting, then lock Turn 1 -> engine must pin Rev #1!
	draftRev2Orders := []map[string]any{
		{
			"phase":                "production",
			"kind":                 "research",
			"producing_nampla_idx": 0,
			"tech":                 "ML",
			"amount":               25,
		},
	}
	client.ActingAs(&player).
		PutJSON(draftPath, map[string]any{"orders": draftRev2Orders}).
		AssertRedirect(ordersPath)

	run1, err := actions.LockCurrentTurn(ctx, &game, gm.ID)
	if err != nil {
		t.Fatal(err)
	}
	ro1, err := model.Query[models.TurnRunOrder]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		WhereEq("run_no", run1.RunNo).
		WhereEq("species_id", sp1.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ro1.OrderRevisionID == nil || *ro1.OrderRevisionID != revs[0].ID {
		t.Fatalf("expected lock to pin submitted Rev #1 (%d) despite unsubmitted Draft Rev #2, got %v", revs[0].ID, ro1.OrderRevisionID)
	}

	// Unlock Turn 1, discard Draft Rev #2, then verify Rev #1 is still intact.
	if err := actions.UnlockCurrentTurn(ctx, &game); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&player).Delete(draftDiscardPath).AssertRedirect(ordersPath)

	remainingRevs, err := model.Query[models.OrderRevision]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		WhereEq("species_id", sp1.ID).
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(remainingRevs) != 1 || remainingRevs[0].ID != revs[0].ID {
		t.Fatalf("expected only Rev #1 after discarding draft, got %+v", remainingRevs)
	}

	// Withdraw Rev #1 -> locking Turn 1 must bind no revision (falls back to default orders).
	client.ActingAs(&player).Delete(withdrawPath).AssertRedirect(ordersPath)

	run2, err := actions.LockCurrentTurn(ctx, &game, gm.ID)
	if err != nil {
		t.Fatal(err)
	}
	ro2, err := model.Query[models.TurnRunOrder]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		WhereEq("run_no", run2.RunNo).
		WhereEq("species_id", sp1.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ro2.OrderRevisionID != nil {
		t.Fatalf("expected withdrawn submission to bind nil revision on lock, got %v", *ro2.OrderRevisionID)
	}
}

func TestSubmittedProductionAndJumpOrdersExecuteThroughEngine(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm, game, assigned := setupLaunchedGameForTurnOne(t, client, 1)
	sp1 := assigned[0]
	player, err := model.Find[models.User](ctx, *sp1.UserID)
	if err != nil {
		t.Fatal(err)
	}

	ordersPath := client.Route("games.orders.show", "game", &game)
	submitPath := client.Route("games.orders.submission.store", "game", &game)

	// Turn 1: Build TR1 Pathfinder (100 EU), Build 10 IU (10 EU), Research 50 GV.
	t1Orders := []map[string]any{
		{
			"phase":                "production",
			"kind":                 "build",
			"target_type":          "ship",
			"producing_nampla_idx": 0,
			"ship_class":           "TR",
			"tonnage":              1,
			"ship_name":            "Pathfinder",
		},
		{
			"phase":                "production",
			"kind":                 "build",
			"target_type":          "item",
			"producing_nampla_idx": 0,
			"item":                 "IU",
			"quantity":             10,
		},
		{
			"phase":                "production",
			"kind":                 "research",
			"producing_nampla_idx": 0,
			"tech":                 "GV",
			"amount":               50,
		},
	}

	client.ActingAs(&player).
		PostJSON(submitPath, map[string]any{"orders": t1Orders}).
		AssertRedirect(ordersPath)

	// Lock, run all stages, and release Turn 1.
	if _, err := actions.LockCurrentTurn(ctx, &game, gm.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RunRemainingTurnStages(ctx, &game); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ApproveAndReleaseTurn(ctx, &game); err != nil {
		t.Fatal(err)
	}

	// Verify Pathfinder was built in Turn 1 world state and historical Turn 1 orders load read-only.
	w1, err := actions.NewWorldStore(game.ID, 1).LoadWorld(ctx, strconv.FormatInt(game.ID, 10))
	if err != nil {
		t.Fatal(err)
	}
	wsp1 := w1.SpeciesByNumber(1)
	if wsp1 == nil || len(wsp1.Ships) == 0 || wsp1.Ships[0].Name != "Pathfinder" {
		t.Fatalf("expected TR1 Pathfinder to be constructed on Turn 1, got ships=%+v", wsp1.Ships)
	}

	turn1, err := actions.FindTurnByNo(ctx, game.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	wbHist, err := actions.LoadOrderWorkbench(ctx, &game, &turn1, &sp1, false)
	if err != nil {
		t.Fatal(err)
	}
	if wbHist.CanEdit || wbHist.IsOpenTurn || len(wbHist.Orders) != 3 {
		t.Fatalf("expected read-only Turn 1 workbench with 3 orders, got canEdit=%v open=%v count=%d", wbHist.CanEdit, wbHist.IsOpenTurn, len(wbHist.Orders))
	}
	if !strings.Contains(wbHist.PreviewText, "Build TR1 Pathfinder") {
		t.Fatalf("expected canonical preview text to contain Build TR1 Pathfinder, got:\n%s", wbHist.PreviewText)
	}

	// Pick a destination star system near Pathfinder for Turn 2 Jump.
	var destSys *models.WorldSystem
	systems, err := db.Table("world_systems").WhereEq("game_id", game.ID).Get[models.WorldSystem](ctx)
	if err != nil {
		t.Fatal(err)
	}
	bestDistSq := 999999
	for i := range systems {
		s := &systems[i]
		dx := s.X - wsp1.X
		dy := s.Y - wsp1.Y
		dz := s.Z - wsp1.Z
		dSq := dx*dx + dy*dy + dz*dz
		if dSq > 0 && dSq < bestDistSq {
			bestDistSq = dSq
			destSys = s
		}
	}
	if destSys == nil {
		t.Fatal("expected another star system in galaxy")
	}

	// Turn 2: Submit a Jump order for Pathfinder (idx 0) to destSys.
	t2Orders := []map[string]any{
		{
			"phase":    "jumps",
			"kind":     "jump",
			"ship_idx": 0,
			"dest_x":   destSys.X,
			"dest_y":   destSys.Y,
			"dest_z":   destSys.Z,
		},
	}

	client.ActingAs(&player).
		PostJSON(submitPath, map[string]any{"orders": t2Orders}).
		AssertRedirect(ordersPath)

	// Confirm Turn 2 workbench loads Pathfinder in Ships and formats the Jump order.
	turn2, err := actions.FindTurnByNo(ctx, game.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	wbT2, err := actions.LoadOrderWorkbench(ctx, &game, &turn2, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(wbT2.Ships) != 1 || wbT2.Ships[0].Name != "Pathfinder" {
		t.Fatalf("expected Turn 2 workbench to list Pathfinder, got %+v", wbT2.Ships)
	}
	if !strings.Contains(wbT2.PreviewText, "Jump TR1 Pathfinder,") {
		t.Fatalf("expected Turn 2 preview to contain Jump TR1 Pathfinder, got:\n%s", wbT2.PreviewText)
	}

	// Run Turn 2 through the engine and confirm the jump order executed (no ignored-order error).
	if _, err := actions.LockCurrentTurn(ctx, &game, gm.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RunRemainingTurnStages(ctx, &game); err != nil {
		t.Fatal(err)
	}
	turn2Report, err := actions.LoadTurnReport(ctx, &game, &turn2, &sp1)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(turn2Report.EventLog, "!!! Order ignored:") {
		t.Fatalf("expected Turn 2 Jump order to be accepted without error, got log:\n%s", turn2Report.EventLog)
	}
}

func TestPhase2PreDeparturePostArrivalDiplomacyAndMessages(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm, game, assigned := setupLaunchedGameForTurnOne(t, client, 2)
	sp1, sp2 := assigned[0], assigned[1]
	player1, err := model.Find[models.User](ctx, *sp1.UserID)
	if err != nil {
		t.Fatal(err)
	}

	ordersPath := client.Route("games.orders.show", "game", &game)
	draftPath := client.Route("games.orders.draft.update", "game", &game)
	submitPath := client.Route("games.orders.submission.store", "game", &game)

	turn1, err := actions.FindTurnByNo(ctx, game.ID, 1)
	if err != nil {
		t.Fatal(err)
	}

	// Load SP1's home system so we can pick a real unnamed orbit to Name.
	wbInitial, err := actions.LoadOrderWorkbench(ctx, &game, &turn1, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	home := wbInitial.Colonies[0]
	var homePlanets []models.WorldPlanet
	homePlanets, err = db.Table("world_planets").
		WhereEq("game_id", game.ID).
		WhereEq("x", home.X).
		WhereEq("y", home.Y).
		WhereEq("z", home.Z).
		OrderBy("orbit").
		Get[models.WorldPlanet](ctx)
	if err != nil {
		t.Fatal(err)
	}
	unnamedPN := 0
	for _, pl := range homePlanets {
		if pl.Orbit != home.PN {
			unnamedPN = pl.Orbit
			break
		}
	}
	if unnamedPN == 0 {
		t.Fatalf("expected at least one other planet in home system (%d,%d,%d)", home.X, home.Y, home.Z)
	}

	// 1. Before contact, diplomacy/messages targeting unmet SP2 and illegal homeworld/ZZZ orders must fail Tier 2 validation.
	badOrders := []map[string]any{
		{
			"phase":             "pre_departure",
			"kind":              "message",
			"target_species_id": sp2.ID,
			"message_text":      "Greetings!\n   zzz sneaky terminator\nAfter line",
		},
		{
			"phase":      "pre_departure",
			"kind":       "disband",
			"nampla_idx": 0,
		},
		{
			"phase":          "pre_departure",
			"kind":           "install",
			"dst_nampla_idx": 0,
		},
		{
			"phase":      "post_arrival",
			"kind":       "terraform",
			"nampla_idx": 0,
		},
		{
			"phase": "post_arrival",
			"kind":  "tech",
		},
	}

	client.ActingAs(&player1).
		PutJSON(draftPath, map[string]any{"orders": badOrders}).
		AssertRedirect(ordersPath)

	wbBad, err := actions.LoadOrderWorkbench(ctx, &game, &turn1, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	if wbBad.Validation.Valid {
		t.Fatalf("expected invalid Phase 2 draft to fail validation")
	}
	var errMsgs []string
	for _, e := range wbBad.Validation.Errors {
		errMsgs = append(errMsgs, e.Message)
	}
	joinedErrs := strings.Join(errMsgs, "\n")
	for _, want := range []string{"ZZZ", "have met", "disband your homeworld", "healthy homeworld", "terraform your homeworld", "not allowed"} {
		if !strings.Contains(joinedErrs, want) {
			t.Fatalf("expected validation errors to mention %q, got:\n%s", want, joinedErrs)
		}
	}

	// Submit must refuse the invalid draft.
	client.ActingAs(&player1).
		PostJSON(submitPath, map[string]any{"orders": badOrders}).
		AssertStatus(422)

	// 2. Establish species contact between SP1 and SP2 at Turn 0.
	if err := db.Table("knowledge_species_contacts").Insert(ctx, db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"contact_id": sp2.ID,
		"turn_no":    0,
		"seq":        1,
		"source":     "locations",
	}); err != nil {
		t.Fatal(err)
	}

	// Submit a complete Phase 2 order set spanning Pre-Departure, Production (build + diplomacy), and Post-Arrival (scan, send, teach, ally, auto).
	validOrders := []map[string]any{
		{
			"phase":             "pre_departure",
			"kind":              "ally",
			"target_species_id": sp2.ID,
		},
		{
			"phase":             "pre_departure",
			"kind":              "message",
			"target_species_id": sp2.ID,
			"message_text":      "Peace and trade from Turn 1.\nLet us share coordinates.",
		},
		{
			"phase":       "pre_departure",
			"kind":        "name",
			"x":           home.X,
			"y":           home.Y,
			"z":           home.Z,
			"pn":          unnamedPN,
			"planet_name": "Outpost One",
		},
		{
			"phase":                "production",
			"kind":                 "build",
			"target_type":          "ship",
			"producing_nampla_idx": 0,
			"ship_class":           "TR",
			"tonnage":              1,
			"ship_name":            "Courier",
		},
		{
			"phase":             "production",
			"kind":              "neutral",
			"target_species_id": sp2.ID,
		},
		{
			"phase":     "post_arrival",
			"kind":      "scan",
			"ship_name": "Courier",
		},
		{
			"phase":             "post_arrival",
			"kind":              "send",
			"target_species_id": sp2.ID,
			"amount":            50,
		},
		{
			"phase":             "post_arrival",
			"kind":              "teach",
			"tech":              "MI",
			"amount":            5,
			"target_species_id": sp2.ID,
		},
		{
			"phase":             "post_arrival",
			"kind":              "ally",
			"target_species_id": sp2.ID,
		},
		{
			"phase": "post_arrival",
			"kind":  "auto",
		},
	}

	client.ActingAs(&player1).
		PostJSON(submitPath, map[string]any{"orders": validOrders}).
		AssertRedirect(ordersPath)

	wbValid, err := actions.LoadOrderWorkbench(ctx, &game, &turn1, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	if !wbValid.Validation.Valid {
		t.Fatalf("expected valid Phase 2 orders to pass validation, got errors: %+v", wbValid.Validation.Errors)
	}
	for _, snippet := range []string{
		"START PRE-DEPARTURE",
		"Ally SP ",
		"Send 50 SP ",
		"Message SP ",
		"Peace and trade from Turn 1.",
		"ZZZ",
		"Name ",
		"PL Outpost One",
		"Build TR1 Courier",
		"Scan TR1 Courier",
		"Teach MI 5 SP ",
		"Auto",
	} {
		if !strings.Contains(wbValid.PreviewText, snippet) {
			t.Fatalf("expected preview text to contain %q, got:\n%s", snippet, wbValid.PreviewText)
		}
	}

	// Execute Turn 1 through the real engine and verify every Phase 2 order took effect cleanly.
	if _, err := actions.LockCurrentTurn(ctx, &game, gm.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RunRemainingTurnStages(ctx, &game); err != nil {
		t.Fatal(err)
	}

	turn1ReportSP1, err := actions.LoadTurnReport(ctx, &game, &turn1, &sp1)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(turn1ReportSP1.EventLog, "!!! Order ignored:") {
		t.Fatalf("expected all Phase 2 orders to run without ignored-order errors, got log:\n%s", turn1ReportSP1.EventLog)
	}
	if !strings.Contains(turn1ReportSP1.EventLog, "Named PL Outpost One") {
		t.Fatalf("expected Outpost One to be named in SP1 event log, got:\n%s", turn1ReportSP1.EventLog)
	}
	if !strings.Contains(turn1ReportSP1.EventLog, "An AUTO order was executed.") {
		t.Fatalf("expected AUTO order confirmation in SP1 event log, got:\n%s", turn1ReportSP1.EventLog)
	}
	if !strings.Contains(turn1ReportSP1.EventLog, "50 economic units were sent") {
		t.Fatalf("expected Send 50 EUs in SP1 event log, got:\n%s", turn1ReportSP1.EventLog)
	}

	turn1ReportSP2, err := actions.LoadTurnReport(ctx, &game, &turn1, &sp2)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(turn1ReportSP2.EventLog, "Peace and trade from Turn 1.") {
		t.Fatalf("expected SP2 to receive SP1's diplomatic message, got:\n%s", turn1ReportSP2.EventLog)
	}

	w1, err := actions.NewWorldStore(game.ID, 1).LoadWorld(ctx, strconv.FormatInt(game.ID, 10))
	if err != nil {
		t.Fatal(err)
	}
	wsp1 := w1.SpeciesByNumber(1)
	if !wsp1.AutoOrders {
		t.Fatalf("expected AutoOrders=true on SP1 after Post-Arrival Auto order")
	}

	// Release Turn 1 -> Turn 2 opens with TR1 Courier and PL Outpost One in SP1's world state.
	if _, err := actions.ApproveAndReleaseTurn(ctx, &game); err != nil {
		t.Fatal(err)
	}
	turn2, err := actions.FindTurnByNo(ctx, game.ID, 2)
	if err != nil {
		t.Fatal(err)
	}

	// Verify sequence-sensitive diplomacy (Enemy -> Send fails; Enemy -> Neutral -> Send passes)
	// plus fleet/cargo/base/telescope round-trip formatting and parser parity.
	enemySendOrders := []map[string]any{
		{
			"phase":             "pre_departure",
			"kind":              "enemy",
			"target_species_id": sp2.ID,
		},
		{
			"phase":             "pre_departure",
			"kind":              "send",
			"target_species_id": sp2.ID,
			"amount":            10,
		},
		{
			"phase":     "post_arrival",
			"kind":      "telescope",
			"ship_idx":  0,
			"ship_name": "Courier",
		},
	}
	client.ActingAs(&player1).
		PostJSON(submitPath, map[string]any{"orders": enemySendOrders}).
		AssertStatus(422)

	wbT2Bad, err := actions.LoadOrderWorkbench(ctx, &game, &turn2, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	var t2Errs []string
	for _, e := range wbT2Bad.Validation.Errors {
		t2Errs = append(t2Errs, e.Message)
	}
	joinedT2Errs := strings.Join(t2Errs, "\n")
	for _, want := range []string{"enemy species", "only starbases can run Telescope"} {
		if !strings.Contains(joinedT2Errs, want) {
			t.Fatalf("expected Turn 2 validation errors to mention %q, got:\n%s", want, joinedT2Errs)
		}
	}

	// Now save a valid Turn 2 draft covering Transfer, Orbit, Unload, Install, Base, Repair, Deep, Neutral->Send, and Telescope on the new Base.
	t2ValidOrders := []map[string]any{
		{
			"phase":          "pre_departure",
			"kind":           "transfer",
			"item":           "CU",
			"quantity":       0,
			"src_nampla_idx": 0,
			"dst_ship_idx":   0,
		},
		{
			"phase":           "pre_departure",
			"kind":            "orbit",
			"ship_idx":        0,
			"dest_nampla_idx": 1,
		},
		{
			"phase":    "pre_departure",
			"kind":     "unload",
			"ship_idx": 0,
		},
		{
			"phase":          "pre_departure",
			"kind":           "install",
			"dst_nampla_idx": 1,
			"item":           "IU",
			"quantity":       0,
		},
		{
			"phase":          "pre_departure",
			"kind":           "base",
			"src_nampla_idx": 0,
			"ship_name":      "Citadel",
			"quantity":       2,
		},
		{
			"phase":    "pre_departure",
			"kind":     "deep",
			"ship_idx": 0,
		},
		{
			"phase":  "pre_departure",
			"kind":   "repair",
			"x":      home.X,
			"y":      home.Y,
			"z":      home.Z,
			"amount": 0,
		},
		{
			"phase":             "pre_departure",
			"kind":              "enemy",
			"target_species_id": sp2.ID,
		},
		{
			"phase":             "pre_departure",
			"kind":              "neutral",
			"target_species_id": sp2.ID,
		},
		{
			"phase":             "pre_departure",
			"kind":              "send",
			"target_species_id": sp2.ID,
			"amount":            10,
		},
		{
			"phase":     "post_arrival",
			"kind":      "telescope",
			"ship_name": "Citadel",
		},
	}

	client.ActingAs(&player1).
		PostJSON(submitPath, map[string]any{"orders": t2ValidOrders}).
		AssertRedirect(ordersPath)

	wbT2Valid, err := actions.LoadOrderWorkbench(ctx, &game, &turn2, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	if !wbT2Valid.Validation.Valid {
		t.Fatalf("expected valid Turn 2 Phase 2 orders, got errors: %+v", wbT2Valid.Validation.Errors)
	}
	for _, snippet := range []string{
		"Transfer 0 CU, PL ",
		"Orbit TR1 Courier, PL Outpost One",
		"Unload TR1 Courier",
		"Install 0 IU, PL Outpost One",
		"Base 2 PL ",
		"BA Citadel",
		"Deep TR1 Courier",
		"Repair ",
		"Send 10 SP ",
		"Telescope BA Citadel",
	} {
		if !strings.Contains(wbT2Valid.PreviewText, snippet) {
			t.Fatalf("expected Turn 2 preview text to contain %q, got:\n%s", snippet, wbT2Valid.PreviewText)
		}
	}
}

func TestPhase3BattleOrdersAndGMOrderRegister(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm, game, assigned := setupLaunchedGameForTurnOne(t, client, 3)
	sp1, sp2, sp3 := assigned[0], assigned[1], assigned[2]
	player1, err := model.Find[models.User](ctx, *sp1.UserID)
	if err != nil {
		t.Fatal(err)
	}
	player2, err := model.Find[models.User](ctx, *sp2.UserID)
	if err != nil {
		t.Fatal(err)
	}

	ordersPath := client.Route("games.orders.show", "game", &game)
	draftPath := client.Route("games.orders.draft.update", "game", &game)
	submitPath := client.Route("games.orders.submission.store", "game", &game)

	turn1, err := actions.FindTurnByNo(ctx, game.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	wb, err := actions.LoadOrderWorkbench(ctx, &game, &turn1, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	home := wb.Colonies[0]
	at := func(kind string, fields map[string]any) map[string]any {
		row := map[string]any{"phase": "combat", "kind": kind, "battle_x": home.X, "battle_y": home.Y, "battle_z": home.Z}
		for k, v := range fields {
			row[k] = v
		}
		return row
	}

	// Hard errors: an order before any Battle, a battle where SP1 has nothing,
	// a planet option without an orbit, out-of-range Withdraw, and a
	// combat-only Engage option in Strikes.
	badOrders := []map[string]any{
		{"phase": "combat", "kind": "target", "target": 1},
		{"phase": "combat", "kind": "battle", "battle_x": home.X + 1, "battle_y": home.Y, "battle_z": home.Z},
		at("battle", nil),
		at("engage", map[string]any{"engage_option": 2}),
		at("withdraw", map[string]any{"transport_age": 0, "warship_age": 150, "fleet_percent": 10}),
		{"phase": "strikes", "kind": "battle", "battle_x": home.X, "battle_y": home.Y, "battle_z": home.Z},
		{"phase": "strikes", "kind": "engage", "engage_option": 5, "pn": home.PN, "battle_x": home.X, "battle_y": home.Y, "battle_z": home.Z},
	}
	client.ActingAs(&player1).
		PutJSON(draftPath, map[string]any{"orders": badOrders}).
		AssertRedirect(ordersPath)
	wbBad, err := actions.LoadOrderWorkbench(ctx, &game, &turn1, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	var errMsgs []string
	for _, e := range wbBad.Validation.Errors {
		errMsgs = append(errMsgs, e.Phase+": "+e.Message)
	}
	joined := strings.Join(errMsgs, "\n")
	for _, want := range []string{
		"combat: Combat orders must follow a Battle order.",
		"combat: You have no ships or populated colonies in sector",
		"needs a planet orbit",
		"from 0 to 100",
		"strikes: Strikes allow only Engage options 0–4.",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected validation error %q, got:\n%s", want, joined)
		}
	}
	client.ActingAs(&player1).
		PostJSON(submitPath, map[string]any{"orders": badOrders}).
		AssertStatus(422)

	// A full battle card in Combat and a defensive one in Strikes.
	validOrders := []map[string]any{
		at("battle", nil),
		at("engage", map[string]any{"engage_option": 2, "pn": home.PN}),
		at("attack", nil),
		at("target", map[string]any{"target": 1}),
		at("withdraw", map[string]any{"transport_age": 10, "warship_age": 20, "fleet_percent": 30}),
		at("haven", map[string]any{"haven_x": home.X + 1, "haven_y": home.Y, "haven_z": home.Z}),
		at("summary", nil),
		{"phase": "strikes", "kind": "battle", "battle_x": home.X, "battle_y": home.Y, "battle_z": home.Z},
		{"phase": "strikes", "kind": "engage", "engage_option": 0, "battle_x": home.X, "battle_y": home.Y, "battle_z": home.Z},
	}
	client.ActingAs(&player1).
		PostJSON(submitPath, map[string]any{"orders": validOrders}).
		AssertRedirect(ordersPath)

	wbValid, err := actions.LoadOrderWorkbench(ctx, &game, &turn1, &sp1, true)
	if err != nil {
		t.Fatal(err)
	}
	if !wbValid.Validation.Valid {
		t.Fatalf("expected valid battle orders, got errors: %+v", wbValid.Validation.Errors)
	}
	battleLine := fmt.Sprintf("Battle %d %d %d", home.X, home.Y, home.Z)
	for _, snippet := range []string{
		"START COMBAT\n    " + battleLine + "\n    Engage 2 " + strconv.Itoa(home.PN) + "\n    Attack 0\n    Target 1\n    Withdraw 10 20 30\n",
		fmt.Sprintf("Haven %d %d %d", home.X+1, home.Y, home.Z),
		"Summary\nEND",
		"START STRIKES\n    " + battleLine + "\n    Engage 0\nEND",
	} {
		if !strings.Contains(wbValid.PreviewText, snippet) {
			t.Fatalf("expected preview to contain %q, got:\n%s", snippet, wbValid.PreviewText)
		}
	}
	warned := false
	for _, w := range wbValid.Validation.Warnings {
		warned = warned || strings.Contains(w.Message, "no declared enemies")
	}
	if !warned {
		t.Fatalf("expected Attack 0 without enemies to warn, got: %+v", wbValid.Validation.Warnings)
	}

	// SP1 opens a copy-on-edit draft; SP2 only saves a draft; SP3 never starts.
	client.ActingAs(&player1).Post(client.Route("games.orders.draft.store", "game", &game), nil).AssertRedirect(ordersPath)
	client.ActingAs(&player2).
		PutJSON(draftPath, map[string]any{"orders": []map[string]any{{"phase": "post_arrival", "kind": "auto"}}}).
		AssertRedirect(ordersPath)

	workflow, err := actions.LoadTurnWorkflowState(ctx, &game)
	if err != nil {
		t.Fatal(err)
	}
	statusBySpecies := make(map[int64]actions.OrderSubmissionStatus)
	for _, s := range workflow.OrderSubmissions {
		statusBySpecies[s.SpeciesID] = s
	}
	if s := statusBySpecies[sp1.ID]; s.Status != "submitted" || s.RevisionNo == nil || *s.RevisionNo != 1 ||
		s.SubmittedAt == nil || s.OrderCount != len(validOrders) || s.WarningCount == 0 {
		t.Fatalf("expected SP1 submitted rev 1 with %d orders and warnings, got %+v", len(validOrders), s)
	}
	if s := statusBySpecies[sp2.ID]; s.Status != "draft" {
		t.Fatalf("expected SP2 draft only, got %+v", s)
	}
	if s := statusBySpecies[sp3.ID]; s.Status != "none" {
		t.Fatalf("expected SP3 not started, got %+v", s)
	}
	client.ActingAs(&gm).Get(client.Route("games.turns.show", "game", &game)).AssertOK()

	// GM inspection shows the submission lock will bind, not SP1's open draft.
	client.ActingAs(&gm).
		Get(client.Route("games.turns.orders.show", "game", &game, "turnNo", "1", "species", &sp1)).
		AssertOK()
	wbGM, err := actions.LoadOrderWorkbench(ctx, &game, &turn1, &sp1, false)
	if err != nil {
		t.Fatal(err)
	}
	if wbGM.Revisions.Working == nil || wbGM.Revisions.Working.Status != "submitted" || wbGM.Revisions.Working.RevisionNo != 1 {
		t.Fatalf("expected GM to inspect submitted rev 1, got %+v", wbGM.Revisions.Working)
	}

	// The submitted battle orders run through the real engine.
	if _, err := actions.LockCurrentTurn(ctx, &game, gm.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RunRemainingTurnStages(ctx, &game); err != nil {
		t.Fatal(err)
	}
	report, err := actions.LoadTurnReport(ctx, &game, &turn1, &sp1)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(report.EventLog, "!!! Order ignored:") {
		t.Fatalf("expected battle orders to run without ignored orders, got log:\n%s", report.EventLog)
	}
	for _, want := range []string{
		fmt.Sprintf("A battle order was issued for sector %d %d %d.", home.X, home.Y, home.Z),
		fmt.Sprintf("Engagement order 2 %d was specified.", home.PN),
		"Withdrawal conditions were set to 10 20 30.",
		"Summary mode was specified.",
		"Strike orders:",
	} {
		if !strings.Contains(report.EventLog, want) {
			t.Fatalf("expected event log to contain %q, got:\n%s", want, report.EventLog)
		}
	}
}
