package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSpeciesRadiusToGamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.Integer("species_radius").Default(6)
	})
}
