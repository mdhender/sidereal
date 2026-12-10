package model

import (
	"fmt"
	"maps"
	"slices"
)

// Galaxy holds the cluster-wide scalars the renderer needs.
type Galaxy struct {
	TurnNumber  int
	NumSpecies  int
	DNumSpecies int
	Radius      int
}

// Planet is one orbit within a star system.
type Planet struct {
	System           *System // owning system (resolved when the World is built)
	Orbit            int     // planet number within the system (1-based)
	TemperatureClass int
	PressureClass    int
	Special          int
	Gas              [4]int
	GasPercent       [4]int
	Diameter         int
	Gravity          int
	MiningDifficulty int // times 100 (the C "base" value, e.g. 206 -> MD 2.06)
	MdIncrease       int
	EconEfficiency   int
	Message          int
}

// System is a star system at a fixed set of coordinates.
type System struct {
	X, Y, Z    int
	Type       int // star type code; informational only for the renderer
	Color      int
	Size       int
	HomeSystem bool
	WormHere   bool
	WormX      int
	WormY      int
	WormZ      int
	Message    int
	VisitedBy  [NumContactWords]uint32
	Planets    []*Planet // ordered by orbit
}

// Nampla is a named planet: a species' home world or a colony.
type Nampla struct {
	Name         string
	X, Y, Z, PN  int
	Status       int
	Hiding       int
	Hidden       int
	SiegeEff     int
	Shipyards    int
	IUsNeeded    int
	AUsNeeded    int
	AutoIUs      int
	AutoAUs      int
	IUsToInstall int
	AUsToInstall int
	MiBase       int
	MaBase       int
	PopUnits     int
	ItemQuantity [MaxItems]int
	UseOnAmbush  int
	Message      int
	Special      int

	Planet *Planet // the planet this colony sits on (resolved when built)
}

// Ship is a single vessel owned by a species.
type Ship struct {
	Name                string
	X, Y, Z, PN         int
	Status              int
	ShipType            int
	DestX, DestY, DestZ int
	JustJumped          int
	ArrivedViaWormhole  int
	Class               int
	Tonnage             int
	ItemQuantity        [MaxItems]int
	Age                 int
	RemainingCost       int
	LoadingPoint        int
	UnloadingPoint      int
	Special             int
}

// Species is one player's complete state.
type Species struct {
	ID               int // species number (1-based)
	Name             string
	GovtName         string
	GovtType         string
	X, Y, Z, PN      int
	RequiredGas      int
	RequiredGasMin   int
	RequiredGasMax   int
	NeutralGas       [6]int
	PoisonGas        [6]int
	AutoOrders       bool
	TechLevel        [6]int
	InitTechLevel    [6]int
	TechKnowledge    [6]int
	TechEps          [6]int
	HpOriginalBase   int
	EconUnits        int
	FleetCost        int
	FleetPercentCost int
	Contact          [NumContactWords]uint32
	Ally             [NumContactWords]uint32
	Enemy            [NumContactWords]uint32
	NumNamplas       int
	NumShips         int
	Namplas          []*Nampla
	Ships            []*Ship

	// Log is the accumulated event log (spNN.log) for the current turn,
	// carried verbatim through ingest and prepended to the turn report.
	Log []byte
}

// Logf appends a formatted line (or fragment) to the species' event log for
// the turn. Phases write every log entry through it, so what they emit is
// what the report prepends.
func (sp *Species) Logf(format string, args ...any) {
	sp.Log = fmt.Appendf(sp.Log, format, args...)
}

// Location is a (species, coordinates) entry from the locations index, used by
// the report's "Aliens at ..." section.
type Location struct {
	S       int
	X, Y, Z int
}

// Transaction is an interspecies transaction: an event one phase records
// for a later phase of the same turn to act on, such as a siege or the
// economic units looted from a colony.
type Transaction struct {
	Type             int
	Donor, Recipient int // species numbers
	Value            int
	X, Y, Z, PN      int
	Number1          int
	Name1            string
	Number2          int
	Name2            string
	Number3          int
	Name3            string
}

// VisitSource records how a species first visited a star system.
type VisitSource string

const (
	VisitSetup    VisitSource = "setup"
	VisitJump     VisitSource = "jump"
	VisitMishap   VisitSource = "mishap"
	VisitMove     VisitSource = "move"
	VisitWormhole VisitSource = "wormhole"
	VisitOrder    VisitSource = "visited"
	VisitName     VisitSource = "name"
)

// ContactSource records how a species first met another species.
type ContactSource string

const (
	ContactSector ContactSource = "sector"
	ContactCombat ContactSource = "combat"
)

// SystemVisit records a species' first visit to a star system during the turn.
type SystemVisit struct {
	Species int // 1-based species number
	X, Y, Z int
	Source  VisitSource
}

// SpeciesContact records a species' first contact with another species during
// the turn.
type SpeciesContact struct {
	Species int // 1-based species number
	Contact int // 1-based contacted species number
	Source  ContactSource
}

