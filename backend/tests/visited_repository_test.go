package tests

import (
	"context"
	"testing"
	"time"

	"github.com/hiro111208/heritage-tracker/internal/postgres"
	"github.com/hiro111208/heritage-tracker/internal/repository"
	"github.com/hiro111208/heritage-tracker/tests/testdb"
)

func TestVisitedRepositoryIsolationAndIdempotency(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)

	sites := postgres.NewSiteRepository(pool)
	visited := postgres.NewVisitedRepository(pool)
	list, err := sites.List(context.Background(), repository.SiteListFilter{Limit: 20})
	if err != nil {
		t.Fatalf("list sites: %v", err)
	}
	siteID := list.Items[0].ID
	userA := "11111111-1111-1111-1111-111111111111"
	userB := "22222222-2222-2222-2222-222222222222"

	if err := visited.Mark(context.Background(), userA, siteID); err != nil {
		t.Fatalf("mark: %v", err)
	}
	if err := visited.Mark(context.Background(), userA, siteID); err != nil {
		t.Fatalf("duplicate mark: %v", err)
	}

	countA, err := visited.Count(context.Background(), userA)
	if err != nil || countA != 1 {
		t.Fatalf("count A = %d %v", countA, err)
	}
	countB, err := visited.Count(context.Background(), userB)
	if err != nil || countB != 0 {
		t.Fatalf("count B = %d %v", countB, err)
	}

	if err := visited.Unmark(context.Background(), userB, siteID); err != nil {
		t.Fatalf("user B unmark: %v", err)
	}
	countA, _ = visited.Count(context.Background(), userA)
	if countA != 1 {
		t.Fatal("user B deleted user A's visited row")
	}

	if err := visited.Unmark(context.Background(), userA, siteID); err != nil {
		t.Fatalf("unmark: %v", err)
	}
	if err := visited.Unmark(context.Background(), userA, 999999); err != nil {
		t.Fatalf("idempotent unmark: %v", err)
	}
}

func TestVisitedRepositoryOrdersByCreatedAtThenSiteID(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)

	sites := postgres.NewSiteRepository(pool)
	visited := postgres.NewVisitedRepository(pool)
	list, err := sites.List(context.Background(), repository.SiteListFilter{Limit: 20})
	if err != nil {
		t.Fatalf("list sites: %v", err)
	}
	userA := "11111111-1111-1111-1111-111111111111"
	first := list.Items[0].ID
	second := list.Items[1].ID

	if _, err := pool.Exec(context.Background(), `
		INSERT INTO visited_sites (user_id, site_id, created_at) VALUES
		($1, $2, $3),
		($1, $4, $5)
	`, userA, first, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), second, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("insert visited: %v", err)
	}

	got, err := visited.List(context.Background(), repository.VisitedListFilter{UserID: userA, Limit: 20})
	if err != nil {
		t.Fatalf("list visited: %v", err)
	}
	if len(got.Items) != 2 || got.Items[0].ID != second || got.Items[1].ID != first {
		t.Fatalf("order = %+v", got.Items)
	}
}

func TestAuthenticatedVisitedFlagIsScopedToCurrentUser(t *testing.T) {
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedCatalogue(t, pool)

	sites := postgres.NewSiteRepository(pool)
	visited := postgres.NewVisitedRepository(pool)
	list, err := sites.List(context.Background(), repository.SiteListFilter{Limit: 1})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	siteID := list.Items[0].ID
	userA := "11111111-1111-1111-1111-111111111111"
	userB := "22222222-2222-2222-2222-222222222222"
	if err := visited.Mark(context.Background(), userA, siteID); err != nil {
		t.Fatalf("mark: %v", err)
	}

	gotA, err := sites.GetByID(context.Background(), siteID, &userA)
	if err != nil || !gotA.Visited {
		t.Fatalf("user A visited = %v %v", gotA.Visited, err)
	}
	gotB, err := sites.GetByID(context.Background(), siteID, &userB)
	if err != nil || gotB.Visited {
		t.Fatalf("user B visited = %v %v", gotB.Visited, err)
	}
}
