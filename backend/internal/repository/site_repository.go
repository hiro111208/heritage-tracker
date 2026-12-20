package repository

import (
	"context"

	"github.com/hiro111208/heritage-tracker/internal/domain"
)

// SiteListFilter is the validated catalogue query used by persistence.
type SiteListFilter struct {
	Keyword     string
	CountryCode string
	Limit       int
	Offset      int
	UserID      *string
}

// SiteListResult is a page of catalogue properties.
type SiteListResult struct {
	Items      []domain.Site
	TotalItems int
}

// SiteRepository loads World Heritage catalogue records.
type SiteRepository interface {
	List(ctx context.Context, filter SiteListFilter) (SiteListResult, error)
	GetByID(ctx context.Context, id int64, userID *string) (domain.Site, error)
	Exists(ctx context.Context, id int64) (bool, error)
}
