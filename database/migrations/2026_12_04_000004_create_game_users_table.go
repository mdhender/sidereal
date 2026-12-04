package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "game_users", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role").Default("player")
		table.Timestamps()

		table.Unique("game_id", "user_id")
	})
}
