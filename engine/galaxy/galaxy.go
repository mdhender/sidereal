package galaxy

import (
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	MinSpecies           = 1
	MaxSpecies           = 100
	MinSpeciesRadius     = 1
	DefaultSpeciesRadius = 6
	MinStars             = 12
	MaxStars             = 1000
	MinRadius            = 6
	MaxRadius            = 50
	MinDensity           = 50
	MaxDensity           = 3200

	MinTemplatePlanets = 3
	MaxTemplatePlanets = 9

	StarDwarf        = 1
	StarDegenerate   = 2
	StarMainSequence = 3
	StarGiant        = 4

	GasH2  = 1
	GasCH4 = 2
	GasHe  = 3
	GasNH3 = 4
	GasN2  = 5
	GasCO2 = 6
	GasO2  = 7
	GasHCl = 8
	GasCl2 = 9
	GasF2  = 10
	GasH2O = 11
	GasSO2 = 12
	GasH2S = 13
)

var (
	ErrSeedZero                = errors.New("seed must be non-zero")
	ErrSpeciesOutOfRange       = errors.New("species capacity must be between 1 and 100")
	ErrSpeciesRadiusOutOfRange = errors.New("minimum distance between home systems must be between 1 and half the galaxy radius")
	ErrStarsOutOfRange         = errors.New("star count must be between 12 and 1000")
	ErrRadiusOutOfRange        = errors.New("galaxy radius must be between 6 and 50")
	ErrTooCrowded              = errors.New("galaxy is too crowded for the chosen radius and star count")
	ErrTooSparse               = errors.New("galaxy is too sparse for the chosen radius and star count")
	ErrTemplatePlanetsRange    = errors.New("template planet count must be between 3 and 9")
	ErrTemplateMissingHome     = errors.New("home system template has no home planet")
	ErrHomePlanetMissingOxygen = errors.New("home planet atmosphere must contain oxygen")
)

var (
	slotDiameter = [10]int{0, 5, 12, 13, 7, 20, 143, 121, 51, 49}
	slotTemp     = [10]int{0, 29, 27, 11, 9, 8, 6, 5, 5, 3}
)

type HomeSystemPlacementError struct {
	Placed        int
	Requested     int
	Candidates    int
	SpeciesRadius int
}

func (e *HomeSystemPlacementError) Error() string {
	if e.Candidates < e.Requested {
		return fmt.Sprintf(
			"only %d candidate star systems exist (3+ planets, no wormhole) for %d species; placed %d before running out",
			e.Candidates, e.Requested, e.Placed,
		)
	}

	return fmt.Sprintf(
		"placed only %d of %d home systems with a minimum distance of %d parsecs (%d candidate systems available)",
		e.Placed, e.Requested, e.SpeciesRadius, e.Candidates,
	)
}

type Options struct {
	Species       int
	SpeciesRadius int
	Stars         int
	Radius        int
	LessCrowded   bool
}

type Gas struct {
	Slot    int
	Gas     int
	Percent int
}

type Planet struct {
	Orbit            int
	TemperatureClass int
	PressureClass    int
	Special          int
	Diameter         int
	Gravity          int
	MiningDifficulty int
	MDIncrease       int
	EconEfficiency   int
	Message          int
	Gases            []Gas
}

type System struct {
	X          int
	Y          int
	Z          int
	StarType   int
	Color      int
	Size       int
	HomeSystem int
	WormHere   int
	WormX      int
	WormY      int
	WormZ      int
	Message    int
	Planets    []Planet
}

type HomeTemplate struct {
	NumPlanets int
	Potential  int
	Planets    []Planet
}

type SpeciesHomeAssignment struct {
	Seed           uint64
	Planets        []Planet
	HomeOrbit      int
	RequiredGas    int
	RequiredGasMin int
	RequiredGasMax int
	NeutralGases   []int
	PoisonGases    []int
	MIBase         int
	MABase         int
	HPOriginalBase int
	PopUnits       int
	Shipyards      int
}

type Generated struct {
	Seed          uint64
	Species       int
	SpeciesRadius int
	Radius        int
	Stars         int
	Systems       []System
	Templates     []HomeTemplate
}

