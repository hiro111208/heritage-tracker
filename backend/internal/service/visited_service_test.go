package service

import (
	"context"
	"errors"
	"testing"

	"github.com/hiro111208/heritage-tracker/internal/domain"
	"github.com/hiro111208/heritage-tracker/internal/repository"
)

type fakeVisitedRepo struct {
	listUser   string
	markUser   string
	markSite   int64
	unmarkUser string
	countUser  string
	count      int
}

func (f *fakeVisitedRepo) List(ctx context.Context, filter repository.VisitedListFilter) (repository.VisitedListResult, error) {
	f.listUser = filter.UserID
	return repository.VisitedListResult{}, nil
}
func (f *fakeVisitedRepo) Mark(ctx context.Context, userID string, siteID int64) error {
	f.markUser = userID
	f.markSite = siteID
	return nil
}
func (f *fakeVisitedRepo) Unmark(ctx context.Context, userID string, siteID int64) error {
	f.unmarkUser = userID
	return nil
}
func (f *fakeVisitedRepo) Count(ctx context.Context, userID string) (int, error) {
	f.countUser = userID
	return f.count, nil
}

type existsSiteRepo struct{ exists bool }

func (e existsSiteRepo) List(ctx context.Context, filter repository.SiteListFilter) (repository.SiteListResult, error) {
	return repository.SiteListResult{}, nil
}
func (e existsSiteRepo) GetByID(ctx context.Context, id int64, userID *string) (domain.Site, error) {
	return domain.Site{}, nil
}
func (e existsSiteRepo) Exists(ctx context.Context, id int64) (bool, error) {
	return e.exists, nil
}

func TestVisitedOperationsRequirePrincipalAndPassUserID(t *testing.T) {
	visited := &fakeVisitedRepo{count: 2}
	svc := NewVisitedService(existsSiteRepo{exists: true}, visited)

	if _, err := svc.List(context.Background(), "", "", ""); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("list error = %v, want unauthorized", err)
	}
	if err := svc.Mark(context.Background(), "", "1"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("mark error = %v, want unauthorized", err)
	}

	userID := "11111111-1111-1111-1111-111111111111"
	if _, err := svc.List(context.Background(), userID, "", ""); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if visited.listUser != userID {
		t.Fatalf("list user = %q", visited.listUser)
	}
	if err := svc.Mark(context.Background(), userID, "9"); err != nil {
		t.Fatalf("Mark() error = %v", err)
	}
	if visited.markUser != userID || visited.markSite != 9 {
		t.Fatalf("mark = %s %d", visited.markUser, visited.markSite)
	}
	count, err := svc.Statistics(context.Background(), userID)
	if err != nil || count != 2 || visited.countUser != userID {
		t.Fatalf("statistics = %d %v user=%s", count, err, visited.countUser)
	}
}

func TestVisitedMarkRejectsInvalidAndMissingSites(t *testing.T) {
	svc := NewVisitedService(existsSiteRepo{exists: false}, &fakeVisitedRepo{})
	if err := svc.Mark(context.Background(), "11111111-1111-1111-1111-111111111111", "0"); !errors.Is(err, ErrValidation) {
		t.Fatalf("error = %v, want validation", err)
	}
	if err := svc.Mark(context.Background(), "11111111-1111-1111-1111-111111111111", "9"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want not found", err)
	}
}
