package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGameMasterCanGeneratePreviewResetAndCommitGalaxy(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	game := createGameWithMaster(t, client, gm)

	galaxyPath := client.Route("games.galaxy.show", "game", &game)

	// GM can open the galaxy creation workflow page.
	client.ActingAs(&gm).
		Get(galaxyPath).
		AssertOK().
		AssertInertia("Games/Galaxy")

	// Committing fails before any galaxy has been generated.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.commit", "game", &game), nil).
		AssertInvalid("galaxy")

	// Seed 0 and out-of-range parameters are rejected.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"0"},
			"galaxy_radius":    {"3"},
			"star_count":       {"5"},
			"species_capacity": {"0"},
			"species_radius":   {"0"},
		}).
		AssertInvalid("seed", "galaxy_radius", "star_count", "species_capacity", "species_radius")

	// Species radius exceeding half the galaxy radius is rejected.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"20"},
			"star_count":       {"90"},
			"species_capacity": {"15"},
			"species_radius":   {"11"},
		}).
		AssertInvalid("species_radius")

	// Impossible home system placement reports an error on species_radius and writes nothing.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"20"},
			"star_count":       {"90"},
			"species_capacity": {"40"},
			"species_radius":   {"10"},
		}).
		AssertInvalid("species_radius")
	client.AssertDatabaseMissing("world_systems", db.Values{"game_id": game.ID})

	// Density checks reject overly crowded or overly sparse galaxies.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"6"},
			"star_count":       {"500"},
			"species_capacity": {"15"},
			"species_radius":   {"3"},
		}).
		AssertInvalid("star_count")

	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"50"},
			"star_count":       {"12"},
			"species_capacity": {"15"},
			"species_radius":   {"6"},
		}).
		AssertInvalid("star_count")

	// Submitting valid parameters runs the deterministic generator and populates Turn 0 world tables.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"20"},
			"star_count":       {"90"},
			"species_capacity": {"15"},
			"species_radius":   {"6"},
		}).
		AssertRedirect(galaxyPath)

	client.AssertDatabaseHas("games", db.Values{
		"id":               game.ID,
		"seed":             "197721",
		"galaxy_radius":    20,
		"star_count":       90,
		"species_capacity": 15,
		"species_radius":   6,
	})
	client.AssertDatabaseHas("turns", db.Values{
		"game_id": game.ID,
		"turn_no": 0,
	})
	client.AssertDatabaseHas("world_galaxies", db.Values{
		"game_id":       game.ID,
		"turn_no":       0,
		"num_species":   15,
		"d_num_species": 15,
		"radius":        20,
	})
	client.AssertDatabaseCount("world_systems", 90)

	homeSystemCount, err := db.Table("world_systems").
		WhereEq("game_id", game.ID).
		WhereEq("home_system", 1).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if homeSystemCount != 15 {
		t.Fatalf("expected 15 tagged home systems, got %d", homeSystemCount)
	}

	// Templates are not stamped onto home systems during galaxy generation.
	client.AssertDatabaseMissing("world_planets", db.Values{"game_id": game.ID, "special": 1})

	planetCount, err := db.Table("world_planets").WhereEq("game_id", game.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if planetCount < 90 {
		t.Fatalf("expected at least 90 planets, got %d", planetCount)
	}

	templatePlanetCount, err := db.Table("world_template_planets").WhereEq("game_id", game.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Sum of 3+4+5+6+7+8+9 = 42 template planets.
	if templatePlanetCount != 42 {
		t.Fatalf("expected 42 template planets (3..9), got %d", templatePlanetCount)
	}

	// Default species slots are created for species_capacity.
	client.AssertDatabaseCount("species", 15)
	client.AssertDatabaseCount("world_species", 15)
	client.AssertDatabaseCount("world_species_techs", 15*6)

	speciesList, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		OrderBy("species_no").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(speciesList) != 15 {
		t.Fatalf("expected 15 species, got %d", len(speciesList))
	}
	if speciesList[0].SpeciesNo == nil || *speciesList[0].SpeciesNo != 1 || speciesList[0].UserID != nil {
		t.Fatalf("unexpected first species: %+v", speciesList[0])
	}
	if speciesList[14].SpeciesNo == nil || *speciesList[14].SpeciesNo != 15 {
		t.Fatalf("unexpected last species: %+v", speciesList[14])
	}

	client.AssertDatabaseHas("world_species", db.Values{
		"game_id":    game.ID,
		"species_id": speciesList[0].ID,
		"turn_no":    0,
		"name":       "Species 1",
		"govt_name":  "Government 1",
		"govt_type":  "Republic",
		"pn":         0,
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": speciesList[0].ID,
		"tech":       models.TechMI,
		"turn_no":    0,
		"level":      models.DefaultStartingMI,
		"init_level": models.DefaultStartingMI,
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": speciesList[0].ID,
		"tech":       models.TechMA,
		"turn_no":    0,
		"level":      models.DefaultStartingMA,
		"init_level": models.DefaultStartingMA,
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": speciesList[0].ID,
		"tech":       models.TechML,
		"turn_no":    0,
		"level":      models.DefaultStartingML,
		"init_level": models.DefaultStartingML,
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": speciesList[0].ID,
		"tech":       models.TechGV,
		"turn_no":    0,
		"level":      models.DefaultStartingGV,
		"init_level": models.DefaultStartingGV,
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": speciesList[0].ID,
		"tech":       models.TechLS,
		"turn_no":    0,
		"level":      models.DefaultStartingLS,
		"init_level": models.DefaultStartingLS,
	})
	client.AssertDatabaseHas("world_species_techs", db.Values{
		"game_id":    game.ID,
		"species_id": speciesList[0].ID,
		"tech":       models.TechBI,
		"turn_no":    0,
		"level":      models.DefaultStartingBI,
		"init_level": models.DefaultStartingBI,
	})

	// Resetting clears all Turn 0 preview tables and resets the seed.
	client.ActingAs(&gm).
		Delete(client.Route("games.galaxy.destroy", "game", &game)).
		AssertRedirect(galaxyPath)

	client.AssertDatabaseMissing("species", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_species", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_species_techs", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_systems", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_planets", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_planet_gases", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_template_planets", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_template_planet_gases", db.Values{"game_id": game.ID})
	client.AssertDatabaseMissing("world_galaxies", db.Values{"game_id": game.ID})

	// Omitting stars and radius uses the engine's suggestion formula, then GM commits.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"987654"},
			"species_capacity": {"15"},
			"species_radius":   {"6"},
		}).
		AssertRedirect(galaxyPath)

	client.AssertDatabaseHas("games", db.Values{
		"id":            game.ID,
		"seed":          "987654",
		"galaxy_radius": 20,
		"star_count":    90,
	})
	client.AssertDatabaseCount("species", 15)
	client.AssertDatabaseCount("world_species", 15)
	client.AssertDatabaseCount("world_species_techs", 15*6)

	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.commit", "game", &game), nil).
		AssertRedirect(galaxyPath)

	updated, err := model.Find[models.Game](client.Context(), game.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.GalaxyCommittedAt == nil {
		t.Fatal("expected galaxy_committed_at to be set after commit")
	}

	// Once committed, regeneration, reset, and re-commit are rejected.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"111111"},
			"galaxy_radius":    {"20"},
			"star_count":       {"90"},
			"species_capacity": {"15"},
			"species_radius":   {"6"},
		}).
		AssertInvalid("seed")

	client.ActingAs(&gm).
		Delete(client.Route("games.galaxy.destroy", "game", &game)).
		AssertInvalid("seed")

	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.commit", "game", &game), nil).
		AssertInvalid("galaxy")
}

