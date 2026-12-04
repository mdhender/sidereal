package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/games").AssertRedirect("/login")
	client.Get("/admin/users").AssertRedirect("/login")
}

func TestUsersCanLogInAndLogOut(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "player@example.com"
		u.Password = hashed
	})

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")

	client.Post("/login", url.Values{
		"email":    {"PLAYER@example.com"},
		"password": {"secret-password"},
	}).AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")

	_ = user
}

func TestInvalidLoginReturnsValidationError(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) {
		u.Email = "player@example.com"
	})

	client.Post("/login", url.Values{
		"email":    {"player@example.com"},
		"password": {"wrong-password"},
	}).AssertInvalid("email")
}

func TestCreateAdminCommandCreatesAdministrator(t *testing.T) {
	client := tests.New(t)

	client.Command(`user:create-admin --name="Alice Admin" --email=alice@example.com --password=supersecret`).
		AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{
		"name":  "Alice Admin",
		"email": "alice@example.com",
		"role":  models.RoleAdmin,
	})
}
