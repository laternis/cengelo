package render

import (
	"fmt"
	"html"
	"os"
	"strings"

	generator "github.com/cengelo/generator"
)

func ASCII(p *generator.CengelPuzzle) string {
	var b strings.Builder
	for r := 0; r < p.Rows; r++ {
		for c := 0; c < p.Cols; c++ {
			cell := p.Cells[r][c]
			switch cell.Kind {
			case "letter":
				if cell.Letter == "" {
					b.WriteString(" . ")
				} else {
					b.WriteString(" " + cell.Letter + " ")
				}
			case "image":
				b.WriteString(" ▦ ")
			case "clue":
				b.WriteString("[?]")
			default:
				b.WriteString("   ")
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func WriteHTML(path string, p *generator.CengelPuzzle, imagePath string, solution bool) error {
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><style>
body{font-family:Arial,Helvetica,sans-serif;background:#f4f4f1;margin:24px;color:#222}
.toolbar{margin:0 0 12px;font-size:14px}
.grid{display:grid;grid-template-columns:repeat(`)
	b.WriteString(fmt.Sprint(p.Cols))
	b.WriteString(`,44px);grid-auto-rows:44px;border:1px solid #777;width:max-content;background:#777}
.cell{box-sizing:border-box;border:1px solid #777;background:#fff;position:relative;overflow:hidden}
.letter{display:flex;align-items:center;justify-content:center;font-size:24px;font-weight:700}
.letter span{visibility:hidden}.show .letter span,.solution .letter span{visibility:visible}
.clue{background:#d9d9d9;font-size:8.5px;line-height:1.05}
.half{height:50%;box-sizing:border-box;padding:2px 12px 1px 3px;position:relative;overflow:hidden}
.half+.half{border-top:1px solid #9a9a9a}
.arrow{position:absolute;right:2px;bottom:1px;font-size:12px;font-weight:700}
.down .arrow{right:3px;bottom:0}
.image{background:#ddd}
.image img{width:100%;height:100%;object-fit:cover;display:block}
.empty{background:#cfcfcf}
</style></head><body>`)
	b.WriteString(`<div class="toolbar"><label><input id="toggle" type="checkbox"`)
	if solution {
		b.WriteString(` checked`)
	}
	b.WriteString(`> answer key</label></div><div id="board" class="grid`)
	if solution {
		b.WriteString(` solution`)
	}
	b.WriteString(`">`)

	clues := map[[2]int][]generator.CengelCellClue{}
	for _, cc := range p.ClueCells {
		clues[[2]int{cc.Row, cc.Col}] = cc.Clues
	}
	imageRendered := false
	for r := 0; r < p.Rows; r++ {
		for c := 0; c < p.Cols; c++ {
			cell := p.Cells[r][c]
			if p.Image != nil && r >= p.Image.Row && r < p.Image.Row+p.Image.Rows && c >= p.Image.Col && c < p.Image.Col+p.Image.Cols {
				if imageRendered {
					continue
				}
				imageRendered = true
				b.WriteString(`<div class="cell image" style="grid-row:`)
				b.WriteString(fmt.Sprintf("%d / span %d;grid-column:%d / span %d", p.Image.Row+1, p.Image.Rows, p.Image.Col+1, p.Image.Cols))
				b.WriteString(`">`)
				if imagePath != "" {
					b.WriteString(`<img src="`)
					b.WriteString(html.EscapeString(imagePath))
					b.WriteString(`" alt="">`)
				}
				b.WriteString(`</div>`)
				continue
			}
			switch cell.Kind {
			case "letter":
				b.WriteString(`<div class="cell letter"><span>`)
				b.WriteString(html.EscapeString(cell.Letter))
				b.WriteString(`</span></div>`)
			case "clue":
				b.WriteString(`<div class="cell clue">`)
				writeClues(&b, clues[[2]int{r, c}])
				b.WriteString(`</div>`)
			case "image":
			default:
				b.WriteString(`<div class="cell empty"></div>`)
			}
		}
	}
	b.WriteString(`</div><script>
const t=document.getElementById('toggle'),b=document.getElementById('board');
t.addEventListener('change',()=>b.classList.toggle('show',t.checked));
</script></body></html>`)
	return os.WriteFile(path, []byte(b.String()), 0644)
}

func writeClues(b *strings.Builder, clues []generator.CengelCellClue) {
	if len(clues) == 0 {
		b.WriteString(`<div class="half"></div>`)
		return
	}
	for _, clue := range clues {
		cls := "half"
		glyph := "▶"
		if clue.Arrow == "down" {
			cls += " down"
			glyph = "▼"
		}
		b.WriteString(`<div class="`)
		b.WriteString(cls)
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(clue.Text))
		b.WriteString(`<span class="arrow">`)
		b.WriteString(glyph)
		b.WriteString(`</span></div>`)
	}
}
