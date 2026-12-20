package tests

import (
	"context"
	"strings"
	"testing"

	"github.com/hiro111208/heritage-tracker/internal/postgres"
	"github.com/hiro111208/heritage-tracker/internal/repository"
	"github.com/hiro111208/heritage-tracker/tests/testdb"
)

func TestSiteRepositoryGetByIDMapsNullableFields(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)

	repo := postgres.NewSiteRepository(pool)
	sites, err := repo.List(context.Background(), repository.SiteListFilter{Limit: 20, Offset: 0})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	var romeID int64
	for _, site := range sites.Items {
		if site.Name == "Historic Centre of Rome" {
			romeID = site.ID
		}
	}
	if romeID == 0 {
		t.Fatal("Rome fixture not found")
	}

	got, err := repo.GetByID(context.Background(), romeID, nil)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.ShortDescription != nil || got.Description != nil || got.Justification != nil {
		t.Fatalf("nullable fields = %+v, want nils", got)
	}
	if len(got.Countries) != 2 || got.Countries[0].Name != "Holy See" || got.Countries[1].Name != "Italy" {
		t.Fatalf("countries = %+v, want Holy See then Italy", got.Countries)
	}
}

func TestSiteRepositorySearchIsCaseInsensitiveAndLiteral(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)
	repo := postgres.NewSiteRepository(pool)

	got, err := repo.List(context.Background(), repository.SiteListFilter{Keyword: "FUJI", Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got.TotalItems != 1 || got.Items[0].Name == "" || !strings.Contains(strings.ToLower(got.Items[0].Name), "fuji") {
		t.Fatalf("fuji search = %+v", got)
	}

	literal, err := repo.List(context.Background(), repository.SiteListFilter{Keyword: "Percent_Site\\Name", Limit: 20})
	if err != nil {
		t.Fatalf("literal search error = %v", err)
	}
	if literal.TotalItems != 1 {
		t.Fatalf("literal search total = %d, want 1", literal.TotalItems)
	}

	underscore, err := repo.List(context.Background(), repository.SiteListFilter{Keyword: "_", Limit: 20})
	if err != nil {
		t.Fatalf("underscore search error = %v", err)
	}
	if underscore.TotalItems != 1 {
		t.Fatalf("underscore search total = %d, want 1 literal match", underscore.TotalItems)
	}

	percent, err := repo.List(context.Background(), repository.SiteListFilter{Keyword: "%", Limit: 20})
	if err != nil {
		t.Fatalf("percent search error = %v", err)
	}
	if percent.TotalItems != 0 {
		t.Fatalf("percent search total = %d, want 0", percent.TotalItems)
	}
}

func TestSiteRepositoryEmptyKeywordReturnsFullCatalogue(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)
	repo := postgres.NewSiteRepository(pool)

	got, err := repo.List(context.Background(), repository.SiteListFilter{Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got.TotalItems != 4 {
		t.Fatalf("total = %d, want 4", got.TotalItems)
	}
}

func TestSiteRepositoryKeywordOfLength100StillSearches(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)
	repo := postgres.NewSiteRepository(pool)

	got, err := repo.List(context.Background(), repository.SiteListFilter{Keyword: strings.Repeat("z", 100), Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got.TotalItems != 0 {
		t.Fatalf("total = %d, want 0", got.TotalItems)
	}
}

func TestSiteRepositoryInjectionLikeKeywordIsBoundAsData(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)
	repo := postgres.NewSiteRepository(pool)

	got, err := repo.List(context.Background(), repository.SiteListFilter{Keyword: "fuji%' OR '1'='1", Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got.TotalItems != 0 {
		t.Fatalf("injection-like keyword matched %d rows", got.TotalItems)
	}
}

func TestSiteRepositoryCombinedKeywordAndCountryFilter(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)
	repo := postgres.NewSiteRepository(pool)

	got, err := repo.List(context.Background(), repository.SiteListFilter{Keyword: "historic", CountryCode: "IT", Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got.TotalItems != 1 {
		t.Fatalf("total = %d, want 1", got.TotalItems)
	}

	none, err := repo.List(context.Background(), repository.SiteListFilter{Keyword: "historic", CountryCode: "JP", Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if none.TotalItems != 0 {
		t.Fatalf("total = %d, want 0", none.TotalItems)
	}
}

func TestSiteRepositoryMultiCountryPropertyAppearsOnce(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)
	repo := postgres.NewSiteRepository(pool)

	got, err := repo.List(context.Background(), repository.SiteListFilter{CountryCode: "VA", Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got.TotalItems != 1 || len(got.Items) != 1 {
		t.Fatalf("result = %+v, want one Rome row", got)
	}
}

func TestSiteRepositoryUnknownCountryReturnsNoRows(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)
	repo := postgres.NewSiteRepository(pool)

	got, err := repo.List(context.Background(), repository.SiteListFilter{CountryCode: "ZZ", Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got.TotalItems != 0 || len(got.Items) != 0 {
		t.Fatalf("result = %+v, want empty", got)
	}
}

func TestSiteRepositoryCatalogueOrderAndPagination(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)
	repo := postgres.NewSiteRepository(pool)

	page1, err := repo.List(context.Background(), repository.SiteListFilter{Limit: 2, Offset: 0})
	if err != nil {
		t.Fatalf("page 1 error = %v", err)
	}
	if len(page1.Items) != 2 {
		t.Fatalf("page 1 len = %d, want 2", len(page1.Items))
	}
	if page1.Items[0].Name > page1.Items[1].Name {
		t.Fatalf("page 1 not ordered: %q then %q", page1.Items[0].Name, page1.Items[1].Name)
	}

	past, err := repo.List(context.Background(), repository.SiteListFilter{Limit: 20, Offset: 40})
	if err != nil {
		t.Fatalf("past page error = %v", err)
	}
	if len(past.Items) != 0 || past.TotalItems != 4 {
		t.Fatalf("past page = %+v, want empty items and total 4", past)
	}
}

func TestSiteRepositoryConstraintsRejectInvalidData(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)

	_, err := pool.Exec(context.Background(), `
		INSERT INTO world_heritage_sites (unesco_id, name, category)
		VALUES (1, 'Bad', 'Unknown')
	`)
	if err == nil {
		t.Fatal("expected category check constraint to reject Unknown")
	}
}
