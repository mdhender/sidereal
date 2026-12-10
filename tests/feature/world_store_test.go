package feature_test

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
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

const behaviourRoot = "../../engine/behaviour"

func TestWorldStoreRoundTripAndDeltaWrites(t *testing.T) {
	t.Parallel()

	client := tests.New(t)
	ctx := client.Context()
	game, gameIDStr := createGameWithSpeciesAnchors(t, client, behaviour.GalaxySpecies)

	defGame, err := behaviour.LoadGame(behaviourRoot, behaviour.DefaultGame)
	if err != nil {
		t.Fatal(err)
	}

	// Build Turn 0 world using behaviour.SetUp against both WorldStore and MemoryStore.
	memStore := engine.NewMemoryStore()
	memEng := engine.New(memStore, gameIDStr).WithSeed(engine.DefaultSeed)
	if err := behaviour.SetUp(ctx, memEng, defGame, behaviourRoot); err != nil {
		t.Fatalf("memory setup: %v", err)
	}

	turn0Store := actions.NewWorldStore(game.ID, 0)
	dbEng := engine.New(turn0Store, gameIDStr).WithSeed(engine.DefaultSeed)
	if err := behaviour.SetUp(ctx, dbEng, defGame, behaviourRoot); err != nil {
		t.Fatalf("world store setup: %v", err)
	}

	wantTurn0, err := memEng.LoadWorld(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gotTurn0, err := dbEng.LoadWorld(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertWorldsEqual(t, "after behaviour.SetUp", gotTurn0, wantTurn0)

	// Enrich Turn 0 with a ship with items, ally/enemy relations, contact,
	// message, transaction, location, and log so every table is exercised.
	sp1 := wantTurn0.SpeciesByNumber(1)
	sh := &enginemodel.Ship{
		Name:     "Explorer",
		X:        sp1.X,
		Y:        sp1.Y,
		Z:        sp1.Z,
		PN:       sp1.PN,
		Status:   enginemodel.InOrbit,
		ShipType: enginemodel.FTL,
		Class:    enginemodel.TR,
		Tonnage:  5,
		Age:      1,
	}
	sh.ItemQuantity[enginemodel.RM] = 10
	sh.ItemQuantity[enginemodel.CU] = 5
	sp1.Ships = append(sp1.Ships, sh)
	sp1.NumShips = len(sp1.Ships)

	enginemodel.SetSpeciesBit(&sp1.Ally, 2)
	enginemodel.SetSpeciesBit(&sp1.Enemy, 3)
	wantTurn0.RecordContact(sp1, 2, enginemodel.ContactSector)
	wantTurn0.Messages = map[int]string{101: "Greetings from Turn 0.\n"}
	wantTurn0.Transactions = []enginemodel.Transaction{
		{Type: enginemodel.EUTransfer, Donor: 1, Recipient: 2, Value: 50, Name1: "SP1", Name2: "SP2"},
	}
	wantTurn0.Locations = []enginemodel.Location{
		{S: 1, X: sp1.X, Y: sp1.Y, Z: sp1.Z},
	}
	sp1.Logf("Turn 0 extra log line.\n")

	if err := turn0Store.IngestWorld(ctx, gameIDStr, wantTurn0); err != nil {
		t.Fatalf("ingest enriched turn 0: %v", err)
	}
	reloadedTurn0, err := turn0Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatalf("load enriched turn 0: %v", err)
	}
	assertWorldsEqual(t, "turn 0 round trip", reloadedTurn0, wantTurn0)

	// Release Turn 0 and open Turn 1.
	releaseAndOpenNextTurn(t, ctx, game.ID, 0)

	turn1Store := actions.NewWorldStore(game.ID, 1)
	turn1Start, err := turn1Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatalf("load fresh turn 1: %v", err)
	}
	expectedTurn1Start := wantTurn0.Clone()
	engine.CloseTurn(expectedTurn1Start)
	assertWorldsEqual(t, "fresh turn 1 carries dated state without prior turn events", turn1Start, expectedTurn1Start)

	// Mutate Turn 1 the way a turn would: ship moved, item gone to zero, ally
	// dropped, new enemy + contact, new message, log text, planet & gas change.
	wantTurn1 := turn1Start.Clone()
	sp1t1 := wantTurn1.SpeciesByNumber(1)
	targetSys := findUnvisitedSystem(t, wantTurn1, 1)
	ship1 := sp1t1.Ships[0]
	ship1.X, ship1.Y, ship1.Z, ship1.PN = targetSys.X, targetSys.Y, targetSys.Z, 0
	ship1.Status = enginemodel.InDeepSpace
	ship1.JustJumped = 1
	ship1.ItemQuantity[enginemodel.RM] = 0 // dropped to zero; CU stays 5

	wantTurn1.RecordVisit(targetSys, 1, enginemodel.VisitJump)
	sp1t1.Ally = [enginemodel.NumContactWords]uint32{} // ally 2 dropped
	enginemodel.SetSpeciesBit(&sp1t1.Enemy, 4)         // enemy 4 added; enemy 3 unchanged
	wantTurn1.RecordContact(sp1t1, 4, enginemodel.ContactCombat)
	wantTurn1.Messages[102] = "Turn 1 dispatch.\n"
	sp1t1.Logf("Turn 1 jump log.\n")

	targetPlanet, gasSlotIdx := findPlanetWithGas(t, wantTurn1)
	targetPlanet.EconEfficiency = 85
	targetPlanet.Gas[gasSlotIdx] = 0
	targetPlanet.GasPercent[gasSlotIdx] = 0

	if err := turn1Store.IngestWorld(ctx, gameIDStr, wantTurn1); err != nil {
		t.Fatalf("ingest turn 1: %v", err)
	}

	// Both turns must come back exactly as saved.
	gotTurn0After, err := turn0Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatalf("reload turn 0 after turn 1 save: %v", err)
	}
	assertWorldsEqual(t, "turn 0 unchanged after turn 1 save", gotTurn0After, wantTurn0)

	gotTurn1, err := turn1Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatalf("load turn 1: %v", err)
	}
	assertWorldsEqual(t, "turn 1 round trip", gotTurn1, wantTurn1)

	// Verify Turn 1 wrote only the rows that changed.
	assertTurnRowCount(t, ctx, "world_galaxies", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_planets", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "world_planet_gases", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "world_species", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_species_neutral_gases", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_species_poison_gases", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_species_techs", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_species_allies", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "world_species_enemies", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "world_namplas", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_nampla_items", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_ships", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "world_ship_items", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "world_species_logs", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "world_messages", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "world_transactions", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "world_locations", game.ID, 1, 0)
	assertTurnRowCount(t, ctx, "knowledge_system_visits", game.ID, 1, 1)
	assertTurnRowCount(t, ctx, "knowledge_species_contacts", game.ID, 1, 1)
}

