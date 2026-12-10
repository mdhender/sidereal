package feature_test

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/engine"
	"app/engine/behaviour"
	enginemodel "app/engine/model"
	"app/models"
	"app/tests"
)

func setupLaunchedGameForTurnOne(t *testing.T, client *laraveltest.Client, numPlayers int) (models.User, models.Game, []models.Species) {
	t.Helper()

	gm := client.Create(factories.User.State(factories.GameMaster))
	game := createGameWithMaster(t, client, gm)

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

	speciesList, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		OrderBy("species_no").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	homeSystems, err := db.Table("world_systems").
		WhereEq("game_id", game.ID).
		WhereEq("home_system", 1).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		Get[models.WorldSystem](client.Context())
	if err != nil {
		t.Fatal(err)
	}

	assigned := make([]models.Species, 0, numPlayers)
	for i := range numPlayers {
		player := client.Create(factories.User.State(factories.Player))
		membership := models.GameUser{GameID: game.ID, UserID: player.ID, Role: models.GameRolePlayer}
		if err := model.Create(client.Context(), &membership); err != nil {
			t.Fatal(err)
		}

		sp := speciesList[i]
		client.ActingAs(&gm).
			Post(client.Route("games.species.assignment.store", "game", &game, "species", &sp), url.Values{
				"user_id": {strconv.FormatInt(player.ID, 10)},
				"x":       {strconv.Itoa(homeSystems[i].X)},
				"y":       {strconv.Itoa(homeSystems[i].Y)},
				"z":       {strconv.Itoa(homeSystems[i].Z)},
				"seed":    {strconv.Itoa(424242 + i*1000)},
			}).
			AssertRedirect(client.Route("games.species.index", "game", &game))

		reloadedSp, err := model.Find[models.Species](client.Context(), sp.ID)
		if err != nil {
			t.Fatal(err)
		}
		assigned = append(assigned, reloadedSp)
	}

	turnsPath := client.Route("games.turns.show", "game", &game)
	client.ActingAs(&gm).Post(client.Route("games.turns.lock.store", "game", &game), nil).AssertRedirect(turnsPath)
	for range models.TurnStages {
		client.ActingAs(&gm).Post(client.Route("games.turns.stages.store", "game", &game), nil).AssertRedirect(turnsPath)
	}
	client.ActingAs(&gm).Post(client.Route("games.turns.release.store", "game", &game), nil).AssertRedirect(turnsPath)

	reloadedGame, err := model.Find[models.Game](client.Context(), game.ID)
	if err != nil {
		t.Fatal(err)
	}
	return gm, reloadedGame, assigned
}

