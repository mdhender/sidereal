package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorldTables(ctx context.Context) error {
	if err := schema.Create(ctx, "world_systems", func(table *schema.Blueprint) {
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("star_type")
		table.Integer("color")
		table.Integer("size")
		table.Integer("home_system")
		table.Integer("worm_here")
		table.Integer("worm_x")
		table.Integer("worm_y")
		table.Integer("worm_z")
		table.Integer("message")

		table.Primary("game_id", "x", "y", "z")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_template_planets", func(table *schema.Blueprint) {
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Integer("num_planets")
		table.Integer("orbit")
		table.Integer("temperature_class")
		table.Integer("pressure_class")
		table.Integer("special")
		table.Integer("diameter")
		table.Integer("gravity")
		table.Integer("mining_difficulty")
		table.Integer("md_increase")
		table.Integer("econ_efficiency")
		table.Integer("message")

		table.Primary("game_id", "num_planets", "orbit")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_template_planet_gases", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.Integer("num_planets")
		table.Integer("orbit")
		table.Integer("slot")
		table.Integer("gas")
		table.Integer("percent")

		table.Primary("game_id", "num_planets", "orbit", "slot")
		table.Foreign("game_id", "num_planets", "orbit").
			References("world_template_planets", "game_id", "num_planets", "orbit").
			CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_galaxies", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.Integer("turn_number")
		table.Integer("num_species")
		table.Integer("d_num_species")
		table.Integer("radius")

		table.Primary("game_id", "turn_no")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_planets", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("orbit")
		table.Integer("turn_no")
		table.Integer("temperature_class")
		table.Integer("pressure_class")
		table.Integer("special")
		table.Integer("diameter")
		table.Integer("gravity")
		table.Integer("mining_difficulty")
		table.Integer("md_increase")
		table.Integer("econ_efficiency")
		table.Integer("message")

		table.Primary("game_id", "x", "y", "z", "orbit", "turn_no")
		table.Foreign("game_id", "x", "y", "z").References("world_systems", "game_id", "x", "y", "z").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_planet_gases", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("orbit")
		table.Integer("slot")
		table.Integer("turn_no")
		table.Integer("gas")
		table.Integer("percent")

		table.Primary("game_id", "x", "y", "z", "orbit", "slot", "turn_no")
		table.Foreign("game_id", "x", "y", "z").References("world_systems", "game_id", "x", "y", "z").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_species", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("turn_no")
		table.String("name")
		table.String("govt_name")
		table.String("govt_type")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("pn")
		table.Integer("required_gas")
		table.Integer("required_gas_min")
		table.Integer("required_gas_max")
		table.Integer("auto_orders")
		table.Integer("hp_original_base")
		table.Integer("econ_units")
		table.Integer("fleet_cost")
		table.Integer("fleet_percent_cost")
		table.Integer("num_namplas")
		table.Integer("num_ships")

		table.Primary("game_id", "species_id", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_species_neutral_gases", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("slot")
		table.Integer("turn_no")
		table.Integer("gas")

		table.Primary("game_id", "species_id", "slot", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_species_poison_gases", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("slot")
		table.Integer("turn_no")
		table.Integer("gas")

		table.Primary("game_id", "species_id", "slot", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_species_techs", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("tech")
		table.Integer("turn_no")
		table.Integer("level")
		table.Integer("init_level")
		table.Integer("knowledge")
		table.Integer("eps")

		table.Primary("game_id", "species_id", "tech", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_species_allies", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.ForeignID("ally_id")
		table.Integer("turn_no")
		table.Boolean("is_active")

		table.Primary("game_id", "species_id", "ally_id", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "ally_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_species_enemies", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.ForeignID("enemy_id")
		table.Integer("turn_no")
		table.Boolean("is_active")

		table.Primary("game_id", "species_id", "enemy_id", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "enemy_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_namplas", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("idx")
		table.Integer("turn_no")
		table.String("name")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("pn")
		table.Integer("status")
		table.Integer("hiding")
		table.Integer("hidden")
		table.Integer("siege_eff")
		table.Integer("shipyards")
		table.Integer("ius_needed")
		table.Integer("aus_needed")
		table.Integer("auto_ius")
		table.Integer("auto_aus")
		table.Integer("ius_to_install")
		table.Integer("aus_to_install")
		table.Integer("mi_base")
		table.Integer("ma_base")
		table.Integer("pop_units")
		table.Integer("use_on_ambush")
		table.Integer("message")
		table.Integer("special")

		table.Primary("game_id", "species_id", "idx", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_nampla_items", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("idx")
		table.Integer("item")
		table.Integer("turn_no")
		table.Integer("quantity")

		table.Primary("game_id", "species_id", "idx", "item", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_ships", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("idx")
		table.Integer("turn_no")
		table.String("name")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("pn")
		table.Integer("status")
		table.Integer("ship_type")
		table.Integer("dest_x")
		table.Integer("dest_y")
		table.Integer("dest_z")
		table.Integer("just_jumped")
		table.Integer("arrived_via_wormhole")
		table.Integer("class")
		table.Integer("tonnage")
		table.Integer("age")
		table.Integer("remaining_cost")
		table.Integer("loading_point")
		table.Integer("unloading_point")
		table.Integer("special")

		table.Primary("game_id", "species_id", "idx", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_ship_items", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.ForeignID("species_id")
		table.Integer("idx")
		table.Integer("item")
		table.Integer("turn_no")
		table.Integer("quantity")

		table.Primary("game_id", "species_id", "idx", "item", "turn_no")
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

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

	if err := schema.Create(ctx, "world_messages", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.Integer("number")
		table.Integer("turn_no")
		table.Text("text")

		table.Primary("game_id", "number")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_transactions", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.Integer("seq")
		table.Integer("type")
		table.Integer("donor")
		table.Integer("recipient")
		table.Integer("value")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Integer("pn")
		table.Integer("number1")
		table.String("name1")
		table.Integer("number2")
		table.String("name2")
		table.Integer("number3")
		table.String("name3")

		table.Primary("game_id", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "world_locations", func(table *schema.Blueprint) {
		table.ForeignID("game_id")
		table.Integer("turn_no")
		table.Integer("seq")
		table.ForeignID("species_id")
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")

		table.Primary("game_id", "turn_no", "seq")
		table.Foreign("game_id", "turn_no").References("turns", "game_id", "turn_no").CascadeOnDelete()
		table.Foreign("game_id", "species_id").References("species", "game_id", "id").CascadeOnDelete()
	}); err != nil {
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
