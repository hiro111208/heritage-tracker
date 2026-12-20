package tests

import (
	"context"
	"testing"

	"github.com/hiro111208/heritage-tracker/internal/postgres"
	"github.com/hiro111208/heritage-tracker/tests/testdb"
)

func TestCountryRepositoryListsEnglishNamesAscending(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)

	repo := postgres.NewCountryRepository(pool)
	got, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("len = %d, want 4", len(got))
	}
	want := []string{"France", "Holy See", "Italy", "Japan"}
	for i, name := range want {
		if got[i].Name != name {
			t.Fatalf("countries[%d] = %q, want %q", i, got[i].Name, name)
		}
	}
}
