package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanImpersonateNonAdminAndStop(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User.State(factories.Player))

	client.ActingAs(&admin).
		Post(client.Route("admin.users.impersonate", "user", &player), nil).
		AssertRedirect("/dashboard")

	// While impersonating a player, admin routes are forbidden.
	client.Get("/admin/users").AssertForbidden()

	// Stopping impersonation restores the admin session.
	client.Delete("/impersonation").AssertRedirect("/admin/users")
	client.Get("/admin/users").AssertOK().AssertInertia("Admin/Users/Index")
}

func TestAdminCannotImpersonateAnotherAdminOrSelf(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	otherAdmin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).
		Post(client.Route("admin.users.impersonate", "user", &otherAdmin), nil).
		AssertForbidden()

	client.ActingAs(&admin).
		Post(client.Route("admin.users.impersonate", "user", &admin), nil).
		AssertForbidden()
}

func TestNonAdminCannotImpersonateOrManageUsers(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	player := client.Create(factories.User.State(factories.Player))

	client.ActingAs(&gm).Get("/admin/users").AssertForbidden()
	client.ActingAs(&gm).
		Post(client.Route("admin.users.impersonate", "user", &player), nil).
		AssertForbidden()
	client.ActingAs(&gm).
		Patch(client.Route("admin.users.update", "user", &player), url.Values{"role": {string(models.RoleAdmin)}}).
		AssertForbidden()
}

func TestAdminCanUpdateAnotherUsersRoleButNotOwn(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User.State(factories.Player))

	client.ActingAs(&admin).
		Patch(client.Route("admin.users.update", "user", &player), url.Values{
			"role": {string(models.RoleGameMaster)},
		}).
		AssertRedirect("/admin/users")

	client.AssertDatabaseHas("users", db.Values{
		"id":   player.ID,
		"role": models.RoleGameMaster,
	})

	client.ActingAs(&admin).
		Patch(client.Route("admin.users.update", "user", &admin), url.Values{
			"role": {string(models.RolePlayer)},
		}).
		AssertForbidden()
}