func TestGalaxyWorkflowAuthorizationBoundaries(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	otherGM := client.Create(factories.User.State(factories.GameMaster))
	player := client.Create(factories.User.State(factories.Player))
	admin := client.Create(factories.User.State(factories.Admin))

	game := createGameWithMaster(t, client, gm)
	playerMembership := models.GameUser{
		GameID: game.ID,
		UserID: player.ID,
		Role:   models.GameRolePlayer,
	}
	if err := model.Create(client.Context(), &playerMembership); err != nil {
		t.Fatal(err)
	}

	galaxyPath := client.Route("games.galaxy.show", "game", &game)
	commitPath := client.Route("games.galaxy.commit", "game", &game)

	// Unauthenticated user is redirected to login.
	client.Get(galaxyPath).AssertRedirect("/login")

	// Player in the game and unrelated GMs cannot view or mutate the galaxy workflow.
	client.ActingAs(&player).Get(galaxyPath).AssertForbidden()
	client.ActingAs(&player).Post(galaxyPath, url.Values{
		"seed":             {"123"},
		"galaxy_radius":    {"20"},
		"star_count":       {"90"},
		"species_capacity": {"15"},
		"species_radius":   {"6"},
	}).AssertForbidden()
	client.ActingAs(&player).Post(commitPath, nil).AssertForbidden()
	client.ActingAs(&player).Delete(galaxyPath).AssertForbidden()

	client.ActingAs(&otherGM).Get(galaxyPath).AssertForbidden()

	// Admins can access the galaxy workflow for any game.
	client.ActingAs(&admin).Get(galaxyPath).AssertOK().AssertInertia("Games/Galaxy")
}

func createGameWithMaster(t *testing.T, client *laraveltest.Client, gm models.User) models.Game {
	t.Helper()

	game := client.Create(factories.Game, func(g *models.Game) {
		g.CreatedBy = gm.ID
	})
	membership := models.GameUser{
		GameID: game.ID,
		UserID: gm.ID,
		Role:   models.GameRoleMaster,
	}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	return game
}
