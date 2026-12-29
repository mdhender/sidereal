package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Migrations 000006, 000008, and 000009 were edited after some databases had
// already run them. This brings those databases up to date and does nothing on
// databases that ran the edited versions.
func repairSchemaFromEditedMigrations(ctx context.Context) error {
	hasSeed, err := schema.HasColumn(ctx, "turns", "seed")
	if err != nil {
		return err
	}
	if !hasSeed {
		if err := schema.Alter(ctx, "turns", func(table *schema.Blueprint) {
			table.String("seed").Nullable()
		}); err != nil {
			return err
		}
	}

	hasDefaultBody, err := schema.HasColumn(ctx, "turn_run_orders", "default_body")
	if err != nil {
		return err
	}
	if !hasDefaultBody {
		if err := schema.Alter(ctx, "turn_run_orders", func(table *schema.Blueprint) {
			table.ForeignID("order_revision_id").Nullable().Change()
			table.Text("default_body").Nullable()
		}); err != nil {
			return err
		}
	}

	hasLogs, err := schema.HasTable(ctx, "world_species_logs")
	if err != nil {
		return err
	}
	if !hasLogs {
		if err := schema.Create(ctx, "world_species_logs", func(table *schema.Blueprint) {
			table.ForeignID("game_id")
			table.ForeignID("species_id")
			table.Integer("turn_no")
			table.Text("text")

			table.Primary("game_id", "species_id", "turn_no")
			table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
			table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		}); err != nil {
			return err
		}
	}

	hasReports, err := schema.HasTable(ctx, "world_reports")
	if err != nil || hasReports {
		return err
	}
	return schema.Create(ctx, "world_reports", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.ForeignID("species_id")
		table.Text("body")

		table.Primary("game_id", "turn_no", "species_id")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
	})
}
