package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createKnowledgeTables(ctx context.Context) error {
	if err := schema.Create(ctx, "knowledge_system_scans", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("turn_no")
		table.Integer("seq")
		table.Integer("num_planets")
		table.Integer("worm_here")

		table.Primary("game_id", "species_id", "x", "y", "z", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "x", "y", "z").References("world_systems", "game_id", "x", "y", "z").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "knowledge_planet_scans", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("turn_no")
		table.Integer("seq")
		table.Integer("orbit")
		table.Integer("diameter")
		table.Integer("gravity")
		table.Integer("temperature_class")
		table.Integer("pressure_class")
		table.Integer("mining_difficulty")

		table.Primary("game_id", "species_id", "x", "y", "z", "turn_no", "seq", "orbit")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id", "x", "y", "z", "turn_no", "seq").
			References("knowledge_system_scans", "game_id", "species_id", "x", "y", "z", "turn_no", "seq").
			CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "knowledge_planet_scan_gases", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("turn_no")
		table.Integer("seq")
		table.Integer("orbit")
		table.Integer("slot")
		table.Integer("gas")
		table.Integer("percent")

		table.Primary("game_id", "species_id", "x", "y", "z", "turn_no", "seq", "orbit", "slot")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id", "x", "y", "z", "turn_no", "seq", "orbit").
			References("knowledge_planet_scans", "game_id", "species_id", "x", "y", "z", "turn_no", "seq", "orbit").
			CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "knowledge_wormhole_dests", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("turn_no")
		table.Integer("seq")
		table.Integer("dest_x")
		table.Integer("dest_y")
		table.Integer("dest_z")

		table.Primary("game_id", "species_id", "x", "y", "z", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "x", "y", "z").References("world_systems", "game_id", "x", "y", "z").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "knowledge_system_visits", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("turn_no")
		table.Integer("seq")
		table.String("source")

		table.Primary("game_id", "species_id", "x", "y", "z")
		table.Unique("game_id", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "x", "y", "z").References("world_systems", "game_id", "x", "y", "z").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "knowledge_species_contacts", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.ForeignID("contact_id")
		table.Integer("turn_no")
		table.Integer("seq")
		table.String("source")

		table.Primary("game_id", "species_id", "contact_id")
		table.Unique("game_id", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "contact_id").References("species", "game_id", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "knowledge_alien_colonies", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("turn_no")
		table.Integer("seq")
		table.String("source")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("pn")
		table.ForeignID("alien_id")
		table.String("alien_name")
		table.String("name")
		table.String("kind")
		table.Integer("econ_base")
		table.Boolean("has_econ_base")
		table.Boolean("shared")
		table.Integer("pds")
		table.Integer("shipyards")
		table.Boolean("hidden")

		table.Primary("game_id", "species_id", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "alien_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "x", "y", "z").References("world_systems", "game_id", "x", "y", "z").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "knowledge_alien_ships", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("turn_no")
		table.Integer("seq")
		table.String("source")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.ForeignID("alien_id")
		table.String("alien_name")
		table.Boolean("distorted")
		table.Integer("distorted_no")
		table.String("name")
		table.String("designation")
		table.Integer("class")
		table.Integer("tonnage")
		table.Integer("ship_type")
		table.Integer("status")
		table.Integer("pn")
		table.Integer("age")
		table.Boolean("age_known")
		table.Boolean("gts")

		table.Primary("game_id", "species_id", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "alien_id").References("species", "game_id", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "knowledge_telescope_notices", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("turn_no")
		table.Integer("seq")
		table.String("ship_name")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")

		table.Primary("game_id", "species_id", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "knowledge_messages_received", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("turn_no")
		table.Integer("seq")
		table.ForeignID("sender_id")
		table.String("sender_name")
		table.Text("text")

		table.Primary("game_id", "species_id", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "sender_id").References("species", "game_id", "id").CascadeOnDelete()
	})
}
