package grid

import "fmt"

const (
	Across = "across"
	Down   = "down"
)

type Slot struct {
	ID       int
	Row, Col int
	Dir      string
	Length   int
	Crosses  []Crossing
}

type Crossing struct {
	OtherSlot int
	Pos       int
	OtherPos  int
}

type Template struct {
	Name  string
	Rows  int
	Cols  int
	Cells [][]rune
	Slots []Slot
}

func Parse(name string, rows []string) (*Template, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty template")
	}
	cols := len([]rune(rows[0]))
	t := &Template{Name: name, Rows: len(rows), Cols: cols, Cells: make([][]rune, len(rows))}
	for r, line := range rows {
		rs := []rune(line)
		if len(rs) != cols {
			return nil, fmt.Errorf("row %d has %d columns, want %d", r, len(rs), cols)
		}
		t.Cells[r] = make([]rune, cols)
		for c, ch := range rs {
			if ch != '.' && ch != '#' {
				return nil, fmt.Errorf("invalid cell %q at %d,%d", ch, r, c)
			}
			t.Cells[r][c] = ch
		}
	}
	t.extractSlots()
	t.extractCrossings()
	return t, nil
}

func (t *Template) Fillable(r, c int) bool {
	return r >= 0 && r < t.Rows && c >= 0 && c < t.Cols && t.Cells[r][c] == '.'
}

func (t *Template) extractSlots() {
	var slots []Slot
	for r := 0; r < t.Rows; r++ {
		c := 0
		for c < t.Cols {
			for c < t.Cols && !t.Fillable(r, c) {
				c++
			}
			start := c
			for c < t.Cols && t.Fillable(r, c) {
				c++
			}
			if c-start >= 2 {
				slots = append(slots, Slot{ID: len(slots), Row: r, Col: start, Dir: Across, Length: c - start})
			}
		}
	}
	for c := 0; c < t.Cols; c++ {
		r := 0
		for r < t.Rows {
			for r < t.Rows && !t.Fillable(r, c) {
				r++
			}
			start := r
			for r < t.Rows && t.Fillable(r, c) {
				r++
			}
			if r-start >= 2 {
				slots = append(slots, Slot{ID: len(slots), Row: start, Col: c, Dir: Down, Length: r - start})
			}
		}
	}
	t.Slots = slots
}

func (t *Template) extractCrossings() {
	type ref struct {
		slot int
		pos  int
	}
	seen := make(map[[2]int][]ref)
	for i := range t.Slots {
		s := t.Slots[i]
		for p := 0; p < s.Length; p++ {
			r, c := s.Row, s.Col
			if s.Dir == Across {
				c += p
			} else {
				r += p
			}
			key := [2]int{r, c}
			for _, old := range seen[key] {
				if t.Slots[old.slot].Dir == s.Dir {
					continue
				}
				t.Slots[old.slot].Crosses = append(t.Slots[old.slot].Crosses, Crossing{OtherSlot: i, Pos: old.pos, OtherPos: p})
				t.Slots[i].Crosses = append(t.Slots[i].Crosses, Crossing{OtherSlot: old.slot, Pos: p, OtherPos: old.pos})
			}
			seen[key] = append(seen[key], ref{slot: i, pos: p})
		}
	}
}

func Templates(size int) []*Template {
	var raw []struct {
		name string
		rows []string
	}
	switch size {
	case 11:
		raw = templates11
	case 13:
		raw = templates13
	case 15:
		raw = templates15
	default:
		if size <= 11 {
			raw = templates11
		} else if size <= 13 {
			raw = templates13
		} else {
			raw = templates15
		}
	}
	out := make([]*Template, 0, len(raw))
	for _, r := range raw {
		t, err := Parse(r.name, r.rows)
		if err == nil {
			out = append(out, t)
		}
	}
	return out
}

var templates11 = []struct {
	name string
	rows []string
}{
	{"11-blocks-443", []string{
		"....#....#.",
		"....#....#.",
		"....#....#.",
		"....#....#.",
		"###########",
		"....#....#.",
		"....#....#.",
		"....#....#.",
		"....#....#.",
		"###########",
		"...#...#...",
	}},
	{"11-blocks-344", []string{
		"...#....#..",
		"...#....#..",
		"...#....#..",
		"###########",
		"....#....#.",
		"....#....#.",
		"....#....#.",
		"....#....#.",
		"###########",
		"....#...#..",
		"....#...#..",
	}},
}

var templates13 = []struct {
	name string
	rows []string
}{
	{"13-blocks-444", []string{
		"....#....#...",
		"....#....#...",
		"....#....#...",
		"....#....#...",
		"#############",
		"....#....#...",
		"....#....#...",
		"....#....#...",
		"....#....#...",
		"#############",
		"...#....#....",
		"...#....#....",
		"...#....#....",
	}},
	{"13-blocks-355", []string{
		"...#.....#...",
		"...#.....#...",
		"...#.....#...",
		"#############",
		".....#...#...",
		".....#...#...",
		".....#...#...",
		".....#...#...",
		".....#...#...",
		"#############",
		"...#....#....",
		"...#....#....",
		"...#....#....",
	}},
}

var templates15 = []struct {
	name string
	rows []string
}{
	{"15-blocks-555", []string{
		".....#....#....",
		".....#....#....",
		".....#....#....",
		".....#....#....",
		".....#....#....",
		"###############",
		"....#.....#....",
		"....#.....#....",
		"....#.....#....",
		"....#.....#....",
		"###############",
		"....#....#.....",
		"....#....#.....",
		"....#....#.....",
		"....#....#.....",
	}},
	{"15-blocks-4443", []string{
		"....#....#...#.",
		"....#....#...#.",
		"....#....#...#.",
		"....#....#...#.",
		"###############",
		"...#....#....#.",
		"...#....#....#.",
		"...#....#....#.",
		"###############",
		"....#...#....#.",
		"....#...#....#.",
		"....#...#....#.",
		"....#...#....#.",
		"###############",
		"..#....#....#..",
	}},
}