type dice struct {
	rng *rand.Rand
}

func newDice(seed uint64) *dice {
	return &dice{
		rng: rand.New(rand.NewPCG(seed, splitMix64(seed))),
	}
}

func splitMix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

func (d *dice) roll(n int) int {
	return d.rng.IntN(n) + 1
}

func (d *dice) fluctuate(v, die, n int) int {
	for range n {
		r := d.roll(die)
		if d.roll(100) > 50 {
			v += r
		} else {
			v -= r
		}
	}
	return v
}

func Suggest(species int, lessCrowded bool) (stars int, radius int) {
	if lessCrowded {
		stars = 3 * species * 90 / (2 * 15)
	} else {
		stars = species * 90 / 15
	}
	stars = clamp(stars, MinStars, MaxStars)

	target := stars * 20 * 20 * 20 / 90
	radius = MinRadius
	for radius < MaxRadius && radius*radius*radius < target {
		radius++
	}

	return stars, radius
}

func ResolveOptions(opts Options) Options {
	suggestedStars, suggestedRadius := Suggest(opts.Species, opts.LessCrowded)
	if opts.Stars == 0 {
		opts.Stars = suggestedStars
	}
	if opts.Radius == 0 {
		opts.Radius = suggestedRadius
	}
	if opts.SpeciesRadius == 0 {
		opts.SpeciesRadius = min(DefaultSpeciesRadius, max(MinSpeciesRadius, opts.Radius/2))
	}
	return opts
}

func ValidateBounds(opts Options) error {
	if opts.Species < MinSpecies || opts.Species > MaxSpecies {
		return ErrSpeciesOutOfRange
	}
	if opts.Stars < MinStars || opts.Stars > MaxStars {
		return ErrStarsOutOfRange
	}
	if opts.Radius < MinRadius || opts.Radius > MaxRadius {
		return ErrRadiusOutOfRange
	}
	if opts.SpeciesRadius < MinSpeciesRadius || opts.SpeciesRadius > opts.Radius/2 {
		return ErrSpeciesRadiusOutOfRange
	}

	volume := 4 * 314 * opts.Radius * opts.Radius * opts.Radius / 300
	density := volume / opts.Stars
	if density < MinDensity {
		return ErrTooCrowded
	}
	if density > MaxDensity {
		return ErrTooSparse
	}

	return nil
}

func Generate(seed uint64, opts Options) (*Generated, error) {
	if seed == 0 {
		return nil, ErrSeedZero
	}

	resolved := ResolveOptions(opts)
	if err := ValidateBounds(resolved); err != nil {
		return nil, err
	}

	systems := generateStage1Systems(newDice(seed), resolved.Radius, resolved.Stars)
	templates := generateHomeSystemTemplates(newDice(seed))
	if err := tagHomeSystems(newDice(seed), systems, resolved.Species, resolved.SpeciesRadius); err != nil {
		return nil, err
	}

	return &Generated{
		Seed:          seed,
		Species:       resolved.Species,
		SpeciesRadius: resolved.SpeciesRadius,
		Radius:        resolved.Radius,
		Stars:         resolved.Stars,
		Systems:       systems,
		Templates:     templates,
	}, nil
}

func tagHomeSystems(d *dice, systems []System, speciesCount, speciesRadius int) error {
	totalCandidates := 0
	for i := range systems {
		if len(systems[i].Planets) >= MinTemplatePlanets && systems[i].HomeSystem == 0 && systems[i].WormHere == 0 {
			totalCandidates++
		}
	}

	radiusSq := speciesRadius * speciesRadius
	placed := make([]int, 0, speciesCount)

	for count := range speciesCount {
		candidates := make([]int, 0, totalCandidates-count)
		for i := range systems {
			if len(systems[i].Planets) >= MinTemplatePlanets && systems[i].HomeSystem == 0 && systems[i].WormHere == 0 {
				candidates = append(candidates, i)
			}
		}

		for i := len(candidates) - 1; i >= 1; i-- {
			j := d.roll(i+1) - 1
			candidates[i], candidates[j] = candidates[j], candidates[i]
		}

		chosen := -1
		for _, idx := range candidates {
			if !hasHomeSystemNeighbor(systems, placed, idx, radiusSq) {
				chosen = idx
				break
			}
		}
		if chosen < 0 {
			return &HomeSystemPlacementError{
				Placed:        count,
				Requested:     speciesCount,
				Candidates:    totalCandidates,
				SpeciesRadius: speciesRadius,
			}
		}

		systems[chosen].HomeSystem = 1
		placed = append(placed, chosen)
	}

	return nil
}

