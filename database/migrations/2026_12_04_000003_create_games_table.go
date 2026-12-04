package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGamesTable(ctx context.Context) error {
	return schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description").Nullable()
		table.String("status").Default("active").Index()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	})
}
