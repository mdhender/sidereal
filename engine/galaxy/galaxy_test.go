package galaxy_test

import (
	"errors"
	"reflect"
	"testing"

	"app/engine/galaxy"
)

func TestSuggestMatchesStandardAndLessCrowdedFormulas(t *testing.T) {
	stars, radius := galaxy.Suggest(15, false)
	if stars != 90 || radius != 20 {
		t.Fatalf("standard 15 species: got (%d, %d), want (90, 20)", stars, radius)
	}

	stars, radius = galaxy.Suggest(15, true)
	if stars != 135 {
		t.Fatalf("less crowded 15 species stars: got %d, want 135", stars)
	}
	if radius < 20 {
		t.Fatalf("expected larger radius for less crowded 15 species, got %d", radius)
	}
}

func TestGenerateIsDeterministicAndRespectsInvariants(t *testing.T) {
	opts := galaxy.Options{
		Species: 15,
		Stars:   90,
		Radius:  20,
	}

	first, err := galaxy.Generate(197721, opts)
	if err != nil {
		t.Fatalf("first generate failed: %v", err)
	}

	second, err := galaxy.Generate(197721, opts)
	if err != nil {
		t.Fatalf("second generate failed: %v", err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatal("expected identical output for the same seed and options")
	}

	different, err := galaxy.Generate(197722, opts)
	if err != nil {
		t.Fatalf("different seed generate failed: %v", err)
	}
	if reflect.DeepEqual(first.Systems, different.Systems) {
		t.Fatal("expected different seeds to produce different star systems")
	}

	if len(first.Systems) != 90 {
		t.Fatalf("got %d systems, want 90", len(first.Systems))
	}

	type xy struct{ x, y int }
	seenXY := make(map[xy]bool, len(first.Systems))
	coordIndex := make(map[[3]int]int, len(first.Systems))
	r := opts.Radius
	diameter := 2 * r

	for i, s := range first.Systems {
		if s.X < 0 || s.X >= diameter || s.Y < 0 || s.Y >= diameter || s.Z < 0 || s.Z >= diameter {
			t.Fatalf("system %d out of bounds [0,%d): (%d,%d,%d)", i, diameter, s.X, s.Y, s.Z)
		}
		dx, dy, dz := s.X-r, s.Y-r, s.Z-r
		if dx*dx+dy*dy+dz*dz >= r*r {
			t.Fatalf("system %d outside sphere: (%d,%d,%d)", i, s.X, s.Y, s.Z)
		}
		col := xy{x: s.X, y: s.Y}
		if seenXY[col] {
			t.Fatalf("duplicate (x,y) column: %+v", col)
		}
		seenXY[col] = true
		coordIndex[[3]int{s.X, s.Y, s.Z}] = i

		if i > 0 {
			prev := first.Systems[i-1]
			if s.X < prev.X || (s.X == prev.X && s.Y <= prev.Y) {
				t.Fatalf("systems not sorted by (x,y) at index %d", i)
			}
		}

		if len(s.Planets) < 1 || len(s.Planets) > 9 {
			t.Fatalf("system %d has %d planets, want 1..9", i, len(s.Planets))
		}
		for pi, p := range s.Planets {
			if p.Orbit != pi+1 {
				t.Fatalf("planet orbit got %d, want %d", p.Orbit, pi+1)
			}
			if p.PressureClass > 0 {
				if len(p.Gases) == 0 || len(p.Gases) > 4 {
					t.Fatalf("planet with pressure %d has %d gases", p.PressureClass, len(p.Gases))
				}
				sum := 0
				for _, g := range p.Gases {
					sum += g.Percent
				}
				if sum != 100 {
					t.Fatalf("planet gases sum to %d, want 100", sum)
				}
			}
		}
	}

	// Verify wormhole symmetry and minimum distance of 20 parsecs.
	for i, s := range first.Systems {
		if s.WormHere == 0 {
			continue
		}
		targetIdx, ok := coordIndex[[3]int{s.WormX, s.WormY, s.WormZ}]
		if !ok {
			t.Fatalf("system %d wormhole target (%d,%d,%d) not found", i, s.WormX, s.WormY, s.WormZ)
		}
		target := first.Systems[targetIdx]
		if target.WormHere == 0 || target.WormX != s.X || target.WormY != s.Y || target.WormZ != s.Z {
			t.Fatalf("wormhole between %d and %d is not bidirectional", i, targetIdx)
		}
		dx, dy, dz := s.X-target.X, s.Y-target.Y, s.Z-target.Z
		if dx*dx+dy*dy+dz*dz < 400 {
			t.Fatalf("wormhole distance squared %d < 400", dx*dx+dy*dy+dz*dz)
		}
	}

	// Verify Stage 2 home system templates for 3..9 planets.
	if len(first.Templates) != 7 {
		t.Fatalf("got %d templates, want 7", len(first.Templates))
	}
	for i, tpl := range first.Templates {
		wantPlanets := galaxy.MinTemplatePlanets + i
		if tpl.NumPlanets != wantPlanets || len(tpl.Planets) != wantPlanets {
			t.Fatalf("template %d has %d planets, want %d", i, len(tpl.Planets), wantPlanets)
		}
		if tpl.Potential <= 53 || tpl.Potential >= 57 {
			t.Fatalf("template %d potential = %d, want 54..56", wantPlanets, tpl.Potential)
		}
		homeCount := 0
		for _, p := range tpl.Planets {
			if p.Special == 1 {
				homeCount++
			}
		}
		if homeCount != 1 {
			t.Fatalf("template %d has %d home planets, want 1", wantPlanets, homeCount)
		}
	}
}

func TestValidateBoundsChecksSeedRangesAndDensity(t *testing.T) {
	if _, err := galaxy.Generate(0, galaxy.Options{Species: 15, Stars: 90, Radius: 20}); !errors.Is(err, galaxy.ErrSeedZero) {
		t.Fatalf("seed 0: got %v, want ErrSeedZero", err)
	}

	if err := galaxy.ValidateBounds(galaxy.Options{Species: 15, Stars: 500, Radius: 6}); !errors.Is(err, galaxy.ErrTooCrowded) {
		t.Fatalf("too crowded: got %v, want ErrTooCrowded", err)
	}

	if err := galaxy.ValidateBounds(galaxy.Options{Species: 15, Stars: 12, Radius: 50}); !errors.Is(err, galaxy.ErrTooSparse) {
		t.Fatalf("too sparse: got %v, want ErrTooSparse", err)
	}
}
