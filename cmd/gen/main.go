package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	generator "github.com/cengelo/generator"
	"github.com/cengelo/generator/internal/render"
)

func main() {
	var (
		dbURL    = flag.String("db", "postgres://cengelo:cengelo@localhost:15432/cengelo", "Postgres URL")
		format   = flag.String("format", "standard", "output format: standard or cengel")
		size     = flag.Int("size", 11, "puzzle size: 11, 13, or 15")
		seed     = flag.Int64("seed", 0, "random seed, 0 uses current time")
		timeout  = flag.Duration("timeout", 3*time.Second, "generation timeout")
		htmlOut  = flag.String("html", "", "write cengel HTML to this path")
		image    = flag.String("image", "", "optional image path for cengel image rectangle")
		solution = flag.Bool("solution", false, "show solution letters in cengel HTML")
	)
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	start := time.Now()
	gen, err := generator.NewGenerator(ctx, *dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load corpus: %v\n", err)
		os.Exit(1)
	}
	if *format == "cengel" {
		name := fmt.Sprintf("cengel-%d", *size)
		if *size >= 15 && *image != "" {
			name = "cengel-15-image"
		}
		p, err := gen.GenerateCengel(ctx, name, *seed)
		elapsed := time.Since(start)
		if err != nil {
			fmt.Fprintf(os.Stderr, "generate cengel: %v\nelapsed=%s\n", err, elapsed)
			os.Exit(1)
		}
		fmt.Print(render.ASCII(p))
		fmt.Printf("\nelapsed=%s\n\n", elapsed)
		if *htmlOut != "" {
			if err := render.WriteHTML(*htmlOut, p, *image, *solution); err != nil {
				fmt.Fprintf(os.Stderr, "html: %v\n", err)
				os.Exit(1)
			}
			fmt.Fprintf(os.Stderr, "wrote %s\n", *htmlOut)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(p); err != nil {
			fmt.Fprintf(os.Stderr, "json: %v\n", err)
			os.Exit(1)
		}
		return
	}

	p, err := gen.Generate(ctx, *size, *seed)
	elapsed := time.Since(start)
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate: %v\nelapsed=%s\n", err, elapsed)
		os.Exit(1)
	}

	for _, row := range p.Grid {
		for _, ch := range row {
			if ch == 0 {
				ch = '.'
			}
			fmt.Printf("%c", ch)
		}
		fmt.Println()
	}
	fmt.Printf("\nelapsed=%s\n\n", elapsed)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		fmt.Fprintf(os.Stderr, "json: %v\n", err)
		os.Exit(1)
	}
}
