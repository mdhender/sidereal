package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGalaxyCommittedAtToGamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.Timestamp("galaxy_committed_at").Nullable()
	})
}