func hasHomeSystemNeighbor(systems []System, placed []int, candidateIdx, radiusSq int) bool {
	c := systems[candidateIdx]
	for _, hIdx := range placed {
		h := systems[hIdx]
		dx := c.X - h.X
		dy := c.Y - h.Y
		dz := c.Z - h.Z
		if dx*dx+dy*dy+dz*dz <= radiusSq {
			return true
		}
	}

	return false
}

func ApplyHomeTemplate(seed uint64, template []Planet) []Planet {
	d := newDice(seed)
	result := make([]Planet, len(template))

	for i, tpl := range template {
		p := tpl
		p.TemperatureClass = varyTowardMidpoint(p.TemperatureClass, 12, d.roll(3)-1)
		p.PressureClass = varyTowardMidpoint(p.PressureClass, 12, d.roll(3)-1)
		p.Diameter = varyTowardMidpoint(p.Diameter, 12, d.roll(3)-1)
		p.Gravity = varyTowardMidpoint(p.Gravity, 100, d.roll(10))
		p.MiningDifficulty = varyTowardMidpoint(p.MiningDifficulty, 100, d.roll(10))

		gases := make([]Gas, len(tpl.Gases))
		copy(gases, tpl.Gases)
		if len(gases) >= 3 {
			delta := d.roll(25) + 10
			if gases[1].Percent > 50 {
				gases[1].Percent -= delta
				gases[2].Percent += delta
			} else if gases[2].Percent > 50 {
				gases[2].Percent -= delta
				gases[1].Percent += delta
			}
		}
		p.Gases = gases

		result[i] = p
	}

	return result
}

func varyTowardMidpoint(val, midpoint, delta int) int {
	if val == 0 {
		return 0
	}
	if val > midpoint {
		return val - delta
	}
	return val + delta
}

func ComputeSpeciesHomeAssignment(seed uint64, template []Planet, mi, ma int) (*SpeciesHomeAssignment, error) {
	if seed == 0 {
		return nil, ErrSeedZero
	}

	varied := ApplyHomeTemplate(seed, template)

	var homePlanet *Planet
	for i := range varied {
		if varied[i].Special == 1 {
			homePlanet = &varied[i]
			break
		}
	}
	if homePlanet == nil {
		return nil, ErrTemplateMissingHome
	}

	o2Pct := 0
	for _, g := range homePlanet.Gases {
		if g.Gas == GasO2 {
			o2Pct = g.Percent
			break
		}
	}
	if o2Pct <= 0 {
		return nil, ErrHomePlanetMissingOxygen
	}

	reqMin := max(1, o2Pct/2)
	reqMax := o2Pct * 2
	if reqMax < 20 {
		reqMax += 20
	}
	if reqMax > 100 {
		reqMax = 100
	}

	d := newDice(seed)

	// Start neutral gases with the home planet's non-O2 gases plus He and H2O.
	acceptable := make(map[int]bool, 7)
	acceptable[GasO2] = true
	neutral := make([]int, 0, 6)
	addNeutral := func(gas int) {
		if gas < GasH2 || gas > GasH2S || acceptable[gas] {
			return
		}
		acceptable[gas] = true
		neutral = append(neutral, gas)
	}
	for _, g := range homePlanet.Gases {
		addNeutral(g.Gas)
	}
	addNeutral(GasHe)
	addNeutral(GasH2O)

	// Draw roll(13) until 7 gases are acceptable (O2 + 6 neutral); first draw happens before checking.
	for {
		addNeutral(d.roll(GasH2S))
		if len(acceptable) >= 7 {
			break
		}
	}

	poison := make([]int, 0, 6)
	for gas := GasH2; gas <= GasH2S; gas++ {
		if !acceptable[gas] {
			poison = append(poison, gas)
		}
	}

	if mi <= 0 {
		mi = 10
	}
	if ma <= 0 {
		ma = 10
	}
	base := mi + ma
	base = 25*base + d.roll(base) + d.roll(base) + d.roll(base)
	miBase := homePlanet.MiningDifficulty * base / (10 * mi)
	maBase := 10 * base / ma

	return &SpeciesHomeAssignment{
		Seed:           seed,
		Planets:        varied,
		HomeOrbit:      homePlanet.Orbit,
		RequiredGas:    GasO2,
		RequiredGasMin: reqMin,
		RequiredGasMax: reqMax,
		NeutralGases:   neutral,
		PoisonGases:    poison,
		MIBase:         miBase,
		MABase:         maBase,
		HPOriginalBase: miBase + maBase,
		PopUnits:       1500,
		Shipyards:      1,
	}, nil
}

