package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createTurnRunsAndCorrectionsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "turn_runs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.Integer("run_no")
		table.ForeignID("started_by").Nullable().References("users").NullOnDelete()
		table.String("seed")
		table.String("engine_version")
		table.String("stop_after_stage").Nullable()
		table.String("status").Default("running")
		table.Boolean("is_active").Default(true)
		table.Timestamp("started_at")
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "turn_no", "run_no")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX turn_runs_running_unique
		ON turn_runs(game_id)
		WHERE ended_at IS NULL
	`); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX turn_runs_active_unique
		ON turn_runs(game_id, turn_no)
		WHERE is_active = 1
	`); err != nil {
		return err
	}

	if err := schema.Create(ctx, "turn_run_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.Integer("run_no")
		table.ForeignID("species_id")
		table.ForeignID("order_revision_id").Nullable().Constrained().CascadeOnDelete()
		table.Text("default_body").Nullable()
		table.Timestamps()

		table.Unique("game_id", "turn_no", "run_no", "species_id")
		table.Foreign("game_id", "turn_no", "run_no").References("turn_runs", "game_id", "turn_no", "run_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "turn_run_steps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.Integer("run_no")
		table.Integer("seq")
		table.String("name")
		table.Text("output")
		table.Text("error").Nullable()
		table.Timestamp("started_at")
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "turn_no", "run_no", "seq")
		table.Foreign("game_id", "turn_no", "run_no").References("turn_runs", "game_id", "turn_no", "run_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "turn_corrections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.ForeignID("species_id")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.String("field")
		table.String("value")
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("game_id", "turn_no")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
	})
}
