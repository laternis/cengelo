package grid

import "testing"

func TestSlotExtraction(t *testing.T) {
	tpl, err := Parse("tiny", []string{
		"...",
		".#.",
		"...",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(tpl.Slots), 4; got != want {
		t.Fatalf("slot count=%d want %d", got, want)
	}
	for _, s := range tpl.Slots {
		if s.Length != 3 {
			t.Fatalf("slot %+v length want 3", s)
		}
	}
}

func TestCrossingMap(t *testing.T) {
	tpl, err := Parse("cross", []string{
		"..",
		"..",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(tpl.Slots), 4; got != want {
		t.Fatalf("slot count=%d want %d", got, want)
	}
	for _, s := range tpl.Slots {
		if got, want := len(s.Crosses), 2; got != want {
			t.Fatalf("slot %+v crosses=%d want %d", s, got, want)
		}
	}
	found := false
	for _, cr := range tpl.Slots[0].Crosses {
		if cr.OtherSlot == 2 && cr.Pos == 0 && cr.OtherPos == 0 {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing top-left crossing in %+v", tpl.Slots[0].Crosses)
	}
}