func TestWorldStoreBehaviourGamesMatchMemoryStore(t *testing.T) {
	t.Parallel()

	allGames, err := behaviour.AllGames(behaviourRoot)
	if err != nil {
		t.Fatal(err)
	}
	note, err := behaviour.NoOrdersNote(behaviourRoot)
	if err != nil {
		t.Fatal(err)
	}

	for _, g := range allGames {
		g := g
		t.Run(g.Name, func(t *testing.T) {
			t.Parallel()

			client := tests.New(t)
			ctx := client.Context()
			game, gameIDStr := createGameWithSpeciesAnchors(t, client, behaviour.GalaxySpecies)

			memEng := engine.New(engine.NewMemoryStore(), gameIDStr).WithSeed(engine.DefaultSeed)
			if err := behaviour.SetUp(ctx, memEng, g, behaviourRoot); err != nil {
				t.Fatalf("memory setup: %v", err)
			}

			dbEng := engine.New(actions.NewWorldStore(game.ID, 0), gameIDStr).WithSeed(engine.DefaultSeed)
			if err := behaviour.SetUp(ctx, dbEng, g, behaviourRoot); err != nil {
				t.Fatalf("db setup: %v", err)
			}

			memW, err := memEng.LoadWorld(ctx)
			if err != nil {
				t.Fatal(err)
			}
			dbW, err := dbEng.LoadWorld(ctx)
			if err != nil {
				t.Fatal(err)
			}
			assertWorldsEqual(t, g.Name+"/t0 setup", dbW, memW)

			for k, orders := range g.Turns {
				turnNo := k + 1
				releaseAndOpenNextTurn(t, ctx, game.ID, turnNo-1)

				// MemoryStore calls CloseTurn between turns; WorldStore opens the
				// next turn directly without calling CloseTurn.
				if err := memEng.CloseTurn(ctx); err != nil {
					t.Fatal(err)
				}
				dbEng = engine.New(actions.NewWorldStore(game.ID, turnNo), gameIDStr).WithSeed(engine.DefaultSeed)

				memW, err := memEng.LoadWorld(ctx)
				if err != nil {
					t.Fatal(err)
				}
				dbW, err := dbEng.LoadWorld(ctx)
				if err != nil {
					t.Fatal(err)
				}
				assertWorldsEqual(t, g.Name+"/t"+strconv.Itoa(turnNo)+" start", dbW, memW)

				memOrders := orders
				dbOrders := orders
				if orders == nil {
					if memOrders, err = memEng.CreateOrders(ctx, note, func(int) bool { return true }); err != nil {
						t.Fatalf("memory CreateOrders t%d: %v", turnNo, err)
					}
					if dbOrders, err = dbEng.CreateOrders(ctx, note, func(int) bool { return true }); err != nil {
						t.Fatalf("db CreateOrders t%d: %v", turnNo, err)
					}
					if !maps.EqualFunc(memOrders, dbOrders, bytes.Equal) {
						t.Fatalf("%s/t%d: default orders differ between memory and db store", g.Name, turnNo)
					}
				}

				for _, phase := range engine.PhaseNames() {
					if err := memEng.RunPhase(ctx, phase, memOrders); err != nil {
						t.Fatalf("%s/t%d memory %s: %v", g.Name, turnNo, phase, err)
					}
					if err := dbEng.RunPhase(ctx, phase, dbOrders); err != nil {
						t.Fatalf("%s/t%d db %s: %v", g.Name, turnNo, phase, err)
					}

					memAfter, err := memEng.LoadWorld(ctx)
					if err != nil {
						t.Fatal(err)
					}
					dbAfter, err := dbEng.LoadWorld(ctx)
					if err != nil {
						t.Fatal(err)
					}
					assertWorldsEqual(t, g.Name+"/t"+strconv.Itoa(turnNo)+" after "+phase, dbAfter, memAfter)
				}
			}
		})
	}
}

