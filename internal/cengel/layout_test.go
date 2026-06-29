package cengel

import "testing"

func TestTemplateParsingAndArrowSlots(t *testing.T) {
	l, err := Parse("dual", []string{
		">v _ _",
		"_ # #",
		"_ # #",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Slots) != 2 {
		t.Fatalf("slots=%d want 2", len(l.Slots))
	}
	if l.Slots[0].Dir != Right || l.Slots[0].Row != 0 || l.Slots[0].Col != 1 || l.Slots[0].Len != 2 {
		t.Fatalf("bad across slot: %+v", l.Slots[0])
	}
	if l.Slots[1].Dir != Down || l.Slots[1].Row != 1 || l.Slots[1].Col != 0 || l.Slots[1].Len != 2 {
		t.Fatalf("bad down slot: %+v", l.Slots[1])
	}
	if len(l.ClueCells[0].Feeds) != 2 {
		t.Fatalf("feeds=%d want 2", len(l.ClueCells[0].Feeds))
	}
}

func TestValidationRejectsShortSlot(t *testing.T) {
	_, err := Parse("short", []string{"> _"})
	if err == nil {
		t.Fatal("expected short slot error")
	}
}

func TestValidationRejectsOrphanLetter(t *testing.T) {
	_, err := Parse("orphan", []string{
		"> _ _ #",
		"# # # _",
	})
	if err == nil {
		t.Fatal("expected orphan letter error")
	}
}

func TestValidationRejectsRunWithoutClue(t *testing.T) {
	_, err := Parse("missing", []string{
		"> _ _ # _ _",
		"v _ _ # # #",
		"_ _ _ # # #",
	})
	if err == nil {
		t.Fatal("expected missing run clue error")
	}
}

func TestShippedTemplatesValidateAndImage(t *testing.T) {
	for _, rt := range allRawTemplates() {
		l, err := Parse(rt.Name, rt.Rows)
		if err != nil {
			t.Fatalf("%s: %v", rt.Name, err)
		}
		for _, cc := range l.ClueCells {
			if len(cc.Feeds) > 2 {
				t.Fatalf("%s clue cell feeds too many: %+v", rt.Name, cc)
			}
		}
		if rt.Name == "cengel-15-image" && l.Image == nil {
			t.Fatalf("%s missing image rect", rt.Name)
		}
	}
}

func TestCrossingCorrectness(t *testing.T) {
	l, err := TemplateByName("cengel-11")
	if !err {
		t.Fatal("missing template")
	}
	if len(l.Crossings) == 0 {
		t.Fatal("no crossings")
	}
	for _, cr := range l.Crossings {
		a := l.Slots[cr.SlotA].CellIdx[cr.PosA]
		b := l.Slots[cr.SlotB].CellIdx[cr.PosB]
		if a != b {
			t.Fatalf("crossing cells differ: %+v", cr)
		}
		if l.Slots[cr.SlotA].Dir == l.Slots[cr.SlotB].Dir {
			t.Fatalf("same direction crossing: %+v", cr)
		}
	}
}
