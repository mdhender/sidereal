package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTables(ctx context.Context) error {
	if err := schema.Create(ctx, "order_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.ForeignID("species_id")
		table.Integer("revision_no")
		table.String("source").Default("player")
		table.ForeignID("submitted_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("submitted_at").Nullable()
		table.Timestamp("withdrawn_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "turn_no", "species_id", "revision_no")
		table.Index("game_id", "turn_no", "species_id")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_revision_id").Constrained().CascadeOnDelete()
		table.String("phase")
		table.Integer("seq")
		table.String("kind")
		table.Timestamps()

		table.Unique("order_revision_id", "phase", "seq")
		table.Index("order_revision_id", "phase", "seq")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_combats", func(table *schema.Blueprint) {
		table.ForeignID("order_id").Primary().Constrained().CascadeOnDelete()
		table.Integer("battle_x")
		table.Integer("battle_y")
		table.Integer("battle_z")
		table.Integer("haven_x").Nullable()
		table.Integer("haven_y").Nullable()
		table.Integer("haven_z").Nullable()
		table.Integer("engage_option").Nullable()
		table.Integer("pn").Nullable()
		table.Integer("target").Nullable()
		table.Integer("transport_age").Nullable()
		table.Integer("warship_age").Nullable()
		table.Integer("fleet_percent").Nullable()
		table.ForeignID("target_species_id").Nullable().References("species").CascadeOnDelete()
		table.Integer("distorted_no").Nullable()
		table.Integer("ship_idx").Nullable()
		table.String("ship_name").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_movements", func(table *schema.Blueprint) {
		table.ForeignID("order_id").Primary().Constrained().CascadeOnDelete()
		table.Integer("ship_idx").Nullable()
		table.String("ship_name").Nullable()
		table.Integer("dest_x").Nullable()
		table.Integer("dest_y").Nullable()
		table.Integer("dest_z").Nullable()
		table.Integer("dest_pn").Nullable()
		table.Integer("dest_nampla_idx").Nullable()
		table.String("dest_nampla_name").Nullable()
		table.ForeignID("portal_species_id").Nullable().References("species").CascadeOnDelete()
		table.Integer("portal_ship_idx").Nullable()
		table.String("portal_ship_name").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_ship_actions", func(table *schema.Blueprint) {
		table.ForeignID("order_id").Primary().Constrained().CascadeOnDelete()
		table.Integer("producing_nampla_idx").Nullable()
		table.String("producing_nampla_name").Nullable()
		table.Integer("ship_idx").Nullable()
		table.String("ship_name").Nullable()
		table.ForeignID("target_species_id").Nullable().References("species").CascadeOnDelete()
		table.Integer("x").Nullable()
		table.Integer("y").Nullable()
		table.Integer("z").Nullable()
		table.Integer("amount").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_ship_builds", func(table *schema.Blueprint) {
		table.ForeignID("order_id").Primary().Constrained().CascadeOnDelete()
		table.Integer("producing_nampla_idx").Nullable()
		table.String("producing_nampla_name").Nullable()
		table.ForeignID("target_species_id").Nullable().References("species").CascadeOnDelete()
		table.String("ship_class").Nullable()
		table.Integer("tonnage").Nullable()
		table.Boolean("sub_light").Default(false)
		table.String("ship_name").Nullable()
		table.Integer("target_ship_idx").Nullable()
		table.Integer("src_ship_idx").Nullable()
		table.String("src_ship_name").Nullable()
		table.Integer("src_nampla_idx").Nullable()
		table.String("src_nampla_name").Nullable()
		table.Integer("quantity").Nullable()
		table.Integer("amount").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_item_actions", func(table *schema.Blueprint) {
		table.ForeignID("order_id").Primary().Constrained().CascadeOnDelete()
		table.Integer("producing_nampla_idx").Nullable()
		table.String("producing_nampla_name").Nullable()
		table.ForeignID("target_species_id").Nullable().References("species").CascadeOnDelete()
		table.String("item").Nullable()
		table.Integer("quantity").Nullable()
		table.Integer("src_ship_idx").Nullable()
		table.String("src_ship_name").Nullable()
		table.Integer("src_nampla_idx").Nullable()
		table.String("src_nampla_name").Nullable()
		table.Integer("dst_ship_idx").Nullable()
		table.String("dst_ship_name").Nullable()
		table.Integer("dst_nampla_idx").Nullable()
		table.String("dst_nampla_name").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_colony_actions", func(table *schema.Blueprint) {
		table.ForeignID("order_id").Primary().Constrained().CascadeOnDelete()
		table.Integer("nampla_idx").Nullable()
		table.String("nampla_name").Nullable()
		table.Integer("target_nampla_idx").Nullable()
		table.String("target_nampla_name").Nullable()
		table.Integer("ship_idx").Nullable()
		table.String("ship_name").Nullable()
		table.Integer("x").Nullable()
		table.Integer("y").Nullable()
		table.Integer("z").Nullable()
		table.Integer("pn").Nullable()
		table.String("planet_name").Nullable()
		table.Integer("amount").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_tech_actions", func(table *schema.Blueprint) {
		table.ForeignID("order_id").Primary().Constrained().CascadeOnDelete()
		table.Integer("producing_nampla_idx").Nullable()
		table.String("producing_nampla_name").Nullable()
		table.String("tech").Nullable()
		table.Integer("amount").Nullable()
		table.ForeignID("target_species_id").Nullable().References("species").CascadeOnDelete()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "order_diplomacy", func(table *schema.Blueprint) {
		table.ForeignID("order_id").Primary().Constrained().CascadeOnDelete()
		table.ForeignID("target_species_id").Nullable().References("species").CascadeOnDelete()
		table.Integer("amount").Nullable()
		table.Text("message_text").Nullable()
	})
}
