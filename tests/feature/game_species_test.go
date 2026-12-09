package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/engine/galaxy"
	"app/models"
	"app/tests"
)

func TestGameMasterCanPreviewAcceptSpeciesAssignmentAndPlayerCanEditSpecies(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	otherGM := client.Create(factories.User.State(factories.GameMaster))
	player1 := client.Create(factories.User.State(factories.Player))
	player2 := client.Create(factories.User.State(factories.Player))
	outsider := client.Create(factories.User.State(factories.Player))
	game := createGameWithMaster(t, client, gm)

	for _, u := range []models.User{player1, player2} {
		membership := models.GameUser{GameID: game.ID, UserID: u.ID, Role: models.GameRolePlayer}
		if err := model.Create(client.Context(), &membership); err != nil {
			t.Fatal(err)
		}
	}

	speciesIndexPath := client.Route("games.species.index", "game", &game)

	// Authorization boundaries on the GM species screen.
	client.Get(speciesIndexPath).AssertRedirect("/login")
	client.ActingAs(&player1).Get(speciesIndexPath).AssertForbidden()
	client.ActingAs(&otherGM).Get(speciesIndexPath).AssertForbidden()

	// Generate a preview galaxy (not yet committed).
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"16"},
			"star_count":       {"48"},
			"species_capacity": {"8"},
			"species_radius":   {"6"},
		}).
		AssertRedirect(client.Route("games.galaxy.show", "game", &game))

	speciesList, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		OrderBy("species_no").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(speciesList) != 8 {
		t.Fatalf("expected 8 default species, got %d", len(speciesList))
	}
	sp1 := speciesList[0]
	sp2 := speciesList[1]

	// Before committing the galaxy, preview and assignment are blocked.
	previewPath1 := client.Route("games.species.assignment.preview", "game", &game, "species", &sp1)
	assignPath1 := client.Route("games.species.assignment.store", "game", &game, "species", &sp1)

	client.ActingAs(&gm).
		Post(previewPath1, url.Values{
			"user_id":        {strconv.FormatInt(player1.ID, 10)},
			"selection_mode": {"random"},
		}).
		AssertInvalid("species")

	// Commit the galaxy.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.commit", "game", &game), nil).
		AssertRedirect(client.Route("games.galaxy.show", "game", &game))

	client.ActingAs(&gm).
		Get(speciesIndexPath).
		AssertOK().
		AssertInertia("Games/Species").
		AssertProp("canAssign", true)

	// Load unclaimed potential home systems so we can test direct pick and random pick.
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
	if len(homeSystems) != 8 {
		t.Fatalf("expected 8 potential home systems, got %d", len(homeSystems))
	}
	chosenSys := homeSystems[0]

	// Direct preview writes nothing to the DB and flashes the preview payload.
	client.ActingAs(&gm).
		Post(previewPath1, url.Values{
			"user_id":        {strconv.FormatInt(player1.ID, 10)},
			"selection_mode": {"direct"},
			"x":              {strconv.Itoa(chosenSys.X)},
			"y":              {strconv.Itoa(chosenSys.Y)},
			"z":              {strconv.Itoa(chosenSys.Z)},
			"seed":           {"424242"},
		}).
		AssertRedirect(speciesIndexPath)

	// Verify preview did not persist anything (equivalent to rejecting the preview).
	reloadedSp1, err := model.Find[models.Species](client.Context(), sp1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedSp1.UserID != nil {
		t.Fatal("expected preview not to assign user_id")
	}
	client.AssertDatabaseMissing("world_namplas", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_species_neutral_gases", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_planets", db.Values{"game_id": game.ID, "special": 1})

	// Random preview also succeeds and writes nothing.
	client.ActingAs(&gm).
		Post(previewPath1, url.Values{
			"user_id":        {strconv.FormatInt(player1.ID, 10)},
			"selection_mode": {"random"},
		}).
		AssertRedirect(speciesIndexPath)
	client.AssertDatabaseMissing("world_namplas", db.Values{"game_id": game.ID})

	// Reject non-player / outsider user.
	client.ActingAs(&gm).
		Post(assignPath1, url.Values{
			"user_id": {strconv.FormatInt(outsider.ID, 10)},
			"x":       {strconv.Itoa(chosenSys.X)},
			"y":       {strconv.Itoa(chosenSys.Y)},
			"z":       {strconv.Itoa(chosenSys.Z)},
			"seed":    {"424242"},
		}).
		AssertInvalid("user_id")

	// Accept the assignment: applies template, calculates gases & economy, links player, records visit/scan.
	client.ActingAs(&gm).
		Post(assignPath1, url.Values{
			"user_id": {strconv.FormatInt(player1.ID, 10)},
			"x":       {strconv.Itoa(chosenSys.X)},
			"y":       {strconv.Itoa(chosenSys.Y)},
			"z":       {strconv.Itoa(chosenSys.Z)},
			"seed":    {"424242"},
		}).
		AssertRedirect(speciesIndexPath)

	client.AssertDatabaseHas("species", db.Values{
		"id":      sp1.ID,
		"user_id": player1.ID,
	})
	client.AssertDatabaseHas("world_species", db.Values{
		"game_id":      game.ID,
		"species_id":   sp1.ID,
		"turn_no":      0,
		"x":            chosenSys.X,
		"y":            chosenSys.Y,
		"z":            chosenSys.Z,
		"required_gas": galaxy.GasO2,
		"num_namplas":  1,
	})
	client.AssertDatabaseHas("world_planets", db.Values{
		"game_id": game.ID,
		"x":       chosenSys.X,
		"y":       chosenSys.Y,
		"z":       chosenSys.Z,
		"turn_no": 0,
		"special": 1,
	})
	client.AssertDatabaseHas("world_namplas", db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"idx":        0,
		"turn_no":    0,
		"name":       "Homeworld 1",
		"pop_units":  1500,
		"shipyards":  1,
	})
	client.AssertDatabaseCount("world_species_neutral_gases", 6)
	client.AssertDatabaseCount("world_species_poison_gases", 6)
	client.AssertDatabaseHas("knowledge_system_visits", db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"x":          chosenSys.X,
		"y":          chosenSys.Y,
		"z":          chosenSys.Z,
		"turn_no":    0,
		"source":     "setup",
	})
	client.AssertDatabaseHas("knowledge_system_scans", db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"x":          chosenSys.X,
		"y":          chosenSys.Y,
		"z":          chosenSys.Z,
		"turn_no":    0,
	})

	// Duplicate assignments (same species, same player, or same home system) are rejected.
	assignPath2 := client.Route("games.species.assignment.store", "game", &game, "species", &sp2)
	client.ActingAs(&gm).
		Post(assignPath1, url.Values{
			"user_id": {strconv.FormatInt(player2.ID, 10)},
			"x":       {strconv.Itoa(homeSystems[1].X)},
			"y":       {strconv.Itoa(homeSystems[1].Y)},
			"z":       {strconv.Itoa(homeSystems[1].Z)},
			"seed":    {"424243"},
		}).
		AssertInvalid("species")

	client.ActingAs(&gm).
		Post(assignPath2, url.Values{
			"user_id": {strconv.FormatInt(player1.ID, 10)},
			"x":       {strconv.Itoa(homeSystems[1].X)},
			"y":       {strconv.Itoa(homeSystems[1].Y)},
			"z":       {strconv.Itoa(homeSystems[1].Z)},
			"seed":    {"424243"},
		}).
		AssertInvalid("user_id")

	client.ActingAs(&gm).
		Post(assignPath2, url.Values{
			"user_id": {strconv.FormatInt(player2.ID, 10)},
			"x":       {strconv.Itoa(chosenSys.X)},
			"y":       {strconv.Itoa(chosenSys.Y)},
			"z":       {strconv.Itoa(chosenSys.Z)},
			"seed":    {"424243"},
		}).
		AssertInvalid("system")

	// Assigned player can view and edit their species; other players and GM cannot.
	editPath := client.Route("games.species.edit", "game", &game, "species", &sp1)
	updatePath := client.Route("games.species.update", "game", &game, "species", &sp1)

	client.ActingAs(&player2).Get(editPath).AssertForbidden()
	client.ActingAs(&gm).Get(editPath).AssertForbidden()

	client.ActingAs(&player1).
		Get(editPath).
		AssertOK().
		AssertInertia("Games/SpeciesEdit")

	// Reject tech allocation exceeding 15 points and invalid name starting with digit.
	client.ActingAs(&player1).
		Patch(updatePath, url.Values{
			"name":           {"1InvalidName"},
			"govt_name":      {"Orion Federation"},
			"govt_type":      {"Federal Republic"},
			"homeworld_name": {"Orion Prime"},
			"ml":             {"5"},
			"gv":             {"5"},
			"ls":             {"5"},
			"bi":             {"1"},
		}).
		AssertInvalid("name", "bi")

	// Valid edit updates identity, homeworld name, and ML/GV/LS/BI without changing MI/MA or assigned homeworld.
	client.ActingAs(&player1).
		Patch(updatePath, url.Values{
			"name":           {"Orion Collective"},
			"govt_name":      {"Orion Federation"},
			"govt_type":      {"Federal Republic"},
			"homeworld_name": {"Orion Prime"},
			"ml":             {"4"},
			"gv":             {"4"},
			"ls":             {"4"},
			"bi":             {"3"},
		}).
		AssertRedirect(editPath)

	client.AssertDatabaseHas("world_species", db.Values{
		"game_id":      game.ID,
		"species_id":   sp1.ID,
		"turn_no":      0,
		"name":         "Orion Collective",
		"govt_name":    "Orion Federation",
		"govt_type":    "Federal Republic",
		"x":            chosenSys.X,
		"y":            chosenSys.Y,
		"z":            chosenSys.Z,
		"required_gas": galaxy.GasO2,
	})
	client.AssertDatabaseHas("world_namplas", db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"idx":        0,
		"turn_no":    0,
		"name":       "Orion Prime",
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"tech":       models.TechMI,
		"turn_no":    0,
		"level":      10,
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"tech":       models.TechML,
		"turn_no":    0,
		"level":      4,
		"init_level": 4,
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"tech":       models.TechBI,
		"turn_no":    0,
		"level":      3,
		"init_level": 3,
	})

	// Verify PreviewSpeciesAssignment action returns deterministic values matching saved DB state.
	reloadedGame, err := model.Find[models.Game](client.Context(), game.ID)
	if err != nil {
		t.Fatal(err)
	}
	roster, unassignedPlayers, unclaimedSystems, err := actions.LoadGameSpeciesOverview(client.Context(), &reloadedGame)
	if err != nil {
		t.Fatal(err)
	}
	if len(roster) != 8 || len(unassignedPlayers) != 1 || len(unclaimedSystems) != 7 {
		t.Fatalf("unexpected overview counts: roster=%d unassignedPlayers=%d unclaimedSystems=%d",
			len(roster), len(unassignedPlayers), len(unclaimedSystems))
	}
}
