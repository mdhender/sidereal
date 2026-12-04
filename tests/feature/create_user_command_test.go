package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

func TestCreateUserCommandCreatesUsersByRole(t *testing.T) {
	testsCases := []struct {
		name         string
		roleFlag     string
		expectedRole models.Role
		outputLabel  string
	}{
		{name: "player", roleFlag: "player", expectedRole: models.RolePlayer, outputLabel: "player"},
		{name: "game_master", roleFlag: "game_master", expectedRole: models.RoleGameMaster, outputLabel: "game master"},
		{name: "gamemaster alias", roleFlag: "gamemaster", expectedRole: models.RoleGameMaster, outputLabel: "game master"},
		{name: "admin", roleFlag: "admin", expectedRole: models.RoleAdmin, outputLabel: "administrator"},
	}

	for _, tc := range testsCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			email := "user@example.com"

			client.CommandArgs([]string{
				"user:create",
				"--name", "Ada Lovelace",
				"--email", email,
				"--password", "super-secret-password",
				"--role", tc.roleFlag,
			}).
				AssertSuccessful().
				AssertErrorOutputContains("Created " + tc.outputLabel + " Ada Lovelace (" + email + ").")

			client.AssertDatabaseHas("users", db.Values{
				"name":  "Ada Lovelace",
				"email": email,
				"role":  string(tc.expectedRole),
			})
		})
	}
}

func TestCreateUserCommandPromptsInteractively(t *testing.T) {
	client := tests.New(t)

	client.Command("user:create",
		laraveltest.Answer("Name", "Grace Hopper"),
		laraveltest.Answer("Email", "GRACE@example.com"),
		laraveltest.Answer("Role", "game_master"),
		laraveltest.Answer("Password", "super-secret-password"),
	).
		AssertSuccessful().
		AssertErrorOutputContains("Created game master Grace Hopper (grace@example.com).")

	client.AssertDatabaseHas("users", db.Values{
		"name":  "Grace Hopper",
		"email": "grace@example.com",
		"role":  string(models.RoleGameMaster),
	})
}

func TestCreateUserCommandRejectsInvalidRole(t *testing.T) {
	client := tests.New(t)

	client.CommandArgs([]string{
		"user:create",
		"--name", "Ada Lovelace",
		"--email", "ada@example.com",
		"--password", "super-secret-password",
		"--role", "emperor",
	}).
		AssertExitCode(1).
		AssertErrorOutputContains("role:")

	client.AssertDatabaseMissing("users", db.Values{
		"email": "ada@example.com",
	})
}