// World is the complete game state assembled in memory for rendering.
type World struct {
	Galaxy    Galaxy
	Systems   []*System
	Species   []*Species
	Locations []Location
	// Transactions are the interspecies transactions (fhc's
	// interspecies.dat).
	Transactions []Transaction
	// Messages holds the text of the messages species have sent, keyed by
	// the message number their MessageToSpecies transaction carries (fhc's
	// m<number>.msg files, which it never deletes). A new message must not
	// reuse a number.
	Messages map[int]string
	// HomeSystemTemplates holds the planets a new species' home system gets,
	// keyed by the number of planets in the system (3 to 9): fhc's
	// homesystem<N>.dat files. Each planet's Orbit is set and its System is
	// nil. Setup uses them; turns do not.
	HomeSystemTemplates map[int][]*Planet
	// SystemVisits holds the first-time system visit events recorded during
	// the current turn.
	SystemVisits []SystemVisit
	// SpeciesContacts holds the first-time species contact events recorded
	// during the current turn.
	SpeciesContacts []SpeciesContact
}

// RecordVisit marks s as visited by speciesNumber (1-based) and appends a
// SystemVisit event if the bit was not already set.
func (w *World) RecordVisit(s *System, speciesNumber int, source VisitSource) {
	if s == nil || ContactBit(s.VisitedBy, speciesNumber-1) {
		return
	}
	SetSpeciesBit(&s.VisitedBy, speciesNumber)
	w.SystemVisits = append(w.SystemVisits, SystemVisit{
		Species: speciesNumber,
		X:       s.X,
		Y:       s.Y,
		Z:       s.Z,
		Source:  source,
	})
}

// RecordContact marks contactNumber (1-based) as met by sp and appends a
// SpeciesContact event if the bit was not already set.
func (w *World) RecordContact(sp *Species, contactNumber int, source ContactSource) {
	if sp == nil || ContactBit(sp.Contact, contactNumber-1) {
		return
	}
	SetSpeciesBit(&sp.Contact, contactNumber)
	w.SpeciesContacts = append(w.SpeciesContacts, SpeciesContact{
		Species: sp.ID,
		Contact: contactNumber,
		Source:  source,
	})
}

// Resolve links cross-references that are derived rather than stored: each
// nampla's owning planet and (implicitly) each species' home planet. Call it
// once after loading or building a World.
func (w *World) Resolve() {
	index := make(map[[3]int]*System, len(w.Systems))
	for _, s := range w.Systems {
		index[[3]int{s.X, s.Y, s.Z}] = s
	}
	for _, sp := range w.Species {
		for _, np := range sp.Namplas {
			np.Planet = planetAt(index, np.X, np.Y, np.Z, np.PN)
		}
	}
}

// planetAt returns the planet at the given coordinates and orbit, or nil.
func planetAt(index map[[3]int]*System, x, y, z, orbit int) *Planet {
	s := index[[3]int{x, y, z}]
	if s == nil {
		return nil
	}
	for _, p := range s.Planets {
		if p.Orbit == orbit {
			return p
		}
	}
	return nil
}

// SpeciesByNumber returns the species with the given 1-based number, or nil.
func (w *World) SpeciesByNumber(n int) *Species {
	for _, sp := range w.Species {
		if sp.ID == n {
			return sp
		}
	}
	return nil
}

// HomePlanet returns the species' home planet (the planet of its first nampla),
// mirroring the C engine's planet_base[nampla1_base[0].planet_index].
func (s *Species) HomePlanet() *Planet {
	if len(s.Namplas) == 0 {
		return nil
	}
	return s.Namplas[0].Planet
}

// ContactBit reports whether the given 0-based species index bit is set in a
// contact/ally/enemy bitfield.
func ContactBit(bits [NumContactWords]uint32, spIndex int) bool {
	return bits[spIndex/32]&(uint32(1)<<(uint(spIndex)%32)) != 0
}

// SetSpeciesBit sets the bit for a 1-based species number in a bitfield.
func SetSpeciesBit(bits *[NumContactWords]uint32, speciesNumber int) {
	idx := speciesNumber - 1
	bits[idx/32] |= uint32(1) << (uint(idx) % 32)
}

// Clone returns a deep copy of w that shares no pointers with it, with its
// cross-references resolved.
func (w *World) Clone() *World {
	c := *w
	c.Systems = make([]*System, len(w.Systems))
	for i, s := range w.Systems {
		cs := *s
		cs.Planets = make([]*Planet, len(s.Planets))
		for j, p := range s.Planets {
			cp := *p
			cp.System = &cs
			cs.Planets[j] = &cp
		}
		c.Systems[i] = &cs
	}
	c.Species = make([]*Species, len(w.Species))
	for i, sp := range w.Species {
		csp := *sp
		csp.Namplas = make([]*Nampla, len(sp.Namplas))
		for j, np := range sp.Namplas {
			cnp := *np
			csp.Namplas[j] = &cnp
		}
		csp.Ships = make([]*Ship, len(sp.Ships))
		for j, sh := range sp.Ships {
			csh := *sh
			csp.Ships[j] = &csh
		}
		csp.Log = slices.Clone(sp.Log)
		c.Species[i] = &csp
	}
	c.Locations = slices.Clone(w.Locations)
	c.Transactions = slices.Clone(w.Transactions)
	c.Messages = maps.Clone(w.Messages)
	c.SystemVisits = slices.Clone(w.SystemVisits)
	c.SpeciesContacts = slices.Clone(w.SpeciesContacts)
	if w.HomeSystemTemplates != nil {
		c.HomeSystemTemplates = make(map[int][]*Planet, len(w.HomeSystemTemplates))
		for n, planets := range w.HomeSystemTemplates {
			cps := make([]*Planet, len(planets))
			for j, p := range planets {
				cp := *p
				cps[j] = &cp
			}
			c.HomeSystemTemplates[n] = cps
		}
	}
	c.Resolve()
	return &c
}
