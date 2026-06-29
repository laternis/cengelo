package generator

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cengelo/generator/internal/cengel"
	"github.com/cengelo/generator/internal/corpus"
	"github.com/cengelo/generator/internal/fill"
	"github.com/cengelo/generator/internal/grid"
)

type Puzzle struct {
	Rows    int      `json:"rows"`
	Cols    int      `json:"cols"`
	Grid    [][]rune `json:"grid"`
	Entries []Entry  `json:"entries"`
}

type Entry struct {
	Row    int    `json:"row"`
	Col    int    `json:"col"`
	Dir    string `json:"dir"`
	Answer string `json:"answer"`
	Clue   string `json:"clue"`
	Length int    `json:"length"`
}

type CengelPuzzle struct {
	Rows      int              `json:"rows"`
	Cols      int              `json:"cols"`
	Cells     [][]CengelCell   `json:"cells"`
	Slots     []CengelEntry    `json:"slots"`
	ClueCells []CengelClueCell `json:"clueCells"`
	Image     *cengel.Rect     `json:"image,omitempty"`
}

type CengelCell struct {
	Kind   string `json:"kind"`
	Letter string `json:"letter,omitempty"`
}

type CengelEntry struct {
	ID     int    `json:"id"`
	Row    int    `json:"row"`
	Col    int    `json:"col"`
	Dir    string `json:"dir"`
	Answer string `json:"answer"`
	Length int    `json:"length"`
	Clue   string `json:"clue"`
}

type CengelClueCell struct {
	Row   int              `json:"row"`
	Col   int              `json:"col"`
	Clues []CengelCellClue `json:"clues"`
}

type CengelCellClue struct {
	Text       string `json:"text"`
	Arrow      string `json:"arrow"`
	TargetSlot int    `json:"targetSlot"`
	Fits       bool   `json:"fits"`
}

type Generator struct {
	corpus *corpus.Corpus
}

func NewGenerator(ctx context.Context, dbURL string) (*Generator, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	c, err := corpus.Load(ctx, dbURL)
	if err != nil {
		return nil, err
	}
	return NewGeneratorFromCorpus(c), nil
}

func NewGeneratorFromCorpus(c *corpus.Corpus) *Generator {
	return &Generator{corpus: c}
}

