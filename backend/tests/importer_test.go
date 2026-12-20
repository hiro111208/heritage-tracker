package tests

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/hiro111208/heritage-tracker/internal/importer"
	"github.com/hiro111208/heritage-tracker/tests/testdb"
)

func TestImporterRepeatUpsertDoesNotDuplicateRows(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)

	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "fixtures/catalogue.csv")
	for i := 0; i < 2; i++ {
		f, err := os.Open(path)
		if err != nil {
			t.Fatalf("open fixture: %v", err)
		}
		err = importer.ImportFile(context.Background(), pool, f)
		f.Close()
		if err != nil {
			t.Fatalf("import %d: %v", i+1, err)
		}
	}

	var sites, countries, links int
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM world_heritage_sites`).Scan(&sites); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM countries`).Scan(&countries); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM site_countries`).Scan(&links); err != nil {
		t.Fatal(err)
	}
	if sites != 2 || countries != 3 || links != 3 {
		t.Fatalf("counts sites=%d countries=%d links=%d", sites, countries, links)
	}

	var nullable *string
	if err := pool.QueryRow(context.Background(), `
		SELECT short_description FROM world_heritage_sites WHERE unesco_id = 775
	`).Scan(&nullable); err != nil {
		t.Fatal(err)
	}
	if nullable != nil {
		t.Fatal("expected nullable short description")
	}
}
