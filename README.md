# Çengelo Generator

Fast Go crossword and çengel/arrowword puzzle generator for `github.com/cengelo/generator`.

## Run

```bash
go mod tidy
go test ./...
go test -bench=BenchmarkGenerate -benchmem ./...
go run ./cmd/gen -size 11 -db postgres://cengelo:cengelo@localhost:15432/cengelo
go run ./cmd/gen -format=cengel -size 15 -html=out.html -image=photo.png
```

The CLI loads the eligible corpus from Postgres, generates one puzzle, prints an ASCII
debug grid, then prints JSON. With `-format=cengel -html=out.html`, it writes a
self-contained HTML/SVG-style çengel board with gray clue cells, arrows, optional image,
and an answer-key toggle.

## Public API

```go
gen, err := generator.NewGenerator(ctx, dbURL)
puzzle, err := gen.Generate(ctx, 13, 0)
cengel, err := gen.GenerateCengel(ctx, "cengel-15-image", 0)
```

`Generate` accepts 11, 13, or 15-ish sizes, uses the caller context, and also enforces
a three-second maximum generation budget internally.

`GenerateCengel` fills a named arrowword template. Shipped template names are
`cengel-11`, `cengel-13`, `cengel-15`, and `cengel-15-image`.

## Algorithm

- `internal/corpus` loads every word that has at least one clue with `weight >= 1`,
  chooses the highest-weight clue, buckets words by rune length, and builds
  `posCharIndex[length][pos][rune] -> bitset`.
- `internal/grid` parses hardcoded templates where `.` is fillable and `#` is blocked,
  extracts across/down slots, and precomputes crossing maps.
- `internal/cengel` parses arrowword token templates (`_`, `>`, `v`, `>v`, `IMG`, `#`),
  derives every slot from its introducing clue-cell arrow, validates no orphan letters or
  missing run clues, and adapts the layout to the same fill solver.
- `internal/fill` uses CSP backtracking with MRV slot selection, crossing degree
  tie-breaks, score-weighted randomized value ordering, LCV scoring, forward checking,
  and an explicit undo trail for domain restoration.
- `internal/render` writes debugging ASCII and self-contained HTML for çengel puzzles.
- Domains are `[]uint64` bitsets over each length bucket. Letter propagation is a bitset
  intersection against the precomputed position/rune index.
- Duplicate answers are forbidden per puzzle.

## Tests

The unit suite covers:

- template slot extraction
- crossing-map correctness
- bitset position/rune filtering
- MRV selection
- undo/backtrack domain restoration
- public generation for 11x11, 13x13, and 15x15 under three seconds
- variety for `seed=0`
- çengel template parsing, arrow-to-slot derivation, validation rules, crossing
  correctness, clue fitting, speed, variety, and HTML snapshot smoke coverage

The generator tests use a deterministic in-memory synthetic corpus so they do not require
Postgres. The CLI and `NewGenerator` use the real database.

## Measured Timings

Measured with:

```bash
GOCACHE=/private/tmp/cengelo-gocache go test -bench=BenchmarkGenerate -benchmem ./...
```

Environment: Apple M2, darwin/arm64, synthetic test corpus.

| Size | ns/op | p50 | p95 |
|---|---:|---:|---:|
| 11 | 3,905,865 | 3.968 ms | 4.415 ms |
| 13 | 15,516,436 | 21.873 ms | 23.221 ms |
| 15 | 24,298,835 | 36.047 ms | 39.604 ms |

Çengel timing test (`TestGenerateCengelTemplatesUnderThreeSeconds`), same environment:

| Template | p50 | p95 |
|---|---:|---:|
| cengel-11 | 3.169 ms | 3.903 ms |
| cengel-13 | 5.594 ms | 9.756 ms |
| cengel-15 | 13.349 ms | 13.697 ms |
| cengel-15-image | 10.523 ms | 12.348 ms |
