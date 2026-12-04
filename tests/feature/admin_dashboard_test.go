package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestIsRedirectedFromAdminDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin").AssertRedirect("/login")
}

func TestNonAdminCannotViewAdminDashboard(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	player := client.Create(factories.User)

	client.ActingAs(&gm).Get("/admin").AssertForbidden()
	client.ActingAs(&player).Get("/admin").AssertForbidden()
}

func TestAdminDashboardShowsLiveStats(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	client.Create(factories.User.State(factories.GameMaster))
	client.Create(factories.User)

	now := date.Now(client.Context())

	// One pending invitation, one accepted, and one expired.
	client.Create(factories.Invitation, func(i *models.Invitation) {
		i.InvitedBy = admin.ID
		i.ExpiresAt = now.Add(24 * time.Hour)
	})
	acceptedAt := now.Add(-time.Hour)
	client.Create(factories.Invitation, func(i *models.Invitation) {
		i.InvitedBy = admin.ID
		i.AcceptedAt = &acceptedAt
		i.ExpiresAt = now.Add(24 * time.Hour)
	})
	expired := client.Create(factories.Invitation, func(i *models.Invitation) {
		i.InvitedBy = admin.ID
		i.ExpiresAt = now.Add(-time.Hour)
	})
	_ = expired

	// Two active games and one archived game.
	client.Create(factories.Game, func(g *models.Game) {
		g.CreatedBy = admin.ID
		g.Status = models.GameActive
	})
	client.Create(factories.Game, func(g *models.Game) {
		g.CreatedBy = admin.ID
		g.Status = models.GameActive
	})
	archived := client.Create(factories.Game, func(g *models.Game) {
		g.CreatedBy = admin.ID
		g.Status = models.GameArchived
	})
	if err := model.Save(client.Context(), &archived); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Get("/admin").
		AssertOK().
		AssertInertia("Admin/Show").
		AssertProp("stats.accounts", 3).
		AssertProp("stats.pending_invitations", 1).
		AssertProp("stats.games", 3).
		AssertProp("stats.active_games", 2).
		AssertProp("stats.queued_jobs", 0).
		AssertProp("stats.failed_jobs", 0)
}
