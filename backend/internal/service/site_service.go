package service

import (
	"context"
	"errors"

	"github.com/hiro111208/heritage-tracker/internal/domain"
	"github.com/hiro111208/heritage-tracker/internal/repository"
)

// SiteService implements catalogue use cases.
type SiteService struct {
	sites repository.SiteRepository
}

// NewSiteService constructs a catalogue service.
func NewSiteService(sites repository.SiteRepository) *SiteService {
	return &SiteService{sites: sites}
}

// ListQuery is the raw catalogue query from the transport layer.
type ListQuery struct {
	Keyword string
	Country string
	Page    string
	Limit   string
	UserID  *string
}

// Pagination is the API pagination object.
type Pagination struct {
	Page       int
	Limit      int
	TotalItems int
	TotalPages int
}

// SiteList is a page of catalogue summaries.
type SiteList struct {
	Items      []domain.Site
	Pagination Pagination
}

func (s *SiteService) List(ctx context.Context, query ListQuery) (SiteList, error) {
	page, err := parsePage(query.Page)
	if err != nil {
		return SiteList{}, err
	}
	limit, err := parseLimit(query.Limit)
	if err != nil {
		return SiteList{}, err
	}
	keyword, err := parseKeyword(query.Keyword)
	if err != nil {
		return SiteList{}, err
	}
	country, err := parseCountry(query.Country)
	if err != nil {
		return SiteList{}, err
	}

	result, err := s.sites.List(ctx, repository.SiteListFilter{
		Keyword:     keyword,
		CountryCode: country,
		Limit:       limit,
		Offset:      (page - 1) * limit,
		UserID:      query.UserID,
	})
	if err != nil {
		return SiteList{}, err
	}

	return SiteList{
		Items: result.Items,
		Pagination: Pagination{
			Page:       page,
			Limit:      limit,
			TotalItems: result.TotalItems,
			TotalPages: totalPages(result.TotalItems, limit),
		},
	}, nil
}

func (s *SiteService) Get(ctx context.Context, siteID string, userID *string) (domain.Site, error) {
	id, err := parseSiteID(siteID)
	if err != nil {
		return domain.Site{}, err
	}

	site, err := s.sites.GetByID(ctx, id, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Site{}, ErrNotFound
		}
		return domain.Site{}, err
	}
	return site, nil
}
