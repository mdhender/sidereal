package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGameMasterCanReviewEditRegenerateAndLockHomeTemplates(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	player := client.Create(factories.User.State(factories.Player))
	game := createGameWithMaster(t, client, gm)

	membership := models.GameUser{GameID: game.ID, UserID: player.ID, Role: models.GameRolePlayer}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	templatesPath := client.Route("games.galaxy.templates.index", "game", &game)

	// Generate a preview galaxy first (creates 3..9 planet home templates).
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"20"},
			"star_count":       {"90"},
			"species_capacity": {"15"},
			"species_radius":   {"6"},
		}).
		AssertRedirect(client.Route("games.galaxy.show", "game", &game))

	// Unauthenticated user redirects to login; players get 403.
	client.Get(templatesPath).AssertRedirect("/login")
	client.ActingAs(&player).Get(templatesPath).AssertForbidden()

	// GM can view the templates screen before commit.
	client.ActingAs(&gm).
		Get(templatesPath).
		AssertOK().
		AssertInertia("Games/GalaxyTemplates").
		AssertProp("canEdit", true)

	// Invalid gas sum is rejected.
	updatePath := client.Route("games.galaxy.templates.update", "game", &game, "numPlanets", 5, "orbit", 2)
	client.ActingAs(&gm).
		PatchJSON(updatePath, map[string]any{
			"temperature_class": 11,
			"pressure_class":    9,
			"diameter":          12,
			"gravity":           105,
			"mining_difficulty": 215,
			"econ_efficiency":   100,
			"is_home":           true,
			"gases": []map[string]any{
				{"gas": 5, "percent": 60},
				{"gas": 7, "percent": 20},
			},
		}).
		AssertUnprocessable()

	// Home planet without oxygen is rejected.
	client.ActingAs(&gm).
		PatchJSON(updatePath, map[string]any{
			"temperature_class": 11,
			"pressure_class":    9,
			"diameter":          12,
			"gravity":           105,
			"mining_difficulty": 215,
			"econ_efficiency":   100,
			"is_home":           true,
			"gases": []map[string]any{
				{"gas": 5, "percent": 100},
			},
		}).
		AssertUnprocessable()

	// Valid update persists planet fields, home flag, and gases.
	client.ActingAs(&gm).
		PatchJSON(updatePath, map[string]any{
			"temperature_class": 11,
			"pressure_class":    9,
			"diameter":          12,
			"gravity":           105,
			"mining_difficulty": 215,
			"econ_efficiency":   100,
			"is_home":           true,
			"gases": []map[string]any{
				{"gas": 5, "percent": 75},
				{"gas": 7, "percent": 25},
			},
		}).
		AssertRedirect(templatesPath)

	client.AssertDatabaseHas("world_template_planets", db.Values{
		"game_id":           game.ID,
		"num_planets":       5,
		"orbit":             2,
		"temperature_class": 11,
		"pressure_class":    9,
		"diameter":          12,
		"gravity":           105,
		"mining_difficulty": 215,
		"special":           1,
	})
	client.AssertDatabaseHas("world_template_planet_gases", db.Values{
		"game_id":     game.ID,
		"num_planets": 5,
		"orbit":       2,
		"slot":        1,
		"gas":         5,
		"percent":     75,
	})
	client.AssertDatabaseHas("world_template_planet_gases", db.Values{
		"game_id":     game.ID,
		"num_planets": 5,
		"orbit":       2,
		"slot":        2,
		"gas":         7,
		"percent":     25,
	})

	// Removing oxygen from an already-marked home planet is also rejected even when is_home is omitted/false.
	client.ActingAs(&gm).
		PatchJSON(updatePath, map[string]any{
			"temperature_class": 11,
			"pressure_class":    9,
			"diameter":          12,
			"gravity":           105,
			"mining_difficulty": 215,
			"econ_efficiency":   100,
			"is_home":           false,
			"gases": []map[string]any{
				{"gas": 5, "percent": 100},
			},
		}).
		AssertUnprocessable()

	// GM can regenerate a single template before commit.
	regenPath := client.Route("games.galaxy.templates.regenerate", "game", &game, "numPlanets", 5)
	client.ActingAs(&gm).
		Post(regenPath, url.Values{"seed": {"444444"}}).
		AssertRedirect(templatesPath)

	// Commit the galaxy.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.commit", "game", &game), nil).
		AssertRedirect(client.Route("games.galaxy.show", "game", &game))

	// After commit, GM can still review templates (read-only), but edits and regenerations are rejected.
	client.ActingAs(&gm).
		Get(templatesPath).
		AssertOK().
		AssertInertia("Games/GalaxyTemplates").
		AssertProp("canEdit", false)

	client.ActingAs(&gm).
		PatchJSON(updatePath, map[string]any{
			"temperature_class": 10,
			"pressure_class":    10,
			"diameter":          12,
			"gravity":           100,
			"mining_difficulty": 220,
			"econ_efficiency":   100,
			"is_home":           false,
			"gases":             []map[string]any{{"gas": 5, "percent": 100}},
		}).
		AssertUnprocessable()

	client.ActingAs(&gm).
		Post(regenPath, url.Values{"seed": {"555555"}}).
		AssertInvalid("template")
}
