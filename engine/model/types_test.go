package model

import (
	"slices"
	"testing"
)

// TestSpeciesLogf checks that Logf appends formatted text to the log.
func TestSpeciesLogf(t *testing.T) {
	sp := &Species{Log: []byte("a\n")}
	sp.Logf("b %d\n", 2)
	sp.Logf("c")
	if got, want := string(sp.Log), "a\nb 2\nc"; got != want {
		t.Errorf("Log = %q, want %q", got, want)
	}
}

func TestWorldRecordVisitAndContact(t *testing.T) {
	sys := &System{X: 3, Y: 4, Z: 5}
	sp := &Species{ID: 2}
	w := &World{
		Systems: []*System{sys},
		Species: []*Species{sp},
	}

	w.RecordVisit(sys, 2, VisitJump)
	w.RecordVisit(sys, 2, VisitMove) // already visited: must do nothing
	if !ContactBit(sys.VisitedBy, 1) {
		t.Fatal("expected VisitedBy bit to be set for species 2")
	}
	wantVisits := []SystemVisit{{Species: 2, X: 3, Y: 4, Z: 5, Source: VisitJump}}
	if !slices.Equal(w.SystemVisits, wantVisits) {
		t.Fatalf("SystemVisits = %+v, want %+v", w.SystemVisits, wantVisits)
	}

	w.RecordContact(sp, 5, ContactSector)
	w.RecordContact(sp, 5, ContactCombat) // already met: must do nothing
	if !ContactBit(sp.Contact, 4) {
		t.Fatal("expected Contact bit to be set for species 5")
	}
	wantContacts := []SpeciesContact{{Species: 2, Contact: 5, Source: ContactSector}}
	if !slices.Equal(w.SpeciesContacts, wantContacts) {
		t.Fatalf("SpeciesContacts = %+v, want %+v", w.SpeciesContacts, wantContacts)
	}

	cloned := w.Clone()
	cloned.SystemVisits[0].Source = VisitOrder
	cloned.SpeciesContacts[0].Source = ContactCombat
	if w.SystemVisits[0].Source != VisitJump || w.SpeciesContacts[0].Source != ContactSector {
		t.Fatal("Clone aliased SystemVisits or SpeciesContacts")
	}
}
