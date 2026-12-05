package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addEngineConfigToGamesTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.String("seed").Nullable()
		table.Integer("species_capacity").Default(20)
		table.Integer("galaxy_radius").Default(30)
		table.Integer("star_count").Default(240)
		table.String("turn_schedule").Nullable()
		table.Timestamp("launched_at").Nullable()
		table.SoftDeletes()
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX games_active_name_unique
		ON games(name COLLATE NOCASE)
		WHERE deleted_at IS NULL
	`)

	return err
}