func TestWorldStoreRefusesReleasedTurnAndDiscardRevertsState(t *testing.T) {
	t.Parallel()

	client := tests.New(t)
	ctx := client.Context()
	game, gameIDStr := createGameWithSpeciesAnchors(t, client, behaviour.GalaxySpecies)

	defGame, err := behaviour.LoadGame(behaviourRoot, behaviour.DefaultGame)
	if err != nil {
		t.Fatal(err)
	}

	turn0Store := actions.NewWorldStore(game.ID, 0)
	dbEng := engine.New(turn0Store, gameIDStr).WithSeed(engine.DefaultSeed)
	if err := behaviour.SetUp(ctx, dbEng, defGame, behaviourRoot); err != nil {
		t.Fatal(err)
	}
	releasedTurn0, err := turn0Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatal(err)
	}

	releaseAndOpenNextTurn(t, ctx, game.ID, 0)

	// Released Turn 0 refuses both IngestWorld and DiscardTurn.
	if err := turn0Store.IngestWorld(ctx, gameIDStr, releasedTurn0); !errors.Is(err, actions.ErrTurnReleased) {
		t.Fatalf("expected ErrTurnReleased on IngestWorld for released turn 0, got %v", err)
	}
	if err := actions.DiscardTurn(ctx, game.ID, 0); !errors.Is(err, actions.ErrTurnReleased) {
		t.Fatalf("expected ErrTurnReleased on DiscardTurn for released turn 0, got %v", err)
	}

	// Write candidate changes to open Turn 1.
	turn1Store := actions.NewWorldStore(game.ID, 1)
	candidate, err := turn1Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatal(err)
	}
	sp1 := candidate.SpeciesByNumber(1)
	sp1.EconUnits += 777
	sp1.Logf("candidate turn 1 event\n")
	candidate.Messages = map[int]string{999: "discard me"}
	unvisited := findUnvisitedSystem(t, candidate, 1)
	candidate.RecordVisit(unvisited, 1, enginemodel.VisitJump)
	candidate.RecordContact(sp1, 2, enginemodel.ContactSector)

	if err := turn1Store.IngestWorld(ctx, gameIDStr, candidate); err != nil {
		t.Fatalf("ingest candidate turn 1: %v", err)
	}

	loadedCandidate, err := turn1Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatal(err)
	}
	if loadedCandidate.SpeciesByNumber(1).EconUnits != sp1.EconUnits {
		t.Fatalf("expected candidate econ units %d, got %d", sp1.EconUnits, loadedCandidate.SpeciesByNumber(1).EconUnits)
	}

	// Discard Turn 1 and verify state falls back to released Turn 0.
	if err := actions.DiscardTurn(ctx, game.ID, 1); err != nil {
		t.Fatalf("discard turn 1: %v", err)
	}

	reverted, err := turn1Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatalf("load reverted turn 1: %v", err)
	}
	wantReverted := releasedTurn0.Clone()
	engine.CloseTurn(wantReverted)
	assertWorldsEqual(t, "turn 1 after discard matches released turn 0", reverted, wantReverted)

	// Released Turn 0 itself is still intact.
	reloadedTurn0, err := turn0Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatal(err)
	}
	assertWorldsEqual(t, "turn 0 intact after turn 1 discard", reloadedTurn0, releasedTurn0)
}

