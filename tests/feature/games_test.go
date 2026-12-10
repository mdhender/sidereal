package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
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
	membersPath := client.Route("games.users.index", "game", &game)
	client.ActingAs(&gm).
		Post(client.Route("games.users.store", "game", &game), url.Values{
			"user_id": {fmt.Sprint(player.ID)},
			"role":    {string(models.GameRolePlayer)},
		}).
		AssertRedirect(membersPath)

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
		AssertRedirect(membersPath)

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

func TestPlayerSeesGameMasterContactInfoButNotFellowPlayers(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster), func(u *models.User) {
		u.Name = "Gamemaster Ada"
		u.Email = "ada-gm@example.com"
	})
	player1 := client.Create(factories.User.State(factories.Player), func(u *models.User) {
		u.Name = "Player One Secret"
		u.Email = "p1-secret@example.com"
	})
	player2 := client.Create(factories.User.State(factories.Player), func(u *models.User) {
		u.Name = "Player Two Secret"
		u.Email = "p2-secret@example.com"
	})

	game := createGameWithMaster(t, client, gm)
	for _, u := range []models.User{player1, player2} {
		membership := models.GameUser{GameID: game.ID, UserID: u.ID, Role: models.GameRolePlayer}
		if err := model.Create(client.Context(), &membership); err != nil {
			t.Fatal(err)
		}
	}

	membersPath := client.Route("games.users.index", "game", &game)

	// Before species assignment: player1 sees GM's real name/email, but player2 is Unknown Species / Unknown Email.
	res := client.ActingAs(&player1).Get(membersPath).AssertOK().AssertInertia("Games/Members")
	body := res.Body
	if !strings.Contains(body, "Gamemaster Ada") || !strings.Contains(body, "ada-gm@example.com") {
		t.Fatal("expected player to see GM name and email")
	}
	if strings.Contains(body, "Player Two Secret") || strings.Contains(body, "p2-secret@example.com") {
		t.Fatal("fellow player's real name or email leaked to player")
	}
	if !strings.Contains(body, "Unknown Species") || !strings.Contains(body, "Unknown Email") {
		t.Fatal("expected unassigned fellow player to appear as Unknown Species / Unknown Email")
	}

	// GM still sees everyone's real name and email.
	gmBody := client.ActingAs(&gm).Get(membersPath).AssertOK().Body
	if !strings.Contains(gmBody, "Player Two Secret") || !strings.Contains(gmBody, "p2-secret@example.com") {
		t.Fatal("expected GM to see fellow player's real name and email")
	}

	// Generate & commit galaxy, assign player2 to a species, and have player2 rename it.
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

	sp, err := model.Query[models.Species]().WhereEq("game_id", game.ID).OrderBy("species_no").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	homeSys, err := db.Table("world_systems").
		WhereEq("game_id", game.ID).
		WhereEq("home_system", 1).
		First[models.WorldSystem](client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&gm).
		Post(client.Route("games.species.assignment.store", "game", &game, "species", &sp), url.Values{
			"user_id": {strconv.FormatInt(player2.ID, 10)},
			"x":       {strconv.Itoa(homeSys.X)},
			"y":       {strconv.Itoa(homeSys.Y)},
			"z":       {strconv.Itoa(homeSys.Z)},
			"seed":    {"424242"},
		}).
		AssertRedirect(client.Route("games.species.index", "game", &game))

	client.ActingAs(&player2).
		Patch(client.Route("games.species.update", "game", &game, "species", &sp), url.Values{
			"name":           {"Vega Consortium"},
			"govt_name":      {"Vega Senate"},
			"govt_type":      {"Oligarchy"},
			"homeworld_name": {"Vega Prime"},
			"ml":             {"3"},
			"gv":             {"4"},
			"ls":             {"4"},
			"bi":             {"4"},
		}).
		AssertRedirect(client.Route("games.species.edit", "game", &game, "species", &sp))

	// Now player1 sees player2's species name ("Vega Consortium") and still "Unknown Email" (no real name/email).
	afterBody := client.ActingAs(&player1).Get(membersPath).AssertOK().Body
	if !strings.Contains(afterBody, "Vega Consortium") || !strings.Contains(afterBody, "Unknown Email") {
		t.Fatal("expected player1 to see fellow player's species name and Unknown Email")
	}
	if strings.Contains(afterBody, "Player Two Secret") || strings.Contains(afterBody, "p2-secret@example.com") {
		t.Fatal("fellow player's real name or email leaked after species assignment")
	}
}