func TestTurnSeedPersistsAcrossRerunsAndRefusesUnparseableSeed(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	gm, game, _ := setupLaunchedGameForTurnOne(t, client, 1)

	run1, err := actions.LockCurrentTurn(ctx, &game, gm.ID)
	if err != nil {
		t.Fatalf("lock turn 1 run 1: %v", err)
	}
	if _, err := actions.ParseTurnSeed(run1.Seed); err != nil {
		t.Fatalf("expected valid run1 seed, got %q: %v", run1.Seed, err)
	}

	turn1, err := actions.FindTurnByNo(ctx, game.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if turn1.Seed == nil || *turn1.Seed != run1.Seed {
		t.Fatalf("expected turn 1 seed %q to be persisted, got %v", run1.Seed, turn1.Seed)
	}
	if game.Seed != nil && run1.Seed == *game.Seed {
		t.Fatalf("expected turn 1 seed %q to be distinct from galaxy seed %q", run1.Seed, *game.Seed)
	}

	// Unlock and re-lock Turn 1 -> must reuse the same turn seed.
	if err := actions.UnlockCurrentTurn(ctx, &game); err != nil {
		t.Fatalf("unlock turn 1: %v", err)
	}
	run2, err := actions.LockCurrentTurn(ctx, &game, gm.ID)
	if err != nil {
		t.Fatalf("lock turn 1 run 2: %v", err)
	}
	if run2.Seed != run1.Seed {
		t.Fatalf("expected turn 1 rerun to reuse seed %q, got %q", run1.Seed, run2.Seed)
	}

	// Complete and release Turn 1 -> Turn 2 gets its own distinct seed.
	for range models.TurnStages {
		if _, err := actions.AdvanceTurnStage(ctx, &game); err != nil {
			t.Fatalf("advance turn 1: %v", err)
		}
	}
	if _, err := actions.ApproveAndReleaseTurn(ctx, &game); err != nil {
		t.Fatalf("release turn 1: %v", err)
	}

	runT2, err := actions.LockCurrentTurn(ctx, &game, gm.ID)
	if err != nil {
		t.Fatalf("lock turn 2: %v", err)
	}
	if runT2.Seed == run1.Seed {
		t.Fatalf("expected turn 2 seed to differ from turn 1 seed %q", run1.Seed)
	}
	if err := actions.UnlockCurrentTurn(ctx, &game); err != nil {
		t.Fatal(err)
	}

	// Corrupt Turn 2's seed to unparseable text and "0" -> LockCurrentTurn must refuse both.
	for _, badSeed := range []string{"not-a-uint64", "0"} {
		if _, err := db.Table("turns").
			WhereEq("game_id", game.ID).
			WhereEq("turn_no", 2).
			Update(ctx, db.Values{"seed": badSeed}); err != nil {
			t.Fatal(err)
		}
		if _, err := actions.LockCurrentTurn(ctx, &game, gm.ID); !errors.Is(err, actions.ErrInvalidTurnSeed) {
			t.Fatalf("expected ErrInvalidTurnSeed for turn seed %q, got %v", badSeed, err)
		}
		client.ActingAs(&gm).
			Post(client.Route("games.turns.lock.store", "game", &game), nil).
			AssertInvalid("turn")
	}

	// Restore valid seed, lock Turn 2, then corrupt turn_runs.seed -> AdvanceTurnStage must refuse.
	if _, err := db.Table("turns").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 2).
		Update(ctx, db.Values{"seed": "987654321"}); err != nil {
		t.Fatal(err)
	}
	lockedRun, err := actions.LockCurrentTurn(ctx, &game, gm.ID)
	if err != nil {
		t.Fatalf("re-lock turn 2: %v", err)
	}
	if _, err := db.Table("turn_runs").
		WhereEq("id", lockedRun.ID).
		Update(ctx, db.Values{"seed": "corrupt-seed"}); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.AdvanceTurnStage(ctx, &game); !errors.Is(err, actions.ErrInvalidTurnSeed) {
		t.Fatalf("expected ErrInvalidTurnSeed on AdvanceTurnStage, got %v", err)
	}
	client.ActingAs(&gm).
		Post(client.Route("games.turns.stages.store", "game", &game), nil).
		AssertInvalid("turn")
}