func (g *Generator) Generate(ctx context.Context, size int, seed int64) (*Puzzle, error) {
	if g == nil || g.corpus == nil {
		return nil, errors.New("nil generator or corpus")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := capContext(ctx, 3*time.Second)
	defer cancel()

	templates := grid.Templates(size)
	s := fill.New(g.corpus, fill.NewRand(seed))
	res, err := s.Solve(ctx, templates)
	if err != nil {
		return nil, err
	}
	return puzzleFromResult(res), nil
}

func (g *Generator) GenerateCengel(ctx context.Context, templateName string, seed int64) (*CengelPuzzle, error) {
	if g == nil || g.corpus == nil {
		return nil, errors.New("nil generator or corpus")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := capContext(ctx, 3*time.Second)
	defer cancel()

	layouts := cengel.Templates(15)
	if templateName != "" {
		l, ok := cengel.TemplateByName(templateName)
		if !ok {
			return nil, fmt.Errorf("unknown cengel template %q", templateName)
		}
		layouts = []*cengel.Layout{l}
	}
	if len(layouts) == 0 {
		return nil, fill.ErrNoFill
	}
	gridTemplates := make([]*grid.Template, len(layouts))
	byName := map[string]*cengel.Layout{}
	for i, l := range layouts {
		gridTemplates[i] = l.ToGridTemplate()
		byName[l.Name] = l
	}
	s := fill.New(g.corpus, fill.NewRand(seed))
	res, err := s.Solve(ctx, gridTemplates)
	if err != nil {
		return nil, err
	}
	layout := byName[res.Template.Name]
	if layout == nil {
		return nil, errors.New("filled template has no cengel layout")
	}
	return cengelPuzzleFromResult(layout, res), nil
}

func capContext(parent context.Context, max time.Duration) (context.Context, context.CancelFunc) {
	now := time.Now()
	if dl, ok := parent.Deadline(); ok && time.Until(dl) <= max {
		return context.WithDeadline(parent, dl)
	}
	return context.WithDeadline(parent, now.Add(max))
}

func puzzleFromResult(res *fill.Result) *Puzzle {
	p := &Puzzle{
		Rows:    res.Template.Rows,
		Cols:    res.Template.Cols,
		Grid:    make([][]rune, res.Template.Rows),
		Entries: make([]Entry, 0, len(res.Placed)),
	}
	for r := 0; r < res.Template.Rows; r++ {
		p.Grid[r] = make([]rune, res.Template.Cols)
		for c := 0; c < res.Template.Cols; c++ {
			if res.Template.Cells[r][c] == '#' {
				p.Grid[r][c] = '#'
			}
		}
	}
	for _, pl := range res.Placed {
		sl := pl.Slot
		for i, ch := range pl.Word.Runes {
			r, c := sl.Row, sl.Col
			if sl.Dir == grid.Across {
				c += i
			} else {
				r += i
			}
			p.Grid[r][c] = ch
		}
		p.Entries = append(p.Entries, Entry{
			Row:    sl.Row,
			Col:    sl.Col,
			Dir:    sl.Dir,
			Answer: pl.Word.Answer,
			Clue:   pl.Word.Clue,
			Length: pl.Word.Length,
		})
	}
	return p
}

func cengelPuzzleFromResult(layout *cengel.Layout, res *fill.Result) *CengelPuzzle {
	p := &CengelPuzzle{
		Rows:      layout.Rows,
		Cols:      layout.Cols,
		Cells:     make([][]CengelCell, layout.Rows),
		Slots:     make([]CengelEntry, len(layout.Slots)),
		ClueCells: make([]CengelClueCell, len(layout.ClueCells)),
		Image:     layout.Image,
	}
	placedBySlot := map[int]fill.Placed{}
	for _, pl := range res.Placed {
		placedBySlot[pl.Slot.ID] = pl
	}
	for r := 0; r < layout.Rows; r++ {
		p.Cells[r] = make([]CengelCell, layout.Cols)
		for c := 0; c < layout.Cols; c++ {
			switch layout.Kind[r][c] {
			case cengel.Letter:
				p.Cells[r][c] = CengelCell{Kind: "letter"}
			case cengel.Clue:
				p.Cells[r][c] = CengelCell{Kind: "clue"}
			case cengel.Image:
				p.Cells[r][c] = CengelCell{Kind: "image"}
			default:
				p.Cells[r][c] = CengelCell{Kind: "empty"}
			}
		}
	}
	for slotID, s := range layout.Slots {
		placed := placedBySlot[slotID]
		word := placed.Word
		for i, idx := range s.CellIdx {
			r, c := idx/layout.Cols, idx%layout.Cols
			p.Cells[r][c].Letter = string(word.Runes[i])
		}
		clue, fits := BestFittingClue(word, clueBudget(layout, s.ClueCellID))
		p.Slots[slotID] = CengelEntry{
			ID:     slotID,
			Row:    s.Row,
			Col:    s.Col,
			Dir:    cengel.ArrowString(s.Dir),
			Answer: word.Answer,
			Length: word.Length,
			Clue:   clue,
		}
		cc := layout.ClueCells[s.ClueCellID]
		p.ClueCells[s.ClueCellID].Row = cc.Row
		p.ClueCells[s.ClueCellID].Col = cc.Col
		p.ClueCells[s.ClueCellID].Clues = append(p.ClueCells[s.ClueCellID].Clues, CengelCellClue{
			Text:       clue,
			Arrow:      cengel.ArrowString(s.Dir),
			TargetSlot: slotID,
			Fits:       fits,
		})
	}
	for i, cc := range layout.ClueCells {
		p.ClueCells[i].Row = cc.Row
		p.ClueCells[i].Col = cc.Col
	}
	return p
}

func clueBudget(layout *cengel.Layout, clueCellID int) int {
	if len(layout.ClueCells[clueCellID].Feeds) > 1 {
		return 22
	}
	return 38
}

func BestFittingClue(w corpus.Word, budget int) (string, bool) {
	if len(w.Clues) == 0 {
		if w.Clue != "" {
			return w.Clue, len([]rune(w.Clue)) <= budget*3
		}
		return w.Answer, false
	}
	bestShortest := w.Clues[0]
	for _, clue := range w.Clues {
		if len([]rune(clue.Text)) < len([]rune(bestShortest.Text)) {
			bestShortest = clue
		}
		if len([]rune(clue.Text)) <= budget {
			return clue.Text, true
		}
	}
	return bestShortest.Text, len([]rune(bestShortest.Text)) <= budget*3
}
