package repository

import (
	"context"

	"github.com/hiro111208/heritage-tracker/internal/domain"
)

// VisitedListFilter is the validated personal visited-list query.
type VisitedListFilter struct {
	UserID string
	Limit  int
	Offset int
}

// VisitedListResult is a page of visited properties.
type VisitedListResult struct {
	Items      []domain.VisitedSite
	TotalItems int
}

// VisitedRepository stores personal visited state scoped to a verified user id.
type VisitedRepository interface {
	List(ctx context.Context, filter VisitedListFilter) (VisitedListResult, error)
	Mark(ctx context.Context, userID string, siteID int64) error
	Unmark(ctx context.Context, userID string, siteID int64) error
	Count(ctx context.Context, userID string) (int, error)
}
