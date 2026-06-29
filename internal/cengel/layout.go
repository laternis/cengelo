package cengel

import (
	"fmt"
	"strings"

	"github.com/cengelo/generator/internal/grid"
)

type CellKind int

const (
	Letter CellKind = iota
	Clue
	Image
	Empty
)

type Arrow int

const (
	Right Arrow = iota
	Down
)

type SlotRef struct {
	SlotIdx int   `json:"slotIdx"`
	Arrow   Arrow `json:"arrow"`
}

type ClueCell struct {
	Row   int       `json:"row"`
	Col   int       `json:"col"`
	Feeds []SlotRef `json:"feeds"`
}

type Slot struct {
	Row        int   `json:"row"`
	Col        int   `json:"col"`
	Dir        Arrow `json:"dir"`
	Len        int   `json:"len"`
	CellIdx    []int `json:"cellIdx"`
	ClueCellID int   `json:"clueCellId"`
}

type Rect struct {
	Row  int `json:"row"`
	Col  int `json:"col"`
	Rows int `json:"rows"`
	Cols int `json:"cols"`
}

type Crossing struct {
	SlotA int `json:"slotA"`
	PosA  int `json:"posA"`
	SlotB int `json:"slotB"`
	PosB  int `json:"posB"`
}

type Layout struct {
	Name      string       `json:"name"`
	Rows      int          `json:"rows"`
	Cols      int          `json:"cols"`
	Kind      [][]CellKind `json:"kind"`
	Slots     []Slot       `json:"slots"`
	ClueCells []ClueCell   `json:"clueCells"`
	Image     *Rect        `json:"image,omitempty"`
	Crossings []Crossing   `json:"crossings"`
}

func Parse(name string, rows []string) (*Layout, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty template")
	}
	tokens := make([][]string, len(rows))
	cols := -1
	for r, row := range rows {
		tokens[r] = strings.Fields(row)
		if cols < 0 {
			cols = len(tokens[r])
		}
		if len(tokens[r]) != cols {
			return nil, fmt.Errorf("row %d has %d cols, want %d", r, len(tokens[r]), cols)
		}
	}
	l := &Layout{Name: name, Rows: len(rows), Cols: cols, Kind: make([][]CellKind, len(rows))}
	clueID := map[int]int{}
	for r := range tokens {
		l.Kind[r] = make([]CellKind, cols)
		for c, tok := range tokens[r] {
			switch tok {
			case "_":
				l.Kind[r][c] = Letter
			case "IMG":
				l.Kind[r][c] = Image
			case "#":
				l.Kind[r][c] = Empty
			case ">", "v", ">v":
				l.Kind[r][c] = Clue
				clueID[l.idx(r, c)] = len(l.ClueCells)
				l.ClueCells = append(l.ClueCells, ClueCell{Row: r, Col: c})
			default:
				return nil, fmt.Errorf("invalid token %q at %d,%d", tok, r, c)
			}
		}
	}
	for r := range tokens {
		for c, tok := range tokens[r] {
			if tok == ">" || tok == ">v" {
				if err := l.addSlot(clueID[l.idx(r, c)], Right); err != nil {
					return nil, err
				}
			}
			if tok == "v" || tok == ">v" {
				if err := l.addSlot(clueID[l.idx(r, c)], Down); err != nil {
					return nil, err
				}
			}
		}
	}
	l.computeCrossings()
	l.detectImage()
	if err := l.Validate(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Layout) addSlot(clueCellID int, dir Arrow) error {
	cc := l.ClueCells[clueCellID]
	r, c := cc.Row, cc.Col
	if dir == Right {
		c++
	} else {
		r++
	}
	if !l.isLetter(r, c) {
		return fmt.Errorf("clue cell %d,%d arrow %v does not start on a letter", cc.Row, cc.Col, dir)
	}
	startR, startC := r, c
	var cells []int
	for l.isLetter(r, c) {
		cells = append(cells, l.idx(r, c))
		if dir == Right {
			c++
		} else {
			r++
		}
	}
	if len(cells) < 2 {
		return fmt.Errorf("slot from clue %d,%d has length %d", cc.Row, cc.Col, len(cells))
	}
	slotIdx := len(l.Slots)
	l.Slots = append(l.Slots, Slot{Row: startR, Col: startC, Dir: dir, Len: len(cells), CellIdx: cells, ClueCellID: clueCellID})
	l.ClueCells[clueCellID].Feeds = append(l.ClueCells[clueCellID].Feeds, SlotRef{SlotIdx: slotIdx, Arrow: dir})
	return nil
}

