package service

import (
	"context"
	"errors"

	"github.com/hiro111208/heritage-tracker/internal/domain"
	"github.com/hiro111208/heritage-tracker/internal/repository"
)

// VisitedService implements personal visited-site use cases.
type VisitedService struct {
	sites   repository.SiteRepository
	visited repository.VisitedRepository
}

func NewVisitedService(sites repository.SiteRepository, visited repository.VisitedRepository) *VisitedService {
	return &VisitedService{sites: sites, visited: visited}
}

// VisitedList is a page of visited properties.
type VisitedList struct {
	Items      []domain.VisitedSite
	Pagination Pagination
}

func (s *VisitedService) List(ctx context.Context, userID, pageRaw, limitRaw string) (VisitedList, error) {
	if userID == "" {
		return VisitedList{}, ErrUnauthorized
	}
	page, err := parsePage(pageRaw)
	if err != nil {
		return VisitedList{}, err
	}
	limit, err := parseLimit(limitRaw)
	if err != nil {
		return VisitedList{}, err
	}

	result, err := s.visited.List(ctx, repository.VisitedListFilter{
		UserID: userID,
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		return VisitedList{}, err
	}
	return VisitedList{
		Items: result.Items,
		Pagination: Pagination{
			Page:       page,
			Limit:      limit,
			TotalItems: result.TotalItems,
			TotalPages: totalPages(result.TotalItems, limit),
		},
	}, nil
}

func (s *VisitedService) Mark(ctx context.Context, userID, siteIDRaw string) error {
	if userID == "" {
		return ErrUnauthorized
	}
	siteID, err := parseSiteID(siteIDRaw)
	if err != nil {
		return err
	}
	exists, err := s.sites.Exists(ctx, siteID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return s.visited.Mark(ctx, userID, siteID)
}

func (s *VisitedService) Unmark(ctx context.Context, userID, siteIDRaw string) error {
	if userID == "" {
		return ErrUnauthorized
	}
	siteID, err := parseSiteID(siteIDRaw)
	if err != nil {
		return err
	}
	return s.visited.Unmark(ctx, userID, siteID)
}

func (s *VisitedService) Statistics(ctx context.Context, userID string) (int, error) {
	if userID == "" {
		return 0, ErrUnauthorized
	}
	return s.visited.Count(ctx, userID)
}

// ErrUnauthorized is returned when a personal operation has no principal.
var ErrUnauthorized = errors.New("unauthorized")