func TestWorldStoreRefusesMismatchedVisitsContactsAndMissingSpecies(t *testing.T) {
	t.Parallel()

	client := tests.New(t)
	ctx := client.Context()
	game, gameIDStr := createGameWithSpeciesAnchors(t, client, behaviour.GalaxySpecies)

	defGame, err := behaviour.LoadGame(behaviourRoot, behaviour.DefaultGame)
	if err != nil {
		t.Fatal(err)
	}

	turn0Store := actions.NewWorldStore(game.ID, 0)
	dbEng := engine.New(turn0Store, gameIDStr).WithSeed(engine.DefaultSeed)
	if err := behaviour.SetUp(ctx, dbEng, defGame, behaviourRoot); err != nil {
		t.Fatal(err)
	}
	releaseAndOpenNextTurn(t, ctx, game.ID, 0)

	turn1Store := actions.NewWorldStore(game.ID, 1)
	base, err := turn1Store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		t.Fatal(err)
	}

	// 1. VisitedBy bit set directly without a SystemVisit event.
	w1 := base.Clone()
	unvisited := findUnvisitedSystem(t, w1, 1)
	enginemodel.SetSpeciesBit(&unvisited.VisitedBy, 1)
	if err := turn1Store.IngestWorld(ctx, gameIDStr, w1); !errors.Is(err, actions.ErrVisitMismatch) {
		t.Fatalf("expected ErrVisitMismatch for bit without event, got %v", err)
	}

	// 2. SystemVisit event present without VisitedBy bit.
	w2 := base.Clone()
	u2 := findUnvisitedSystem(t, w2, 1)
	w2.SystemVisits = append(w2.SystemVisits, enginemodel.SystemVisit{
		Species: 1, X: u2.X, Y: u2.Y, Z: u2.Z, Source: enginemodel.VisitJump,
	})
	if err := turn1Store.IngestWorld(ctx, gameIDStr, w2); !errors.Is(err, actions.ErrVisitMismatch) {
		t.Fatalf("expected ErrVisitMismatch for event without bit, got %v", err)
	}

	// 3. Prior turn's VisitedBy bit cleared.
	w3 := base.Clone()
	sp1Home := w3.SpeciesByNumber(1).HomePlanet().System
	sp1Home.VisitedBy = [enginemodel.NumContactWords]uint32{}
	if err := turn1Store.IngestWorld(ctx, gameIDStr, w3); !errors.Is(err, actions.ErrVisitMismatch) {
		t.Fatalf("expected ErrVisitMismatch when prior VisitedBy bit cleared, got %v", err)
	}

	// 4. Contact bit set directly without a SpeciesContact event.
	w4 := base.Clone()
	enginemodel.SetSpeciesBit(&w4.SpeciesByNumber(1).Contact, 2)
	if err := turn1Store.IngestWorld(ctx, gameIDStr, w4); !errors.Is(err, actions.ErrContactMismatch) {
		t.Fatalf("expected ErrContactMismatch for contact bit without event, got %v", err)
	}

	// 5. SpeciesContact event present without Contact bit.
	w5 := base.Clone()
	w5.SpeciesContacts = append(w5.SpeciesContacts, enginemodel.SpeciesContact{
		Species: 1, Contact: 2, Source: enginemodel.ContactSector,
	})
	if err := turn1Store.IngestWorld(ctx, gameIDStr, w5); !errors.Is(err, actions.ErrContactMismatch) {
		t.Fatalf("expected ErrContactMismatch for contact event without bit, got %v", err)
	}

	// 6. Species with no anchor row in species table is refused.
	w6 := base.Clone()
	w6.Species = append(w6.Species, &enginemodel.Species{ID: behaviour.GalaxySpecies + 1, Name: "Ghost"})
	if err := turn1Store.IngestWorld(ctx, gameIDStr, w6); err == nil {
		t.Fatalf("expected error for species without anchor row")
	}
}

