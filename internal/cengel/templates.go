package cengel

import "strings"

type RawTemplate struct {
	Name string
	Rows []string
}

func Templates(size int) []*Layout {
	raw := RawTemplates(size)
	out := make([]*Layout, 0, len(raw))
	for _, rt := range raw {
		l, err := Parse(rt.Name, rt.Rows)
		if err == nil {
			out = append(out, l)
		}
	}
	return out
}

func TemplateByName(name string) (*Layout, bool) {
	for _, rt := range allRawTemplates() {
		if rt.Name == name {
			l, err := Parse(rt.Name, rt.Rows)
			return l, err == nil
		}
	}
	return nil, false
}

func RawTemplates(size int) []RawTemplate {
	switch {
	case size <= 11:
		return []RawTemplate{raw11()}
	case size <= 13:
		return []RawTemplate{raw13()}
	default:
		return []RawTemplate{raw15Image(), raw15()}
	}
}

func allRawTemplates() []RawTemplate {
	return []RawTemplate{raw11(), raw13(), raw15Image(), raw15()}
}

func raw11() RawTemplate {
	return RawTemplate{Name: "cengel-11", Rows: makeGrid(11, 11, map[[2]int]bool{}, []int{0, 5, 10}, []int{0, 5, 10})}
}

func raw13() RawTemplate {
	return RawTemplate{Name: "cengel-13", Rows: makeGrid(13, 13, map[[2]int]bool{}, []int{0, 5, 9}, []int{0, 5, 9})}
}

func raw15() RawTemplate {
	return RawTemplate{Name: "cengel-15", Rows: makeGrid(15, 15, map[[2]int]bool{}, []int{0, 5, 10}, []int{0, 5, 10})}
}

func raw15Image() RawTemplate {
	img := map[[2]int]bool{}
	for r := 11; r <= 14; r++ {
		for c := 11; c <= 14; c++ {
			img[[2]int{r, c}] = true
		}
	}
	return RawTemplate{Name: "cengel-15-image", Rows: makeGrid(15, 15, img, []int{0, 5, 10}, []int{0, 5, 10})}
}

func makeGrid(rows, cols int, image map[[2]int]bool, sepRows, sepCols []int) []string {
	sepR := map[int]bool{}
	sepC := map[int]bool{}
	for _, r := range sepRows {
		sepR[r] = true
	}
	for _, c := range sepCols {
		sepC[c] = true
	}
	cells := make([][]string, rows)
	for r := 0; r < rows; r++ {
		cells[r] = make([]string, cols)
		for c := 0; c < cols; c++ {
			switch {
			case image[[2]int{r, c}]:
				cells[r][c] = "IMG"
			case sepR[r] || sepC[c]:
				right := runLen(cells, rows, cols, image, sepR, sepC, r, c+1, 0, 1) >= 2
				down := runLen(cells, rows, cols, image, sepR, sepC, r+1, c, 1, 0) >= 2
				switch {
				case right && down:
					cells[r][c] = ">v"
				case right:
					cells[r][c] = ">"
				case down:
					cells[r][c] = "v"
				default:
					cells[r][c] = "#"
				}
			default:
				cells[r][c] = "_"
			}
		}
	}
	out := make([]string, rows)
	for r := range cells {
		out[r] = strings.Join(cells[r], " ")
	}
	return out
}

func runLen(_ [][]string, rows, cols int, image map[[2]int]bool, sepR, sepC map[int]bool, r, c, dr, dc int) int {
	n := 0
	for r >= 0 && r < rows && c >= 0 && c < cols {
		if image[[2]int{r, c}] || sepR[r] || sepC[c] {
			break
		}
		n++
		r += dr
		c += dc
	}
	return n
}
