package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGameMasterCanCreateManageAndPopulateAGame(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	player := client.Create(factories.User.State(factories.Player))

	res := client.ActingAs(&gm).
		Post("/games", url.Values{
			"name":        {"Starlight Campaign"},
			"description": {"A sci-fi campaign."},
		})

	game, err := model.Query[models.Game]().WhereEq("name", "Starlight Campaign").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	gamePath := fmt.Sprintf("/games/%d", game.ID)
	res.AssertRedirect(gamePath)

	// Creator is automatically added as a game_master of the game.
	client.AssertDatabaseHas("game_users", db.Values{
		"game_id": game.ID,
		"user_id": gm.ID,
		"role":    models.GameRoleMaster,
	})

	// GM can update the game.
	client.ActingAs(&gm).
		Patch(client.Route("games.update", "game", &game), url.Values{
			"name":        {"Starlight Revised"},
			"description": {"Updated description."},
			"status":      {string(models.GameArchived)},
		}).
		AssertRedirect(gamePath)

	client.AssertDatabaseHas("games", db.Values{
		"id":     game.ID,
		"name":   "Starlight Revised",
		"status": models.GameArchived,
	})

	// GM can add an existing player to the game.
	client.ActingAs(&gm).
		Post(client.Route("games.users.store", "game", &game), url.Values{
			"user_id": {fmt.Sprint(player.ID)},
			"role":    {string(models.GameRolePlayer)},
		}).
		AssertRedirect(gamePath)

	client.AssertDatabaseHas("game_users", db.Values{
		"game_id": game.ID,
		"user_id": player.ID,
		"role":    models.GameRolePlayer,
	})

	// Cannot remove the sole game master.
	client.ActingAs(&gm).
		Delete(client.Route("games.users.destroy", "game", &game, "user", &gm)).
		AssertInvalid("user_id")

	// Player can view the game, but cannot manage it or its users.
	client.ActingAs(&player).Get(client.Route("games.show", "game", &game)).AssertOK()
	client.ActingAs(&player).Get(client.Route("games.edit", "game", &game)).AssertForbidden()
	client.ActingAs(&player).Delete(client.Route("games.users.destroy", "game", &game, "user", &gm)).AssertForbidden()

	// GM can remove the player.
	client.ActingAs(&gm).
		Delete(client.Route("games.users.destroy", "game", &game, "user", &player)).
		AssertRedirect(gamePath)

	client.AssertDatabaseMissing("game_users", db.Values{
		"game_id": game.ID,
		"user_id": player.ID,
	})
}

func TestPlayerCannotCreateGamesAndNonMembersGetNotFound(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	otherGM := client.Create(factories.User.State(factories.GameMaster))
	player := client.Create(factories.User.State(factories.Player))
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&player).Get("/games/create").AssertForbidden()
	client.ActingAs(&player).Post("/games", url.Values{"name": {"Forbidden Game"}}).AssertForbidden()

	game := client.Create(factories.Game, func(g *models.Game) {
		g.CreatedBy = gm.ID
	})
	membership := models.GameUser{GameID: game.ID, UserID: gm.ID, Role: models.GameRoleMaster}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	// Non-members (including other GMs) get 404 when viewing and 403 when editing.
	client.ActingAs(&player).Get(client.Route("games.show", "game", &game)).AssertNotFound()
	client.ActingAs(&otherGM).Get(client.Route("games.show", "game", &game)).AssertNotFound()
	client.ActingAs(&otherGM).Get(client.Route("games.edit", "game", &game)).AssertForbidden()

	// Admins can view and manage any game.
	client.ActingAs(&admin).Get(client.Route("games.show", "game", &game)).AssertOK()
	client.ActingAs(&admin).Get(client.Route("games.edit", "game", &game)).AssertOK()
}