func TestDefaultOrdersTurnRunProducesEconomicUnitsAndIsRepeatable(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	gm, game, assigned := setupLaunchedGameForTurnOne(t, client, 2)

	turn0, err := actions.FindTurnByNo(ctx, game.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	turn0ReportSp1, err := actions.LoadTurnReport(ctx, &game, &turn0, &assigned[0])
	if err != nil {
		t.Fatal(err)
	}
	expectedT1ProductionSp1 := turn0ReportSp1.Colonies[0].AvailableToSpend
	if expectedT1ProductionSp1 <= 0 {
		t.Fatalf("expected positive Turn 0 available_to_spend, got %d", expectedT1ProductionSp1)
	}

	// Lock Turn 1 with no submitted order revisions -> default orders recorded for both assigned species.
	run1, err := actions.LockCurrentTurn(ctx, &game, gm.ID)
	if err != nil {
		t.Fatalf("lock turn 1: %v", err)
	}
	runOrders, err := model.Query[models.TurnRunOrder]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		WhereEq("run_no", run1.RunNo).
		OrderBy("species_id").
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(runOrders) != 2 {
		t.Fatalf("expected 2 turn_run_orders rows for 2 assigned species, got %d", len(runOrders))
	}
	for _, ro := range runOrders {
		if ro.OrderRevisionID != nil || ro.DefaultBody != nil {
			t.Fatalf("expected no orders bound at lock, got rev=%v default=%v", ro.OrderRevisionID, ro.DefaultBody)
		}
	}

	// Run all stages; the default_orders stage fills in default_body.
	if _, err := actions.RunRemainingTurnStages(ctx, &game); err != nil {
		t.Fatalf("run turn 1 stages: %v", err)
	}
	runOrders, err = model.Query[models.TurnRunOrder]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		WhereEq("run_no", run1.RunNo).
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, ro := range runOrders {
		if ro.DefaultBody == nil || !strings.Contains(*ro.DefaultBody, "START PRODUCTION") {
			t.Fatalf("expected default_body with START PRODUCTION, got %v", ro.DefaultBody)
		}
	}

	worldRun1, err := actions.NewWorldStore(game.ID, 1).LoadWorld(ctx, strconv.FormatInt(game.ID, 10))
	if err != nil {
		t.Fatal(err)
	}
	sp1AfterRun1 := worldRun1.SpeciesByNumber(1)
	if sp1AfterRun1 == nil {
		t.Fatal("expected species 1 in Turn 1 world")
	}
	if sp1AfterRun1.EconUnits != expectedT1ProductionSp1 {
		t.Fatalf("expected SP 1 Turn 1 econ_units = %d from homeworld production, got %d", expectedT1ProductionSp1, sp1AfterRun1.EconUnits)
	}

	turn1, err := actions.FindTurnByNo(ctx, game.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	reportT1Run1, err := actions.LoadTurnReport(ctx, &game, &turn1, &assigned[0])
	if err != nil {
		t.Fatalf("load turn 1 report: %v", err)
	}
	if len(reportT1Run1.SystemScans) != 0 {
		t.Fatalf("expected Turn 1 report not to depend on setup system_scans, got %d scans", len(reportT1Run1.SystemScans))
	}
	if !strings.Contains(reportT1Run1.EventLog, "Production orders:") {
		t.Fatalf("expected Turn 1 event_log to contain engine production output, got %q", reportT1Run1.EventLog)
	}
	if !strings.Contains(reportT1Run1.LegacyText, "START OF TURN 1") {
		t.Fatalf("expected Turn 1 stored report to contain START OF TURN 1")
	}
	if strings.Contains(reportT1Run1.LegacyText, "ORDER SECTION.") {
		t.Fatalf("expected Turn 1 stored report to omit order template")
	}

	storedReport, err := db.Table("world_reports").
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		WhereEq("species_id", assigned[0].ID).
		First[models.WorldReport](ctx)
	if err != nil {
		t.Fatalf("expected world_reports row for Turn 1 SP 1: %v", err)
	}
	if storedReport.Body != reportT1Run1.LegacyText {
		t.Fatalf("expected LoadTurnReport.LegacyText to match stored world_reports.body")
	}

	// Unlock Turn 1 -> candidate rows and world_reports for Turn 1 are discarded.
	if err := actions.UnlockCurrentTurn(ctx, &game); err != nil {
		t.Fatalf("unlock turn 1: %v", err)
	}
	assertTurnRowCount(t, ctx, "world_reports", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_species", game.ID, 1, 0)

	// Re-lock and rerun Turn 1 -> identical world and stored report text.
	if _, err := actions.LockCurrentTurn(ctx, &game, gm.ID); err != nil {
		t.Fatalf("re-lock turn 1: %v", err)
	}
	for range models.TurnStages {
		if _, err := actions.AdvanceTurnStage(ctx, &game); err != nil {
			t.Fatalf("advance turn 1 run 2: %v", err)
		}
	}

	worldRun2, err := actions.NewWorldStore(game.ID, 1).LoadWorld(ctx, strconv.FormatInt(game.ID, 10))
	if err != nil {
		t.Fatal(err)
	}
	assertWorldsEqual(t, "turn 1 rerun matches run 1", worldRun2, worldRun1)

	reportT1Run2, err := actions.LoadTurnReport(ctx, &game, &turn1, &assigned[0])
	if err != nil {
		t.Fatal(err)
	}
	if reportT1Run2.LegacyText != reportT1Run1.LegacyText {
		t.Fatalf("expected identical stored report across reruns")
	}

	// Release Turn 1 and confirm Turn 0's stored report did not change.
	if _, err := actions.ApproveAndReleaseTurn(ctx, &game); err != nil {
		t.Fatalf("release turn 1: %v", err)
	}
	turn0After, err := actions.FindTurnByNo(ctx, game.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	turn0ReportAfter, err := actions.LoadTurnReport(ctx, &game, &turn0After, &assigned[0])
	if err != nil {
		t.Fatal(err)
	}
	if turn0ReportAfter.LegacyText != turn0ReportSp1.LegacyText {
		t.Fatalf("expected released Turn 0 report to remain immutable")
	}
}

func TestTurnCorrectionsApplyInOrderBeforeLocationsAndReapplyOnRerun(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	gm, game, assigned := setupLaunchedGameForTurnOne(t, client, 1)
	sp1 := assigned[0]

	corrections := []struct {
		field    string
		value    string
		isActive bool
	}{
		{field: "eu", value: "500", isActive: true},
		{field: "eu", value: "9999", isActive: false},
		{field: "mi", value: "15", isActive: true},
		{field: "eu", value: "750", isActive: true},
	}
	for i, c := range corrections {
		rec := models.TurnCorrection{
			GameID:    game.ID,
			TurnNo:    1,
			SpeciesID: sp1.ID,
			CreatedBy: &gm.ID,
			Field:     c.field,
			Value:     c.value,
			IsActive:  true,
		}
		if err := model.Create(ctx, &rec); err != nil {
			t.Fatalf("create correction %d: %v", i, err)
		}
		if !c.isActive {
			if _, err := db.Table("turn_corrections").
				WhereEq("id", rec.ID).
				Update(ctx, db.Values{"is_active": false}); err != nil {
				t.Fatalf("deactivate correction %d: %v", i, err)
			}
		}
	}

	if _, err := actions.LockCurrentTurn(ctx, &game, gm.ID); err != nil {
		t.Fatal(err)
	}

	// Stage 1: corrections applies active corrections in id order and logs changes in turn_run_steps.
	locStep, err := actions.AdvanceTurnStage(ctx, &game)
	if err != nil {
		t.Fatalf("advance corrections: %v", err)
	}
	if locStep.Name != "corrections" {
		t.Fatalf("expected first stage to be corrections, got %q", locStep.Name)
	}
	for _, want := range []string{"Corrections applied:", "eu from", "500", "mi from", "15", "750"} {
		if !strings.Contains(locStep.Output, want) {
			t.Errorf("expected locations step output to contain %q, got:\n%s", want, locStep.Output)
		}
	}
	if strings.Contains(locStep.Output, "9999") {
		t.Errorf("expected inactive correction value 9999 not to appear in output:\n%s", locStep.Output)
	}

	afterLoc, err := actions.NewWorldStore(game.ID, 1).LoadWorld(ctx, strconv.FormatInt(game.ID, 10))
	if err != nil {
		t.Fatal(err)
	}
	wsp := afterLoc.SpeciesByNumber(1)
	if wsp.EconUnits != 750 || wsp.TechLevel[enginemodel.MI] != 15 {
		t.Fatalf("expected corrected EU=750 MI=15 after corrections, got EU=%d MI=%d", wsp.EconUnits, wsp.TechLevel[enginemodel.MI])
	}

	// Finish remaining stages and confirm production used corrected starting EU (750) and MI (15).
	for i := 1; i < len(models.TurnStages); i++ {
		if _, err := actions.AdvanceTurnStage(ctx, &game); err != nil {
			t.Fatalf("advance stage %d: %v", i+1, err)
		}
	}
	afterFinish, err := actions.NewWorldStore(game.ID, 1).LoadWorld(ctx, strconv.FormatInt(game.ID, 10))
	if err != nil {
		t.Fatal(err)
	}
	wspFinal := afterFinish.SpeciesByNumber(1)
	if wspFinal.EconUnits <= 750 {
		t.Fatalf("expected Turn 1 EU > 750 (corrected EUs + homeworld production), got %d", wspFinal.EconUnits)
	}
	if wspFinal.TechLevel[enginemodel.MI] != 15 {
		t.Fatalf("expected MI=15 preserved through finish, got %d", wspFinal.TechLevel[enginemodel.MI])
	}

	// Unlock and rerun Turn 1 -> corrections reapply identically.
	if err := actions.UnlockCurrentTurn(ctx, &game); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.LockCurrentTurn(ctx, &game, gm.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.AdvanceTurnStage(ctx, &game); err != nil {
		t.Fatal(err)
	}
	afterRerunLoc, err := actions.NewWorldStore(game.ID, 1).LoadWorld(ctx, strconv.FormatInt(game.ID, 10))
	if err != nil {
		t.Fatal(err)
	}
	wspRerun := afterRerunLoc.SpeciesByNumber(1)
	if wspRerun.EconUnits != 750 || wspRerun.TechLevel[enginemodel.MI] != 15 {
		t.Fatalf("expected corrections reapplied on rerun (EU=750 MI=15), got EU=%d MI=%d", wspRerun.EconUnits, wspRerun.TechLevel[enginemodel.MI])
	}
}

func TestOrderAdapterMatchesBehaviourTransferScenario(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	scenario, err := behaviour.LoadGame(behaviourRoot, "transfer")
	if err != nil {
		t.Fatalf("load transfer scenario: %v", err)
	}

	// Create game and anchors matching behaviour's 9-species galaxy.
	game, gameIDStr := createGameWithSpeciesAnchors(t, client, behaviour.GalaxySpecies)
	now := date.Now(ctx)
	game.GalaxyCommittedAt = &now
	if err := model.Save(ctx, &game); err != nil {
		t.Fatal(err)
	}

	// Set up the exact same starting world in both MemoryStore and WorldStore.
	memEng := engine.New(engine.NewMemoryStore(), gameIDStr).WithSeed(engine.DefaultSeed)
	if err := behaviour.SetUp(ctx, memEng, scenario, behaviourRoot); err != nil {
		t.Fatalf("memory setup: %v", err)
	}
	dbEng := engine.New(actions.NewWorldStore(game.ID, 0), gameIDStr).WithSeed(engine.DefaultSeed)
	if err := behaviour.SetUp(ctx, dbEng, scenario, behaviourRoot); err != nil {
		t.Fatalf("db setup: %v", err)
	}

	releaseAndOpenNextTurn(t, ctx, game.ID, 0)

	speciesByNo := loadSpeciesByNo(t, ctx, game.ID)
	seedStr := strconv.FormatUint(engine.DefaultSeed, 10)

	type transferSpec struct {
		spNo     int
		homeName string
		shipName string
	}
	specs := []transferSpec{
		{spNo: 1, homeName: "Optimus", shipName: "Mule"},
		{spNo: 2, homeName: "The Nest", shipName: "Burro"},
		{spNo: 3, homeName: "Nexus Eleven", shipName: "Camel"},
		{spNo: 4, homeName: "Baar'u'bomba", shipName: "Llama"},
	}

	// Pin Turn 1 seed to engine.DefaultSeed and create typed Turn 1 orders matching transfer/t1/*.ord.
	setTurnSeed(t, ctx, game.ID, 1, seedStr)
	for _, spec := range specs {
		sp := speciesByNo[spec.spNo]
		rev := createSubmittedRevision(t, ctx, game.ID, 1, sp.ID, game.CreatedBy, 1)

		homeIdx := 0
		addOrder(t, ctx, rev.ID, actions.OrderPhaseProduction, 1, "production", func(orderID int64) {
			mustInsert(t, ctx, "order_colony_actions", db.Values{
				"order_id":    orderID,
				"nampla_idx":  homeIdx,
				"nampla_name": spec.homeName,
			})
		})
		addOrder(t, ctx, rev.ID, actions.OrderPhaseProduction, 2, "build", func(orderID int64) {
			mustInsert(t, ctx, "order_item_actions", db.Values{
				"order_id":             orderID,
				"producing_nampla_idx": homeIdx,
				"item":                 "IU",
				"quantity":             30,
			})
		})
		addOrder(t, ctx, rev.ID, actions.OrderPhaseProduction, 3, "build", func(orderID int64) {
			mustInsert(t, ctx, "order_ship_builds", db.Values{
				"order_id":             orderID,
				"producing_nampla_idx": homeIdx,
				"ship_class":           "TR",
				"tonnage":              3,
				"ship_name":            spec.shipName,
			})
		})
	}

	// Run Turn 1 on MemoryStore with raw .ord files.
	if err := memEng.CloseTurn(ctx); err != nil {
		t.Fatal(err)
	}
	for _, phase := range engine.PhaseNames() {
		if err := memEng.RunPhase(ctx, phase, scenario.Turns[0]); err != nil {
			t.Fatalf("memory t1 %s: %v", phase, err)
		}
	}
	wantT1, err := memEng.LoadWorld(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Run Turn 1 through the server workflow using typed order rows.
	runT1, err := actions.LockCurrentTurn(ctx, &game, game.CreatedBy)
	if err != nil {
		t.Fatalf("lock t1: %v", err)
	}
	for _, spec := range specs {
		sp := speciesByNo[spec.spNo]
		ro, err := model.Query[models.TurnRunOrder]().
			WhereEq("game_id", game.ID).
			WhereEq("turn_no", 1).
			WhereEq("run_no", runT1.RunNo).
			WhereEq("species_id", sp.ID).
			First(ctx)
		if err != nil {
			t.Fatalf("load turn_run_orders for SP %d: %v", spec.spNo, err)
		}
		if ro.OrderRevisionID == nil || ro.DefaultBody != nil {
			t.Fatalf("expected pinned order_revision_id for SP %d, got rev=%v default=%v", spec.spNo, ro.OrderRevisionID, ro.DefaultBody)
		}
	}
	for range models.TurnStages {
		if _, err := actions.AdvanceTurnStage(ctx, &game); err != nil {
			t.Fatalf("advance t1: %v", err)
		}
	}
	gotT1, err := actions.NewWorldStore(game.ID, 1).LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatal(err)
	}
	assertWorldsEqual(t, "transfer scenario turn 1 via typed order rows", gotT1, wantT1)

	if _, err := actions.ApproveAndReleaseTurn(ctx, &game); err != nil {
		t.Fatalf("release t1: %v", err)
	}

	// Pin Turn 2 seed and create typed Turn 2 orders matching transfer/t2/*.ord.
	setTurnSeed(t, ctx, game.ID, 2, seedStr)
	for _, spec := range specs {
		sp := speciesByNo[spec.spNo]
		rev := createSubmittedRevision(t, ctx, game.ID, 2, sp.ID, game.CreatedBy, 1)

		homeIdx := 0
		shipIdx := 0

		addOrder(t, ctx, rev.ID, actions.OrderPhasePreDeparture, 1, "transfer", func(orderID int64) {
			mustInsert(t, ctx, "order_item_actions", db.Values{
				"order_id":       orderID,
				"item":           "IU",
				"quantity":       20,
				"src_nampla_idx": homeIdx,
				"dst_ship_idx":   shipIdx,
			})
		})
		addOrder(t, ctx, rev.ID, actions.OrderPhaseProduction, 1, "production", func(orderID int64) {
			mustInsert(t, ctx, "order_colony_actions", db.Values{
				"order_id":   orderID,
				"nampla_idx": homeIdx,
			})
		})
		addOrder(t, ctx, rev.ID, actions.OrderPhasePostArrival, 1, "transfer", func(orderID int64) {
			mustInsert(t, ctx, "order_item_actions", db.Values{
				"order_id":       orderID,
				"item":           "IU",
				"quantity":       5,
				"src_ship_idx":   shipIdx,
				"dst_nampla_idx": homeIdx,
			})
		})
	}

	// Run Turn 2 on MemoryStore with raw .ord files.
	if err := memEng.CloseTurn(ctx); err != nil {
		t.Fatal(err)
	}
	for _, phase := range engine.PhaseNames() {
		if err := memEng.RunPhase(ctx, phase, scenario.Turns[1]); err != nil {
			t.Fatalf("memory t2 %s: %v", phase, err)
		}
	}
	wantT2, err := memEng.LoadWorld(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Run Turn 2 through the server workflow.
	if _, err := actions.LockCurrentTurn(ctx, &game, game.CreatedBy); err != nil {
		t.Fatalf("lock t2: %v", err)
	}
	for range models.TurnStages {
		if _, err := actions.AdvanceTurnStage(ctx, &game); err != nil {
			t.Fatalf("advance t2: %v", err)
		}
	}
	gotT2, err := actions.NewWorldStore(game.ID, 2).LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatal(err)
	}
	assertWorldsEqual(t, "transfer scenario turn 2 via typed order rows", gotT2, wantT2)

	if _, err := actions.ApproveAndReleaseTurn(ctx, &game); err != nil {
		t.Fatalf("release t2: %v", err)
	}

	// Verify withdrawn revision falls back to generated default orders on Turn 3.
	sp1 := speciesByNo[1]
	withdrawnRev := createSubmittedRevision(t, ctx, game.ID, 3, sp1.ID, game.CreatedBy, 1)
	withdrawnAt := date.Now(ctx)
	withdrawnRev.WithdrawnAt = &withdrawnAt
	if err := model.Save(ctx, &withdrawnRev); err != nil {
		t.Fatal(err)
	}
	runT3, err := actions.LockCurrentTurn(ctx, &game, game.CreatedBy)
	if err != nil {
		t.Fatalf("lock t3: %v", err)
	}
	for range 2 { // corrections, default_orders
		if _, err := actions.AdvanceTurnStage(ctx, &game); err != nil {
			t.Fatalf("advance t3: %v", err)
		}
	}
	ro3, err := model.Query[models.TurnRunOrder]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 3).
		WhereEq("run_no", runT3.RunNo).
		WhereEq("species_id", sp1.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ro3.OrderRevisionID != nil || ro3.DefaultBody == nil || !strings.Contains(*ro3.DefaultBody, "START PRODUCTION") {
		t.Fatalf("expected withdrawn revision to fall back to default orders, got rev=%v default=%v", ro3.OrderRevisionID, ro3.DefaultBody)
	}
}

func TestRejectedOrderAdapterMapsEngineErrorsBackToOrderRows(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	gm, game, assigned := setupLaunchedGameForTurnOne(t, client, 1)
	sp1 := assigned[0]

	rev := createSubmittedRevision(t, ctx, game.ID, 1, sp1.ID, gm.ID, 1)

	homeIdx := 0

	// Two identical invalid transfer orders in different phases (pre_departure vs post_arrival)
	// plus an invalid disband of the homeworld and an invalid production ship build.
	badPreDepID := addOrder(t, ctx, rev.ID, actions.OrderPhasePreDeparture, 1, "transfer", func(orderID int64) {
		mustInsert(t, ctx, "order_item_actions", db.Values{
			"order_id":       orderID,
			"item":           "IU",
			"quantity":       10,
			"src_nampla_idx": homeIdx,
			"dst_ship_name":  "TR1 Ghost",
		})
	})
	badDisbandID := addOrder(t, ctx, rev.ID, actions.OrderPhasePreDeparture, 2, "disband", func(orderID int64) {
		mustInsert(t, ctx, "order_colony_actions", db.Values{
			"order_id":   orderID,
			"nampla_idx": homeIdx,
		})
	})
	addOrder(t, ctx, rev.ID, actions.OrderPhaseProduction, 1, "production", func(orderID int64) {
		mustInsert(t, ctx, "order_colony_actions", db.Values{
			"order_id":   orderID,
			"nampla_idx": homeIdx,
		})
	})
	badBuildID := addOrder(t, ctx, rev.ID, actions.OrderPhaseProduction, 2, "build", func(orderID int64) {
		mustInsert(t, ctx, "order_ship_builds", db.Values{
			"order_id":             orderID,
			"producing_nampla_idx": homeIdx,
			"ship_class":           "BR",
			"ship_name":            "TooExpensive",
		})
	})
	badPostArrID := addOrder(t, ctx, rev.ID, actions.OrderPhasePostArrival, 1, "transfer", func(orderID int64) {
		mustInsert(t, ctx, "order_item_actions", db.Values{
			"order_id":       orderID,
			"item":           "IU",
			"quantity":       10,
			"src_nampla_idx": homeIdx,
			"dst_ship_name":  "TR1 Ghost",
		})
	})

	run, err := actions.LockCurrentTurn(ctx, &game, gm.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, formattedBySp, err := actions.LoadTurnRunOrders(ctx, &run)
	if err != nil {
		t.Fatal(err)
	}

	stepsByName := make(map[string]models.TurnRunStep)
	for range models.TurnStages {
		step, err := actions.AdvanceTurnStage(ctx, &game)
		if err != nil {
			t.Fatalf("advance turn 1: %v", err)
		}
		stepsByName[step.Name] = step
	}

	if !strings.Contains(stepsByName["pre_departure"].Output, "2 rejected orders") {
		t.Errorf("expected pre_departure output to report 2 rejected orders, got %q", stepsByName["pre_departure"].Output)
	}
	if !strings.Contains(stepsByName["production"].Output, "1 rejected orders") {
		t.Errorf("expected production output to report 1 rejected orders, got %q", stepsByName["production"].Output)
	}
	if !strings.Contains(stepsByName["post_arrival"].Output, "1 rejected orders") {
		t.Errorf("expected post_arrival output to report 1 rejected orders, got %q", stepsByName["post_arrival"].Output)
	}

	turn1, err := actions.FindTurnByNo(ctx, game.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	report, err := actions.LoadTurnReport(ctx, &game, &turn1, &sp1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report.EventLog, "!!! Order ignored:") {
		t.Fatalf("expected Turn 1 event log to include rejected orders, got:\n%s", report.EventLog)
	}

	rejected := actions.ParseRejectedOrders(report.EventLog, formattedBySp[1])
	if len(rejected) != 4 {
		t.Fatalf("expected 4 mapped rejected orders, got %d: %+v", len(rejected), rejected)
	}

	wantOrderIDs := []int64{badPreDepID, badDisbandID, badBuildID, badPostArrID}
	wantPhases := []string{
		actions.OrderPhasePreDeparture,
		actions.OrderPhasePreDeparture,
		actions.OrderPhaseProduction,
		actions.OrderPhasePostArrival,
	}
	for i := range wantOrderIDs {
		if rejected[i].OrderID != wantOrderIDs[i] {
			t.Errorf("rejected[%d].OrderID = %d, want %d (entry=%+v)", i, rejected[i].OrderID, wantOrderIDs[i], rejected[i])
		}
		if rejected[i].Phase != wantPhases[i] {
			t.Errorf("rejected[%d].Phase = %q, want %q", i, rejected[i].Phase, wantPhases[i])
		}
		if rejected[i].Reason == "" {
			t.Errorf("rejected[%d].Reason is empty", i)
		}
	}
}

func loadSpeciesByNo(t *testing.T, ctx context.Context, gameID int64) map[int]models.Species {
	t.Helper()
	rows, err := model.Query[models.Species]().
		WhereEq("game_id", gameID).
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[int]models.Species, len(rows))
	for _, r := range rows {
		if r.SpeciesNo != nil {
			out[*r.SpeciesNo] = r
		}
	}
	return out
}

func setTurnSeed(t *testing.T, ctx context.Context, gameID int64, turnNo int, seed string) {
	t.Helper()
	if _, err := db.Table("turns").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		Update(ctx, db.Values{"seed": seed}); err != nil {
		t.Fatalf("set turn %d seed: %v", turnNo, err)
	}
}

func createSubmittedRevision(t *testing.T, ctx context.Context, gameID int64, turnNo int, speciesID, userID int64, revNo int) models.OrderRevision {
	t.Helper()
	now := date.Now(ctx)
	rev := models.OrderRevision{
		GameID:      gameID,
		TurnNo:      turnNo,
		SpeciesID:   speciesID,
		RevisionNo:  revNo,
		SubmittedBy: &userID,
		SubmittedAt: &now,
	}
	if err := model.Create(ctx, &rev); err != nil {
		t.Fatalf("create order revision: %v", err)
	}
	return rev
}

func addOrder(t *testing.T, ctx context.Context, revID int64, phase string, seq int, kind string, addDetail func(orderID int64)) int64 {
	t.Helper()
	ord := models.Order{
		OrderRevisionID: revID,
		Phase:           phase,
		Seq:             seq,
		Kind:            kind,
	}
	if err := model.Create(ctx, &ord); err != nil {
		t.Fatalf("create order %s/%s: %v", phase, kind, err)
	}
	if addDetail != nil {
		addDetail(ord.ID)
	}
	return ord.ID
}

func mustInsert(t *testing.T, ctx context.Context, table string, values db.Values) {
	t.Helper()
	if err := db.Table(table).Insert(ctx, values); err != nil {
		t.Fatalf("insert into %s: %v", table, err)
	}
}