func createGameWithSpeciesAnchors(t *testing.T, client *laraveltest.Client, numSpecies int) (models.Game, string) {
	t.Helper()

	ctx := client.Context()
	gm := client.Create(factories.User.State(factories.GameMaster))
	game := models.Game{
		Name:            filepath.Base(t.Name()),
		Status:          models.GameActive,
		SpeciesCapacity: numSpecies,
		CreatedBy:       gm.ID,
	}
	if err := model.Create(ctx, &game); err != nil {
		t.Fatalf("create game: %v", err)
	}

	turn0 := models.Turn{GameID: game.ID, TurnNo: 0}
	if err := model.Create(ctx, &turn0); err != nil {
		t.Fatalf("create turn 0: %v", err)
	}

	for n := 1; n <= numSpecies; n++ {
		speciesNo := n
		sp := models.Species{GameID: game.ID, SpeciesNo: &speciesNo}
		if err := model.Create(ctx, &sp); err != nil {
			t.Fatalf("create species %d: %v", n, err)
		}
	}

	return game, strconv.FormatInt(game.ID, 10)
}

func releaseAndOpenNextTurn(t *testing.T, ctx context.Context, gameID int64, turnNo int) {
	t.Helper()

	turn, err := model.Query[models.Turn]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		First(ctx)
	if err != nil {
		t.Fatalf("find turn %d: %v", turnNo, err)
	}
	now := date.Now(ctx)
	turn.ReleasedAt = &now
	if err := model.Save(ctx, &turn); err != nil {
		t.Fatalf("release turn %d: %v", turnNo, err)
	}

	next := models.Turn{GameID: gameID, TurnNo: turnNo + 1}
	if err := model.Create(ctx, &next); err != nil {
		t.Fatalf("create turn %d: %v", turnNo+1, err)
	}
}

func findUnvisitedSystem(t *testing.T, w *enginemodel.World, speciesNo int) *enginemodel.System {
	t.Helper()
	for _, s := range w.Systems {
		if !enginemodel.ContactBit(s.VisitedBy, speciesNo-1) {
			return s
		}
	}
	t.Fatalf("no unvisited system found for species %d", speciesNo)
	return nil
}

func findPlanetWithGas(t *testing.T, w *enginemodel.World) (*enginemodel.Planet, int) {
	t.Helper()
	for _, s := range w.Systems {
		for _, p := range s.Planets {
			for i := 0; i < 4; i++ {
				if p.Gas[i] != 0 && p.GasPercent[i] != 0 {
					return p, i
				}
			}
		}
	}
	t.Fatalf("no planet with atmospheric gas found")
	return nil, 0
}

func assertTurnRowCount(t *testing.T, ctx context.Context, table string, gameID int64, turnNo int, want int) {
	t.Helper()
	got, err := db.Table(table).
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		Count(ctx)
	if err != nil {
		t.Fatalf("count %s turn %d: %v", table, turnNo, err)
	}
	if got != want {
		t.Errorf("%s at turn %d: got %d rows, want %d", table, turnNo, got, want)
	}
}