func generateStage1Systems(d *dice, radius, starCount int) []System {
	type xy struct{ x, y int }

	diameter := 2 * radius
	radiusSq := radius * radius
	occupied := make(map[xy]struct{}, starCount)
	systems := make([]System, 0, starCount)

	for len(systems) < starCount {
		x := d.roll(diameter) - 1
		y := d.roll(diameter) - 1
		z := d.roll(diameter) - 1

		dx := x - radius
		dy := y - radius
		dz := z - radius
		if dx*dx+dy*dy+dz*dz >= radiusSq {
			continue
		}

		col := xy{x: x, y: y}
		if _, exists := occupied[col]; exists {
			continue
		}

		occupied[col] = struct{}{}
		systems = append(systems, System{X: x, Y: y, Z: z})
	}

	slices.SortFunc(systems, func(a, b System) int {
		if c := cmp.Compare(a.X, b.X); c != 0 {
			return c
		}
		return cmp.Compare(a.Y, b.Y)
	})

	for i := range systems {
		starType := d.roll(10)
		if starType > StarGiant {
			starType = StarMainSequence
		}
		color := d.roll(7)
		size := d.roll(10) - 1

		numPlanets := rollPlanetCount(d, starType, color)
		systems[i].StarType = starType
		systems[i].Color = color
		systems[i].Size = size
		systems[i].Planets = generatePlanets(d, numPlanets, false, false)
	}

	placeNaturalWormholes(d, systems)

	return systems
}

func rollPlanetCount(d *dice, starType, color int) int {
	die := 9 - color
	rolls := starType
	switch starType {
	case StarMainSequence:
		rolls = 2
	case StarGiant:
		rolls = 3
	}

	n := -2
	for range rolls {
		n += d.roll(die)
	}
	for n > 9 {
		n -= d.roll(3)
	}

	return max(n, 1)
}

func placeNaturalWormholes(d *dice, systems []System) {
	starCount := len(systems)
	if starCount < 2 {
		return
	}

	available := starCount
	for i := range systems {
		if d.roll(100) < 92 {
			continue
		}
		if systems[i].WormHere != 0 || systems[i].HomeSystem != 0 || available < 2 {
			continue
		}

		target := i
		for target == i || systems[target].WormHere != 0 || systems[target].HomeSystem != 0 {
			target = d.roll(starCount) - 1
		}

		dx := systems[i].X - systems[target].X
		dy := systems[i].Y - systems[target].Y
		dz := systems[i].Z - systems[target].Z
		if dx*dx+dy*dy+dz*dz < 400 {
			continue
		}

		systems[i].WormHere = 1
		systems[i].WormX = systems[target].X
		systems[i].WormY = systems[target].Y
		systems[i].WormZ = systems[target].Z

		systems[target].WormHere = 1
		systems[target].WormX = systems[i].X
		systems[target].WormY = systems[i].Y
		systems[target].WormZ = systems[i].Z

		available -= 2
	}
}

