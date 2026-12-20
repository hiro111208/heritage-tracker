package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/hiro111208/heritage-tracker/internal/importer"
	"github.com/hiro111208/heritage-tracker/internal/postgres"
)

func main() {
	csvPath := flag.String("csv", "", "path to UNESCO CSV")
	databaseURL := flag.String("database-url", os.Getenv("DATABASE_URL"), "PostgreSQL URL")
	flag.Parse()

	if *csvPath == "" || *databaseURL == "" {
		fmt.Fprintln(os.Stderr, "csv and database-url are required")
		os.Exit(1)
	}

	file, err := os.Open(*csvPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unable to open CSV")
		os.Exit(1)
	}
	defer file.Close()

	ctx := context.Background()
	pool, err := postgres.Open(ctx, *databaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database unavailable")
		os.Exit(1)
	}
	defer pool.Close()

	records, err := importer.Parse(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "import failed: %v\n", err)
		os.Exit(1)
	}
	if err := importer.Import(ctx, pool, records); err != nil {
		fmt.Fprintf(os.Stderr, "import failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("imported %d sites\n", len(records))
}
