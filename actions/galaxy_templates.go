package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"

	"app/engine/galaxy"
	"app/models"
)

var (
	ErrTemplatePlanetNotFound   = errors.New("template planet not found")
	ErrHomePlanetRequiresOxygen = errors.New("a template home planet must have an atmosphere containing oxygen (O2)")
)

type TemplatePlanetView struct {
	models.WorldTemplatePlanet
	Gases []models.WorldTemplatePlanetGas `json:"gases"`
}

type HomeTemplateView struct {
	NumPlanets int                  `json:"num_planets"`
	Potential  int                  `json:"potential"`
	Planets    []TemplatePlanetView `json:"planets"`
}

type TemplateGasInput struct {
	Gas     int `json:"gas"`
	Percent int `json:"percent"`
}

type TemplatePlanetUpdate struct {
	TemperatureClass int
	PressureClass    int
	Diameter         int
	Gravity          int
	MiningDifficulty int
	EconEfficiency   int
	IsHome           bool
	Gases            []TemplateGasInput
}

type templatePlanetKey struct {
	numPlanets int
	orbit      int
}

func LoadHomeTemplates(ctx context.Context, gameID int64) ([]HomeTemplateView, error) {
	planets, err := db.Table("world_template_planets").
		WhereEq("game_id", gameID).
		OrderBy("num_planets").
		OrderBy("orbit").
		Get[models.WorldTemplatePlanet](ctx)
	if err != nil {
		return nil, fmt.Errorf("load template planets: %w", err)
	}
	if len(planets) == 0 {
		return []HomeTemplateView{}, nil
	}

	gases, err := db.Table("world_template_planet_gases").
		WhereEq("game_id", gameID).
		OrderBy("num_planets").
		OrderBy("orbit").
		OrderBy("slot").
		Get[models.WorldTemplatePlanetGas](ctx)
	if err != nil {
		return nil, fmt.Errorf("load template planet gases: %w", err)
	}

	gasesByPlanet := make(map[templatePlanetKey][]models.WorldTemplatePlanetGas, len(planets))
	for _, gas := range gases {
		key := templatePlanetKey{numPlanets: gas.NumPlanets, orbit: gas.Orbit}
		gasesByPlanet[key] = append(gasesByPlanet[key], gas)
	}

	byCount := make(map[int][]TemplatePlanetView, 7)
	order := make([]int, 0, 7)
	for _, planet := range planets {
		if _, seen := byCount[planet.NumPlanets]; !seen {
			order = append(order, planet.NumPlanets)
		}
		key := templatePlanetKey{numPlanets: planet.NumPlanets, orbit: planet.Orbit}
		planetGases := gasesByPlanet[key]
		if planetGases == nil {
			planetGases = []models.WorldTemplatePlanetGas{}
		}
		byCount[planet.NumPlanets] = append(byCount[planet.NumPlanets], TemplatePlanetView{
			WorldTemplatePlanet: planet,
			Gases:               planetGases,
		})
	}

	templates := make([]HomeTemplateView, 0, len(order))
	for _, numPlanets := range order {
		tplPlanets := byCount[numPlanets]
		templates = append(templates, HomeTemplateView{
			NumPlanets: numPlanets,
			Potential:  computeTemplatePotential(tplPlanets),
			Planets:    tplPlanets,
		})
	}

	return templates, nil
}

