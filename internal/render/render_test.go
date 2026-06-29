package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	generator "github.com/cengelo/generator"
	"github.com/cengelo/generator/internal/cengel"
)

func TestWriteHTMLSnapshotSmoke(t *testing.T) {
	p := &generator.CengelPuzzle{
		Rows: 2,
		Cols: 2,
		Cells: [][]generator.CengelCell{
			{{Kind: "clue"}, {Kind: "letter", Letter: "A"}},
			{{Kind: "image"}, {Kind: "image"}},
		},
		ClueCells: []generator.CengelClueCell{{
			Row: 0,
			Col: 0,
			Clues: []generator.CengelCellClue{
				{Text: "Kısa", Arrow: "right", TargetSlot: 0, Fits: true},
				{Text: "Aşağı", Arrow: "down", TargetSlot: 1, Fits: true},
			},
		}},
		Image: &cengel.Rect{Row: 1, Col: 0, Rows: 1, Cols: 2},
	}
	path := filepath.Join(t.TempDir(), "out.html")
	if err := WriteHTML(path, p, "photo.png", false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, want := range []string{`class="cell clue"`, "▶", "▼", `class="cell image"`, `src="photo.png"`, "answer key"} {
		if !strings.Contains(html, want) {
			t.Fatalf("html missing %q", want)
		}
	}
}
