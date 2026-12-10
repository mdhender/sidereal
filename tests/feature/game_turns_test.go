package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTurnProcessingWorkflowFromTurnZeroToTurnOneAndTwo(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	otherGM := client.Create(factories.User.State(factories.GameMaster))
	player := client.Create(factories.User.State(factories.Player))
	game := createGameWithMaster(t, client, gm)

	membership := models.GameUser{GameID: game.ID, UserID: player.ID, Role: models.GameRolePlayer}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	turnsPath := client.Route("games.turns.show", "game", &game)
	lockPath := client.Route("games.turns.lock.store", "game", &game)
	unlockPath := client.Route("games.turns.lock.destroy", "game", &game)
	stagesPath := client.Route("games.turns.stages.store", "game", &game)
	releasePath := client.Route("games.turns.release.store", "game", &game)

	// Authorization boundaries.
	client.Get(turnsPath).AssertRedirect("/login")
	client.ActingAs(&player).Get(turnsPath).AssertForbidden()
	client.ActingAs(&otherGM).Get(turnsPath).AssertForbidden()
	client.ActingAs(&player).Post(lockPath, nil).AssertForbidden()
	client.ActingAs(&player).Delete(unlockPath).AssertForbidden()
	client.ActingAs(&player).Post(stagesPath, nil).AssertForbidden()
	client.ActingAs(&player).Post(releasePath, nil).AssertForbidden()

	// Cannot lock Turn 0 before galaxy is committed.
	client.ActingAs(&gm).Post(lockPath, nil).AssertInvalid("turn")

	// Generate and commit galaxy.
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

	// Assign player to Species #1 so we can verify species lock behavior.
	speciesList, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		OrderBy("species_no").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	sp1 := speciesList[0]
	sp2 := speciesList[1]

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

	client.ActingAs(&gm).
		Post(client.Route("games.species.assignment.store", "game", &game, "species", &sp1), url.Values{
			"user_id": {strconv.FormatInt(player.ID, 10)},
			"x":       {strconv.Itoa(homeSystems[0].X)},
			"y":       {strconv.Itoa(homeSystems[0].Y)},
			"z":       {strconv.Itoa(homeSystems[0].Z)},
			"seed":    {"424242"},
		}).
		AssertRedirect(client.Route("games.species.index", "game", &game))

	// Player can edit species before Turn 0 is locked.
	speciesEditPath := client.Route("games.species.edit", "game", &game, "species", &sp1)
	speciesUpdatePath := client.Route("games.species.update", "game", &game, "species", &sp1)
	client.ActingAs(&player).Get(speciesEditPath).AssertOK()

	// Cannot run stages or release before locking Turn 0.
	client.ActingAs(&gm).Post(stagesPath, nil).AssertInvalid("turn")
	client.ActingAs(&gm).Post(releasePath, nil).AssertInvalid("turn")

	// Lock Turn 0.
	client.ActingAs(&gm).Post(lockPath, nil).AssertRedirect(turnsPath)

	client.AssertDatabaseHas("turn_runs", db.Values{
		"game_id":   game.ID,
		"turn_no":   0,
		"run_no":    1,
		"status":    string(models.TurnRunRunning),
		"is_active": true,
	})

	// Locking again fails while Turn 0 is already locked.
	client.ActingAs(&gm).Post(lockPath, nil).AssertInvalid("turn")

	// Player species editing and GM species assignment are locked while Turn 0 is locked.
	client.ActingAs(&player).Get(speciesEditPath).AssertForbidden()
	client.ActingAs(&player).Patch(speciesUpdatePath, url.Values{
		"name":           {"Blocked Species"},
		"govt_name":      {"Blocked Council"},
		"govt_type":      {"Republic"},
		"homeworld_name": {"Blocked Prime"},
		"ml":             {"3"},
		"gv":             {"4"},
		"ls":             {"4"},
		"bi":             {"4"},
	}).AssertForbidden()
	client.ActingAs(&gm).
		Post(client.Route("games.species.assignment.preview", "game", &game, "species", &sp2), url.Values{
			"user_id":        {strconv.FormatInt(player.ID, 10)},
			"selection_mode": {"random"},
		}).
		AssertInvalid("species")

	// Unlock Turn 0 and confirm player can edit species again.
	client.ActingAs(&gm).Delete(unlockPath).AssertRedirect(turnsPath)
	client.AssertDatabaseHas("turn_runs", db.Values{
		"game_id":   game.ID,
		"turn_no":   0,
		"run_no":    1,
		"status":    string(models.TurnRunCancelled),
		"is_active": false,
	})
	client.ActingAs(&player).Get(speciesEditPath).AssertOK()

	// Re-lock Turn 0 -> creates run #2.
	client.ActingAs(&gm).Post(lockPath, nil).AssertRedirect(turnsPath)
	client.AssertDatabaseHas("turn_runs", db.Values{
		"game_id":   game.ID,
		"turn_no":   0,
		"run_no":    2,
		"status":    string(models.TurnRunRunning),
		"is_active": true,
	})

	// Step through all 12 stages in exact order.
	expectedStages := []string{
		"corrections",
		"default_orders",
		"locations",
		"combat",
		"pre_departure",
		"jumps",
		"production",
		"post_arrival",
		"strike_locations",
		"strikes",
		"housekeeping",
		"reports",
	}
	for i, stageKey := range expectedStages {
		// Cannot approve & release before all stages complete.
		client.ActingAs(&gm).Post(releasePath, nil).AssertInvalid("turn")

		client.ActingAs(&gm).Post(stagesPath, nil).AssertRedirect(turnsPath)

		client.AssertDatabaseHas("turn_run_steps", db.Values{
			"game_id": game.ID,
			"turn_no": 0,
			"run_no":  2,
			"seq":     i + 1,
			"name":    stageKey,
		})
	}

	// After the last stage, the run is marked ready and advancing again is rejected.
	client.AssertDatabaseHas("turn_runs", db.Values{
		"game_id": game.ID,
		"turn_no": 0,
		"run_no":  2,
		"status":  string(models.TurnRunReady),
	})
	client.ActingAs(&gm).Post(stagesPath, nil).AssertInvalid("turn")

	// Approve & release Turn 1.
	client.ActingAs(&gm).Post(releasePath, nil).AssertRedirect(turnsPath)

	reloadedGame, err := model.Find[models.Game](client.Context(), game.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reloadedGame.IsLaunched() {
		t.Fatal("expected game.LaunchedAt to be set after releasing Turn 1")
	}

	turnZero, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 0).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if turnZero.ReleasedAt == nil {
		t.Fatal("expected turn 0 to have released_at set")
	}

	turnOne, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", 1).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if turnOne.ReleasedAt != nil {
		t.Fatal("expected turn 1 to be open (released_at nil)")
	}

	// Turn 0 species editing remains locked after launch.
	client.ActingAs(&player).Get(speciesEditPath).AssertForbidden()

	// GM can render the turns page cleanly on Turn 1 and process Turn 1 -> Turn 2.
	client.ActingAs(&gm).Get(turnsPath).AssertOK().AssertInertia("Games/Turns")
	// Run all stages runs whatever is left of the run in one request.
	runAllPath := client.Route("games.turns.stages.all.store", "game", &game)
	client.ActingAs(&gm).Post(runAllPath, nil).AssertInvalid("turn")
	client.ActingAs(&gm).Post(lockPath, nil).AssertRedirect(turnsPath)
	client.ActingAs(&player).Post(runAllPath, nil).AssertForbidden()
	client.ActingAs(&gm).Post(stagesPath, nil).AssertRedirect(turnsPath)
	client.ActingAs(&gm).Post(runAllPath, nil).AssertRedirect(turnsPath)
	for i, stageKey := range expectedStages {
		client.AssertDatabaseHas("turn_run_steps", db.Values{
			"game_id": game.ID,
			"turn_no": 1,
			"run_no":  1,
			"seq":     i + 1,
			"name":    stageKey,
		})
	}
	client.AssertDatabaseHas("turn_runs", db.Values{
		"game_id": game.ID,
		"turn_no": 1,
		"run_no":  1,
		"status":  string(models.TurnRunReady),
	})
	client.ActingAs(&gm).Post(runAllPath, nil).AssertInvalid("turn")
	client.ActingAs(&gm).Post(releasePath, nil).AssertRedirect(turnsPath)

	client.AssertDatabaseHas("turns", db.Values{
		"game_id": game.ID,
		"turn_no": 2,
	})
}