func (l *Layout) Validate() error {
	for i, cc := range l.ClueCells {
		if len(cc.Feeds) > 2 {
			return fmt.Errorf("clue cell %d feeds %d slots", i, len(cc.Feeds))
		}
		seen := map[Arrow]bool{}
		for _, f := range cc.Feeds {
			if seen[f.Arrow] {
				return fmt.Errorf("clue cell %d repeats arrow %v", i, f.Arrow)
			}
			seen[f.Arrow] = true
		}
	}
	covered := map[int]int{}
	for _, s := range l.Slots {
		if s.Len < 2 {
			return fmt.Errorf("slot at %d,%d too short", s.Row, s.Col)
		}
		for _, idx := range s.CellIdx {
			covered[idx]++
		}
	}
	for r := 0; r < l.Rows; r++ {
		for c := 0; c < l.Cols; c++ {
			if l.Kind[r][c] == Letter && covered[l.idx(r, c)] == 0 {
				return fmt.Errorf("orphan letter at %d,%d", r, c)
			}
		}
	}
	if err := l.validateRuns(Right); err != nil {
		return err
	}
	if err := l.validateRuns(Down); err != nil {
		return err
	}
	return nil
}

func (l *Layout) validateRuns(dir Arrow) error {
	if dir == Right {
		for r := 0; r < l.Rows; r++ {
			for c := 0; c < l.Cols; {
				if !l.isLetter(r, c) {
					c++
					continue
				}
				start := c
				for c < l.Cols && l.isLetter(r, c) {
					c++
				}
				if c-start >= 2 && !l.hasIntro(r, start, dir) {
					return fmt.Errorf("across run at %d,%d lacks clue", r, start)
				}
			}
		}
		return nil
	}
	for c := 0; c < l.Cols; c++ {
		for r := 0; r < l.Rows; {
			if !l.isLetter(r, c) {
				r++
				continue
			}
			start := r
			for r < l.Rows && l.isLetter(r, c) {
				r++
			}
			if r-start >= 2 && !l.hasIntro(start, c, dir) {
				return fmt.Errorf("down run at %d,%d lacks clue", start, c)
			}
		}
	}
	return nil
}

func (l *Layout) hasIntro(r, c int, dir Arrow) bool {
	cr, cc := r, c
	if dir == Right {
		cc--
	} else {
		cr--
	}
	if cr < 0 || cc < 0 || cr >= l.Rows || cc >= l.Cols || l.Kind[cr][cc] != Clue {
		return false
	}
	for _, clue := range l.ClueCells {
		if clue.Row != cr || clue.Col != cc {
			continue
		}
		for _, f := range clue.Feeds {
			if f.Arrow == dir {
				return true
			}
		}
	}
	return false
}

func (l *Layout) computeCrossings() {
	type ref struct {
		slot int
		pos  int
	}
	seen := map[int]ref{}
	for si, s := range l.Slots {
		for pos, idx := range s.CellIdx {
			if old, ok := seen[idx]; ok {
				l.Crossings = append(l.Crossings, Crossing{SlotA: old.slot, PosA: old.pos, SlotB: si, PosB: pos})
			} else {
				seen[idx] = ref{slot: si, pos: pos}
			}
		}
	}
}

func (l *Layout) ToGridTemplate() *grid.Template {
	t := &grid.Template{Name: l.Name, Rows: l.Rows, Cols: l.Cols, Cells: make([][]rune, l.Rows), Slots: make([]grid.Slot, len(l.Slots))}
	for r := 0; r < l.Rows; r++ {
		t.Cells[r] = make([]rune, l.Cols)
		for c := 0; c < l.Cols; c++ {
			if l.Kind[r][c] == Letter {
				t.Cells[r][c] = '.'
			} else {
				t.Cells[r][c] = '#'
			}
		}
	}
	for i, s := range l.Slots {
		dir := grid.Across
		if s.Dir == Down {
			dir = grid.Down
		}
		t.Slots[i] = grid.Slot{ID: i, Row: s.Row, Col: s.Col, Dir: dir, Length: s.Len}
	}
	for _, cr := range l.Crossings {
		t.Slots[cr.SlotA].Crosses = append(t.Slots[cr.SlotA].Crosses, grid.Crossing{OtherSlot: cr.SlotB, Pos: cr.PosA, OtherPos: cr.PosB})
		t.Slots[cr.SlotB].Crosses = append(t.Slots[cr.SlotB].Crosses, grid.Crossing{OtherSlot: cr.SlotA, Pos: cr.PosB, OtherPos: cr.PosA})
	}
	return t
}

func (l *Layout) isLetter(r, c int) bool {
	return r >= 0 && r < l.Rows && c >= 0 && c < l.Cols && l.Kind[r][c] == Letter
}

func (l *Layout) idx(r, c int) int {
	return r*l.Cols + c
}

func (l *Layout) detectImage() {
	minR, minC, maxR, maxC := l.Rows, l.Cols, -1, -1
	for r := 0; r < l.Rows; r++ {
		for c := 0; c < l.Cols; c++ {
			if l.Kind[r][c] == Image {
				if r < minR {
					minR = r
				}
				if c < minC {
					minC = c
				}
				if r > maxR {
					maxR = r
				}
				if c > maxC {
					maxC = c
				}
			}
		}
	}
	if maxR >= 0 {
		l.Image = &Rect{Row: minR, Col: minC, Rows: maxR - minR + 1, Cols: maxC - minC + 1}
	}
}

func ArrowString(a Arrow) string {
	if a == Down {
		return "down"
	}
	return "right"
}
