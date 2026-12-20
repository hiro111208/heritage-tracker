package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hiro111208/heritage-tracker/internal/domain"
	"github.com/hiro111208/heritage-tracker/internal/repository"
)

type fakeSiteRepo struct {
	listFilter repository.SiteListFilter
	listResult repository.SiteListResult
	listErr    error
	getID      int64
	getUserID  *string
	getSite    domain.Site
	getErr     error
}

func (f *fakeSiteRepo) List(ctx context.Context, filter repository.SiteListFilter) (repository.SiteListResult, error) {
	f.listFilter = filter
	return f.listResult, f.listErr
}

func (f *fakeSiteRepo) GetByID(ctx context.Context, id int64, userID *string) (domain.Site, error) {
	f.getID = id
	f.getUserID = userID
	return f.getSite, f.getErr
}

func (f *fakeSiteRepo) Exists(ctx context.Context, id int64) (bool, error) {
	return true, nil
}

func TestListAppliesDefaultPageAndLimit(t *testing.T) {
	repo := &fakeSiteRepo{listResult: repository.SiteListResult{TotalItems: 0}}
	svc := NewSiteService(repo)

	got, err := svc.List(context.Background(), ListQuery{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if repo.listFilter.Limit != 20 || repo.listFilter.Offset != 0 {
		t.Fatalf("filter = %+v, want limit 20 offset 0", repo.listFilter)
	}
	if got.Pagination.Page != 1 || got.Pagination.Limit != 20 || got.Pagination.TotalPages != 0 {
		t.Fatalf("pagination = %+v, want page 1 limit 20 totalPages 0", got.Pagination)
	}
}

func TestListAcceptsBoundaryPageAndLimit(t *testing.T) {
	repo := &fakeSiteRepo{}
	svc := NewSiteService(repo)

	if _, err := svc.List(context.Background(), ListQuery{Page: "1", Limit: "1"}); err != nil {
		t.Fatalf("limit 1: %v", err)
	}
	if repo.listFilter.Limit != 1 {
		t.Fatalf("limit = %d, want 1", repo.listFilter.Limit)
	}
	if _, err := svc.List(context.Background(), ListQuery{Page: "1", Limit: "100"}); err != nil {
		t.Fatalf("limit 100: %v", err)
	}
	if repo.listFilter.Limit != 100 {
		t.Fatalf("limit = %d, want 100", repo.listFilter.Limit)
	}
}

func TestListRejectsInvalidPageAndLimit(t *testing.T) {
	svc := NewSiteService(&fakeSiteRepo{})
	cases := []ListQuery{
		{Page: "0"},
		{Page: "-1"},
		{Page: "abc"},
		{Page: "1000001"},
		{Limit: "0"},
		{Limit: "101"},
		{Limit: "abc"},
	}
	for _, query := range cases {
		if _, err := svc.List(context.Background(), query); !errors.Is(err, ErrValidation) {
			t.Fatalf("query %+v error = %v, want validation", query, err)
		}
	}
}

func TestListTrimsKeywordAndTreatsBlankAsNoFilter(t *testing.T) {
	repo := &fakeSiteRepo{}
	svc := NewSiteService(repo)

	if _, err := svc.List(context.Background(), ListQuery{Keyword: "  fuji  "}); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if repo.listFilter.Keyword != "fuji" {
		t.Fatalf("keyword = %q, want fuji", repo.listFilter.Keyword)
	}

	if _, err := svc.List(context.Background(), ListQuery{Keyword: "   "}); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if repo.listFilter.Keyword != "" {
		t.Fatalf("keyword = %q, want empty", repo.listFilter.Keyword)
	}
}

func TestListAcceptsKeywordOfLength100AndRejects101(t *testing.T) {
	svc := NewSiteService(&fakeSiteRepo{})
	ok := strings.Repeat("a", 100)
	if _, err := svc.List(context.Background(), ListQuery{Keyword: ok}); err != nil {
		t.Fatalf("100-char keyword: %v", err)
	}
	tooLong := strings.Repeat("a", 101)
	if _, err := svc.List(context.Background(), ListQuery{Keyword: tooLong}); !errors.Is(err, ErrValidation) {
		t.Fatalf("101-char keyword error = %v, want validation", err)
	}
}

func TestListNormalizesCountryAndRejectsInvalidCodes(t *testing.T) {
	repo := &fakeSiteRepo{}
	svc := NewSiteService(repo)

	if _, err := svc.List(context.Background(), ListQuery{Country: "jp"}); err != nil {
		t.Fatalf("country jp: %v", err)
	}
	if repo.listFilter.CountryCode != "JP" {
		t.Fatalf("country = %q, want JP", repo.listFilter.CountryCode)
	}

	if _, err := svc.List(context.Background(), ListQuery{Country: "  "}); err != nil {
		t.Fatalf("empty country: %v", err)
	}
	if repo.listFilter.CountryCode != "" {
		t.Fatalf("country = %q, want empty", repo.listFilter.CountryCode)
	}

	for _, country := range []string{"J", "JPN", "1A", "日本"} {
		if _, err := svc.List(context.Background(), ListQuery{Country: country}); !errors.Is(err, ErrValidation) {
			t.Fatalf("country %q error = %v, want validation", country, err)
		}
	}
}

func TestListPropagatesRepositoryErrors(t *testing.T) {
	repo := &fakeSiteRepo{listErr: errors.New("db down")}
	svc := NewSiteService(repo)
	if _, err := svc.List(context.Background(), ListQuery{}); err == nil || errors.Is(err, ErrValidation) {
		t.Fatalf("error = %v, want unexpected repository failure", err)
	}
}

func TestGetRejectsNonPositiveSiteID(t *testing.T) {
	svc := NewSiteService(&fakeSiteRepo{})
	for _, siteID := range []string{"0", "-1", "abc"} {
		if _, err := svc.Get(context.Background(), siteID, nil); !errors.Is(err, ErrValidation) {
			t.Fatalf("siteID %q error = %v, want validation", siteID, err)
		}
	}
}

func TestGetMapsNotFoundAndPropagatesUnexpectedErrors(t *testing.T) {
	repo := &fakeSiteRepo{getErr: repository.ErrNotFound}
	svc := NewSiteService(repo)
	if _, err := svc.Get(context.Background(), "12", nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want not found", err)
	}

	repo.getErr = errors.New("db down")
	if _, err := svc.Get(context.Background(), "12", nil); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want unexpected failure", err)
	}
}

func TestGetPassesAuthenticatedUserID(t *testing.T) {
	userID := "11111111-1111-1111-1111-111111111111"
	repo := &fakeSiteRepo{getSite: domain.Site{ID: 12, Name: "Fuji"}}
	svc := NewSiteService(repo)

	if _, err := svc.Get(context.Background(), "12", &userID); err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if repo.getUserID == nil || *repo.getUserID != userID {
		t.Fatalf("userID = %v, want %s", repo.getUserID, userID)
	}
}
