package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createTurnsAndSpeciesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "turns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Integer("turn_no")
		table.String("seed").Nullable()
		table.Timestamp("order_deadline_at").Nullable()
		table.Timestamp("released_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "turn_no")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX turns_open_unique
		ON turns(game_id)
		WHERE released_at IS NULL
	`); err != nil {
		return err
	}

	if err := schema.Create(ctx, "species", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Integer("species_no").Nullable()
		table.Timestamps()

		table.Unique("game_id", "id")
		table.Unique("game_id", "species_no")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX species_game_user_unique
		ON species(game_id, user_id)
		WHERE user_id IS NOT NULL
	`)

	return err
}