func assertWorldsEqual(t *testing.T, label string, got, want *enginemodel.World) {
	t.Helper()

	if got.Galaxy != want.Galaxy {
		t.Fatalf("%s: Galaxy = %+v, want %+v", label, got.Galaxy, want.Galaxy)
	}

	if len(got.Systems) != len(want.Systems) {
		t.Fatalf("%s: len(Systems) = %d, want %d", label, len(got.Systems), len(want.Systems))
	}
	for i := range want.Systems {
		gs, ws := got.Systems[i], want.Systems[i]
		if gs.X != ws.X || gs.Y != ws.Y || gs.Z != ws.Z ||
			gs.Type != ws.Type || gs.Color != ws.Color || gs.Size != ws.Size ||
			gs.HomeSystem != ws.HomeSystem || gs.WormHere != ws.WormHere ||
			gs.WormX != ws.WormX || gs.WormY != ws.WormY || gs.WormZ != ws.WormZ ||
			gs.Message != ws.Message || gs.VisitedBy != ws.VisitedBy {
			t.Fatalf("%s: System[%d] = %+v, want %+v", label, i, gs, ws)
		}
		if len(gs.Planets) != len(ws.Planets) {
			t.Fatalf("%s: System[%d] (%d,%d,%d) len(Planets) = %d, want %d", label, i, ws.X, ws.Y, ws.Z, len(gs.Planets), len(ws.Planets))
		}
		for j := range ws.Planets {
			gp, wp := gs.Planets[j], ws.Planets[j]
			if gp.System != gs {
				t.Fatalf("%s: System[%d].Planets[%d].System pointer not resolved", label, i, j)
			}
			assertPlanetsEqual(t, label, gp, wp)
		}
	}

	if len(got.HomeSystemTemplates) != len(want.HomeSystemTemplates) {
		t.Fatalf("%s: len(HomeSystemTemplates) = %d, want %d", label, len(got.HomeSystemTemplates), len(want.HomeSystemTemplates))
	}
	for k, wPlanets := range want.HomeSystemTemplates {
		gPlanets, ok := got.HomeSystemTemplates[k]
		if !ok || len(gPlanets) != len(wPlanets) {
			t.Fatalf("%s: HomeSystemTemplates[%d] len = %d (ok=%v), want %d", label, k, len(gPlanets), ok, len(wPlanets))
		}
		for j := range wPlanets {
			if gPlanets[j].System != nil {
				t.Fatalf("%s: HomeSystemTemplates[%d][%d].System != nil", label, k, j)
			}
			assertPlanetsEqual(t, label, gPlanets[j], wPlanets[j])
		}
	}

	if len(got.Species) != len(want.Species) {
		t.Fatalf("%s: len(Species) = %d, want %d", label, len(got.Species), len(want.Species))
	}
	for i := range want.Species {
		gsp, wsp := got.Species[i], want.Species[i]
		if gsp.ID != wsp.ID || gsp.Name != wsp.Name ||
			gsp.GovtName != wsp.GovtName || gsp.GovtType != wsp.GovtType ||
			gsp.X != wsp.X || gsp.Y != wsp.Y || gsp.Z != wsp.Z || gsp.PN != wsp.PN ||
			gsp.RequiredGas != wsp.RequiredGas || gsp.RequiredGasMin != wsp.RequiredGasMin || gsp.RequiredGasMax != wsp.RequiredGasMax ||
			gsp.NeutralGas != wsp.NeutralGas || gsp.PoisonGas != wsp.PoisonGas ||
			gsp.AutoOrders != wsp.AutoOrders ||
			gsp.TechLevel != wsp.TechLevel || gsp.InitTechLevel != wsp.InitTechLevel ||
			gsp.TechKnowledge != wsp.TechKnowledge || gsp.TechEps != wsp.TechEps ||
			gsp.HpOriginalBase != wsp.HpOriginalBase || gsp.EconUnits != wsp.EconUnits ||
			gsp.FleetCost != wsp.FleetCost || gsp.FleetPercentCost != wsp.FleetPercentCost ||
			gsp.Contact != wsp.Contact ||
			maskSpeciesBits(gsp.Ally, want.Species) != maskSpeciesBits(wsp.Ally, want.Species) ||
			maskSpeciesBits(gsp.Enemy, want.Species) != maskSpeciesBits(wsp.Enemy, want.Species) ||
			gsp.NumNamplas != wsp.NumNamplas || gsp.NumShips != wsp.NumShips {
			t.Fatalf("%s: Species[%d] (ID %d) differs:\ngot:  %+v\nwant: %+v", label, i, wsp.ID, gsp, wsp)
		}
		if !bytes.Equal(gsp.Log, wsp.Log) {
			t.Fatalf("%s: Species %d Log differs:\ngot:  %q\nwant: %q", label, wsp.ID, string(gsp.Log), string(wsp.Log))
		}
		if len(gsp.Namplas) != len(wsp.Namplas) {
			t.Fatalf("%s: Species %d len(Namplas) = %d, want %d", label, wsp.ID, len(gsp.Namplas), len(wsp.Namplas))
		}
		for j := range wsp.Namplas {
			gnp, wnp := gsp.Namplas[j], wsp.Namplas[j]
			gnpVal, wnpVal := *gnp, *wnp
			gnpVal.Planet, wnpVal.Planet = nil, nil
			if gnpVal != wnpVal {
				t.Fatalf("%s: Species %d Nampla[%d] differs:\ngot:  %+v\nwant: %+v", label, wsp.ID, j, gnpVal, wnpVal)
			}
			if (gnp.Planet == nil) != (wnp.Planet == nil) {
				t.Fatalf("%s: Species %d Nampla[%d].Planet nil=%v, want nil=%v", label, wsp.ID, j, gnp.Planet == nil, wnp.Planet == nil)
			}
			if gnp.Planet != nil && wnp.Planet != nil {
				assertPlanetsEqual(t, label, gnp.Planet, wnp.Planet)
			}
		}
		if len(gsp.Ships) != len(wsp.Ships) {
			t.Fatalf("%s: Species %d len(Ships) = %d, want %d", label, wsp.ID, len(gsp.Ships), len(wsp.Ships))
		}
		for j := range wsp.Ships {
			if *gsp.Ships[j] != *wsp.Ships[j] {
				t.Fatalf("%s: Species %d Ship[%d] differs:\ngot:  %+v\nwant: %+v", label, wsp.ID, j, *gsp.Ships[j], *wsp.Ships[j])
			}
		}
	}

	if !slices.Equal(got.Locations, want.Locations) {
		t.Fatalf("%s: Locations differ:\ngot:  %+v\nwant: %+v", label, got.Locations, want.Locations)
	}
	if !slices.Equal(got.Transactions, want.Transactions) {
		t.Fatalf("%s: Transactions differ:\ngot:  %+v\nwant: %+v", label, got.Transactions, want.Transactions)
	}
	if !maps.Equal(got.Messages, want.Messages) {
		t.Fatalf("%s: Messages differ:\ngot:  %+v\nwant: %+v", label, got.Messages, want.Messages)
	}
	if !slices.Equal(got.SystemVisits, want.SystemVisits) {
		t.Fatalf("%s: SystemVisits differ:\ngot:  %+v\nwant: %+v", label, got.SystemVisits, want.SystemVisits)
	}
	if !slices.Equal(got.SpeciesContacts, want.SpeciesContacts) {
		t.Fatalf("%s: SpeciesContacts differ:\ngot:  %+v\nwant: %+v", label, got.SpeciesContacts, want.SpeciesContacts)
	}
}

func assertPlanetsEqual(t *testing.T, label string, got, want *enginemodel.Planet) {
	t.Helper()
	gVal, wVal := *got, *want
	gVal.System, wVal.System = nil, nil
	if gVal != wVal {
		t.Fatalf("%s: Planet orbit %d differs:\ngot:  %+v\nwant: %+v", label, want.Orbit, gVal, wVal)
	}
}

func maskSpeciesBits(bits [enginemodel.NumContactWords]uint32, species []*enginemodel.Species) [enginemodel.NumContactWords]uint32 {
	var masked [enginemodel.NumContactWords]uint32
	for _, sp := range species {
		if enginemodel.ContactBit(bits, sp.ID-1) {
			enginemodel.SetSpeciesBit(&masked, sp.ID)
		}
	}
	return masked
}
