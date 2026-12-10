package feature_test

import (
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
