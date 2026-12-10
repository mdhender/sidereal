package behaviour

// The species configuration every behaviour game is set up from, read as
// fh's `create species` reads the C engine's species.cfg text format.

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// MaxSpecies is the most species a configuration file may hold.
const MaxSpecies = 100

// SpeciesConfig is one species a gamemaster adds to a game: its names, its
// starting tech levels, and optional experimental overrides.
type SpeciesConfig struct {
	Email     string
	Name      string
	Homeworld string
	GovtName  string
	GovtType  string
	ML        int
	GV        int
	LS        int
	BI        int
	// Experimental holds values that raise the species' starting state above
	// the normal one. The text format never sets them.
	Experimental Experimental
}

// Experimental holds the experimental overrides of a species. A zero value
// leaves the normal starting value alone.
type Experimental struct {
	EconUnits   int
	MakeBridges bool
	MABase      int
	MIBase      int
	ShipYards   int
	TechBI      int
	TechGV      int
	TechLS      int
	TechMA      int
	TechMI      int
	TechML      int
}

// ReadSpecies reads a species configuration file in the key-value text
// format of the C engine's examples/species.cfg.
func ReadSpecies(name string) ([]*SpeciesConfig, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readSpeciesText(f)
}

// readSpeciesText reads the text format: lines of "key value", where the
// key "species" starts a new species and "#" starts a comment.
func readSpeciesText(r io.Reader) ([]*SpeciesConfig, error) {
	var out []*SpeciesConfig
	var curr *SpeciesConfig
	br := bufio.NewReader(r)
	for line := 1; ; line++ {
		key, value, hasValue, ok := readConfigLine(br)
		if !ok {
			return out, nil
		}
		tech := func(dst *int) error {
			v := 0
			if hasValue {
				v = atoi(value)
				if v < 1 || 15 < v {
					return fmt.Errorf("%d: key %s: value must be between 1 and 15", line, key)
				}
			}
			*dst = v
			return nil
		}
		var err error
		switch {
		case key == "":
		case key == "species":
			curr = &SpeciesConfig{}
			out = append(out, curr)
		case curr == nil:
			err = fmt.Errorf("%d: key %s: found key outside of section", line, key)
		case key == "bi":
			err = tech(&curr.BI)
		case key == "gv":
			err = tech(&curr.GV)
		case key == "ls":
			err = tech(&curr.LS)
		case key == "ml":
			err = tech(&curr.ML)
		case key == "email":
			curr.Email = value
		case key == "govtname":
			curr.GovtName = value
		case key == "govttype":
			curr.GovtType = value
		case key == "homeworld":
			curr.Homeworld = value
		case key == "name":
			curr.Name = value
		default:
			err = fmt.Errorf("%d: key %s: unknown key", line, key)
		}
		if err != nil {
			return nil, err
		}
		if len(out) > MaxSpecies {
			return nil, fmt.Errorf("too many species (expect 0..%d)", MaxSpecies)
		}
	}
}

// readConfigLine reads one line of the text format and splits it at its
// first space into key and value. Characters that are not printable ASCII,
// and the characters " \ & < > ! and comma, become spaces; leading and
// trailing spaces are dropped and runs of spaces become one. A "#" ends the
// line. At most 126 characters of a line are kept. ok is false at the end of
// the input.
func readConfigLine(br *bufio.Reader) (key, value string, hasValue, ok bool) {
	const maxLen = 126
	var buf []byte
	c, err := br.ReadByte()
	if err != nil {
		return "", "", false, false
	}
	for ; err == nil && c != '#' && c != '\n'; c, err = br.ReadByte() {
		if c < 33 || c > 126 || strings.IndexByte("\"\\&<>!,", c) >= 0 {
			c = ' '
		}
		if c == ' ' && (len(buf) == 0 || buf[len(buf)-1] == ' ') {
			continue
		}
		if len(buf) < maxLen {
			buf = append(buf, c)
		}
	}
	for err == nil && c != '\n' {
		c, err = br.ReadByte()
	}
	line := strings.TrimRight(string(buf), " ")
	key, value, hasValue = strings.Cut(line, " ")
	return key, value, hasValue, true
}

// atoi converts like C's atoi: leading spaces, an optional sign, then
// digits up to the first non-digit; 0 when there are none.
func atoi(s string) int {
	s = strings.TrimLeft(s, " \t\n\v\f\r")
	sign := 1
	if s != "" && (s[0] == '+' || s[0] == '-') {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	}
	n := 0
	for i := 0; i < len(s) && '0' <= s[i] && s[i] <= '9'; i++ {
		n = n*10 + int(s[i]-'0')
	}
	return sign * n
}