func generatePlanets(d *dice, numPlanets int, earthLike, easierMining bool) []Planet {
	planets := make([]Planet, numPlanets)
	homeAssigned := false
	prevTC := 0

	for pn := 1; pn <= numPlanets; pn++ {
		base := 9 * pn / numPlanets
		if numPlanets <= 3 {
			base = 2*pn + 1
		}

		diameter := d.fluctuate(slotDiameter[base], max(slotDiameter[base]/4, 2), 4)
		for diameter < 3 {
			diameter += d.roll(4)
		}
		gasGiant := diameter > 40

		var density int
		if gasGiant {
			density = 58 + d.roll(56) + d.roll(56)
		} else {
			density = 368 + d.roll(101) + d.roll(101)
		}
		gravity := density * diameter / 72

		tc := d.fluctuate(slotTemp[base], max(slotTemp[base]/4, 2), d.roll(3)+d.roll(3)+d.roll(3))
		if gasGiant {
			for tc < 3 {
				tc += d.roll(2)
			}
			for tc > 7 {
				tc -= d.roll(2)
			}
		} else {
			for tc < 1 {
				tc += d.roll(3)
			}
			for tc > 30 {
				tc -= d.roll(3)
			}
		}
		if numPlanets < 4 && (pn == 1 || pn == 2) {
			for tc < 12 {
				tc += d.roll(4)
			}
		}
		if pn > 1 && tc > prevTC {
			tc = prevTC
		}
		prevTC = tc

		if earthLike && !homeAssigned && tc <= 11 {
			homeAssigned = true
			planets[pn-1] = generateEarthLikePlanet(d, pn)
			continue
		}

		pc := gravity / 10
		pc = d.fluctuate(pc, max(pc/4, 2), d.roll(3)+d.roll(3)+d.roll(3))
		if gasGiant {
			for pc < 11 {
				pc += d.roll(3)
			}
			for pc > 29 {
				pc -= d.roll(3)
			}
		} else {
			for pc < 0 {
				pc += d.roll(3)
			}
			for pc > 12 {
				pc -= d.roll(3)
			}
		}
		if gravity < 10 || tc < 2 || tc > 27 {
			pc = 0
		}

		var gases []Gas
		if pc > 0 {
			gases = generateAtmosphere(d, tc)
		}

		md := rollMiningDifficulty(d, diameter, easierMining)

		planets[pn-1] = Planet{
			Orbit:            pn,
			TemperatureClass: tc,
			PressureClass:    pc,
			Diameter:         diameter,
			Gravity:          gravity,
			MiningDifficulty: md,
			EconEfficiency:   100,
			Gases:            gases,
		}
	}

	return planets
}

func generateEarthLikePlanet(d *dice, orbit int) Planet {
	diameter := 11 + d.roll(3)
	gravity := 93 + d.roll(11) + d.roll(11) + d.roll(5)
	tc := 9 + d.roll(3)
	pc := 8 + d.roll(3)
	md := 208 + d.roll(11) + d.roll(11)

	gases := make([]Gas, 0, 4)
	used := 0

	if d.roll(3) == 1 {
		pct := d.roll(30)
		gases = append(gases, Gas{Gas: GasNH3, Percent: pct})
		used += pct
	}

	n2Index := len(gases)
	gases = append(gases, Gas{Gas: GasN2, Percent: 0})

	if d.roll(3) == 1 {
		pct := d.roll(30)
		gases = append(gases, Gas{Gas: GasCO2, Percent: pct})
		used += pct
	}

	o2Pct := d.roll(20) + 10
	gases = append(gases, Gas{Gas: GasO2, Percent: o2Pct})
	used += o2Pct

	gases[n2Index].Percent = 100 - used
	for i := range gases {
		gases[i].Slot = i + 1
	}

	return Planet{
		Orbit:            orbit,
		TemperatureClass: tc,
		PressureClass:    pc,
		Special:          1,
		Diameter:         diameter,
		Gravity:          gravity,
		MiningDifficulty: md,
		EconEfficiency:   100,
		Gases:            gases,
	}
}