func UpdateTemplatePlanet(ctx context.Context, game *models.Game, numPlanets, orbit int, input TemplatePlanetUpdate) error {
	if !game.CanModifyGalaxy() {
		return ErrGalaxyLocked
	}

	existing, err := db.Table("world_template_planets").
		WhereEq("game_id", game.ID).
		WhereEq("num_planets", numPlanets).
		WhereEq("orbit", orbit).
		First[models.WorldTemplatePlanet](ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return ErrTemplatePlanetNotFound
		}
		return fmt.Errorf("load template planet: %w", err)
	}

	if input.IsHome || existing.Special == 1 {
		if !hasOxygenAtmosphere(input.PressureClass, input.Gases) {
			return ErrHomePlanetRequiresOxygen
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		special := 0
		if input.IsHome {
			special = 1
			if _, err := db.Table("world_template_planets").
				WhereEq("game_id", game.ID).
				WhereEq("num_planets", numPlanets).
				Update(ctx, db.Values{"special": 0}); err != nil {
				return fmt.Errorf("clear template home marker: %w", err)
			}
		}

		values := db.Values{
			"temperature_class": input.TemperatureClass,
			"pressure_class":    input.PressureClass,
			"diameter":          input.Diameter,
			"gravity":           input.Gravity,
			"mining_difficulty": input.MiningDifficulty,
			"econ_efficiency":   input.EconEfficiency,
		}
		if input.IsHome {
			values["special"] = special
		}

		if _, err := db.Table("world_template_planets").
			WhereEq("game_id", game.ID).
			WhereEq("num_planets", numPlanets).
			WhereEq("orbit", orbit).
			Update(ctx, values); err != nil {
			return fmt.Errorf("update template planet: %w", err)
		}

		if _, err := db.Table("world_template_planet_gases").
			WhereEq("game_id", game.ID).
			WhereEq("num_planets", numPlanets).
			WhereEq("orbit", orbit).
			Delete(ctx); err != nil {
			return fmt.Errorf("clear template planet gases: %w", err)
		}

		if input.PressureClass > 0 && len(input.Gases) > 0 {
			gasRows := make([]db.Values, len(input.Gases))
			for i, gas := range input.Gases {
				gasRows[i] = db.Values{
					"game_id":     game.ID,
					"num_planets": numPlanets,
					"orbit":       orbit,
					"slot":        i + 1,
					"gas":         gas.Gas,
					"percent":     gas.Percent,
				}
			}
			if err := db.Table("world_template_planet_gases").Insert(ctx, gasRows...); err != nil {
				return fmt.Errorf("insert template planet gases: %w", err)
			}
		}

		return nil
	})
}

func RegenerateHomeTemplate(ctx context.Context, game *models.Game, numPlanets int, seed uint64) error {
	if !game.CanModifyGalaxy() {
		return ErrGalaxyLocked
	}

	tpl, err := galaxy.GenerateHomeTemplate(seed, numPlanets)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("world_template_planets").
			WhereEq("game_id", game.ID).
			WhereEq("num_planets", numPlanets).
			Delete(ctx); err != nil {
			return fmt.Errorf("clear template planets: %w", err)
		}

		planetRows := make([]db.Values, 0, len(tpl.Planets))
		gasRows := make([]db.Values, 0, len(tpl.Planets)*4)
		for _, planet := range tpl.Planets {
			planetRows = append(planetRows, db.Values{
				"game_id":           game.ID,
				"num_planets":       tpl.NumPlanets,
				"orbit":             planet.Orbit,
				"temperature_class": planet.TemperatureClass,
				"pressure_class":    planet.PressureClass,
				"special":           planet.Special,
				"diameter":          planet.Diameter,
				"gravity":           planet.Gravity,
				"mining_difficulty": planet.MiningDifficulty,
				"md_increase":       planet.MDIncrease,
				"econ_efficiency":   planet.EconEfficiency,
				"message":           planet.Message,
			})

			for _, gas := range planet.Gases {
				gasRows = append(gasRows, db.Values{
					"game_id":     game.ID,
					"num_planets": tpl.NumPlanets,
					"orbit":       planet.Orbit,
					"slot":        gas.Slot,
					"gas":         gas.Gas,
					"percent":     gas.Percent,
				})
			}
		}

		if err := db.Table("world_template_planets").Insert(ctx, planetRows...); err != nil {
			return fmt.Errorf("insert template planets: %w", err)
		}
		if len(gasRows) > 0 {
			if err := db.Table("world_template_planet_gases").Insert(ctx, gasRows...); err != nil {
				return fmt.Errorf("insert template planet gases: %w", err)
			}
		}

		return nil
	})
}

func hasOxygenAtmosphere(pressureClass int, gases []TemplateGasInput) bool {
	if pressureClass <= 0 {
		return false
	}
	for _, g := range gases {
		if g.Gas == galaxy.GasO2 && g.Percent > 0 {
			return true
		}
	}

	return false
}

func computeTemplatePotential(planets []TemplatePlanetView) int {
	enginePlanets := make([]galaxy.Planet, len(planets))
	for i, p := range planets {
		gases := make([]galaxy.Gas, len(p.Gases))
		for gi, g := range p.Gases {
			gases[gi] = galaxy.Gas{Slot: g.Slot, Gas: g.Gas, Percent: g.Percent}
		}
		enginePlanets[i] = galaxy.Planet{
			Orbit:            p.Orbit,
			TemperatureClass: p.TemperatureClass,
			PressureClass:    p.PressureClass,
			Special:          p.Special,
			Diameter:         p.Diameter,
			Gravity:          p.Gravity,
			MiningDifficulty: p.MiningDifficulty,
			EconEfficiency:   p.EconEfficiency,
			Gases:            gases,
		}
	}

	return galaxy.SystemPotential(enginePlanets)
}