func generateAtmosphere(d *dice, tc int) []Gas {
	first := clamp(100*tc/225, 1, 9)
	wanted := (d.roll(4) + d.roll(4)) / 2

	type pick struct {
		gas    int
		amount int
	}

	picked := make([]pick, 0, wanted)
	seen := make(map[int]bool, wanted)

	for len(picked) == 0 {
		for g := first; g <= first+4 && len(picked) < wanted; g++ {
			if seen[g] {
				continue
			}

			if g == GasHe {
				if d.roll(3) > 1 || tc > 5 {
					continue
				}
				picked = append(picked, pick{gas: g, amount: d.roll(20)})
				seen[g] = true
				continue
			}

			if d.roll(3) == 3 {
				continue
			}

			var amount int
			if g == GasO2 {
				amount = d.roll(50)
			} else {
				amount = d.roll(100)
			}
			picked = append(picked, pick{gas: g, amount: amount})
			seen[g] = true
		}
	}

	total := 0
	for _, p := range picked {
		total += p.amount
	}

	gases := make([]Gas, len(picked))
	sumPct := 0
	for i, p := range picked {
		pct := 100 * p.amount / total
		gases[i] = Gas{
			Slot:    i + 1,
			Gas:     p.gas,
			Percent: pct,
		}
		sumPct += pct
	}
	gases[0].Percent += 100 - sumPct

	return gases
}

func rollMiningDifficulty(d *dice, diameter int, easierMining bool) int {
	for {
		var bonus int
		if easierMining {
			bonus = d.roll(20) + d.roll(20)
		} else {
			bonus = d.roll(30) + d.roll(30)
		}

		md := (d.roll(3)+d.roll(3)+d.roll(3)-d.roll(4))*d.roll(diameter) + bonus
		if easierMining {
			if md >= 30 && md <= 1000 {
				return md
			}
		} else if md >= 40 && md <= 500 {
			return md * 11 / 5
		}
	}
}

func GenerateHomeTemplate(seed uint64, numPlanets int) (HomeTemplate, error) {
	if seed == 0 {
		return HomeTemplate{}, ErrSeedZero
	}
	if numPlanets < MinTemplatePlanets || numPlanets > MaxTemplatePlanets {
		return HomeTemplate{}, ErrTemplatePlanetsRange
	}

	return generateSingleHomeTemplate(newDice(seed), numPlanets), nil
}

func SystemPotential(planets []Planet) int {
	for _, p := range planets {
		if p.Special == 1 {
			return systemPotential(p, planets)
		}
	}
	return 0
}

func generateHomeSystemTemplates(d *dice) []HomeTemplate {
	templates := make([]HomeTemplate, 0, MaxTemplatePlanets-MinTemplatePlanets+1)

	for n := MinTemplatePlanets; n <= MaxTemplatePlanets; n++ {
		templates = append(templates, generateSingleHomeTemplate(d, n))
	}

	return templates
}

func generateSingleHomeTemplate(d *dice, n int) HomeTemplate {
	for {
		planets := generatePlanets(d, n, true, true)
		homeIdx := -1
		for i, p := range planets {
			if p.Special == 1 {
				homeIdx = i
				break
			}
		}
		if homeIdx < 0 {
			continue
		}

		potential := systemPotential(planets[homeIdx], planets)
		if potential > 53 && potential < 57 {
			return HomeTemplate{
				NumPlanets: n,
				Potential:  potential,
				Planets:    planets,
			}
		}
	}
}

func systemPotential(home Planet, planets []Planet) int {
	potential := 0
	for _, p := range planets {
		lsn := approximateLSN(home, p)
		potential += 20000 / ((3 + lsn) * (50 + p.MiningDifficulty))
	}
	return potential
}

func approximateLSN(home, p Planet) int {
	lsn := 2*abs(p.TemperatureClass-home.TemperatureClass) +
		2*abs(p.PressureClass-home.PressureClass) + 2

	homeGases := make(map[int]bool, len(home.Gases))
	for _, g := range home.Gases {
		if g.Gas > 0 && g.Percent > 0 {
			homeGases[g.Gas] = true
		}
	}

	hasO2 := false
	for _, g := range p.Gases {
		if g.Gas == 0 || g.Percent == 0 {
			continue
		}
		if g.Gas == GasO2 {
			hasO2 = true
		}
		if !homeGases[g.Gas] {
			lsn += 2
		}
	}

	if hasO2 {
		lsn -= 2
	}

	return lsn
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
