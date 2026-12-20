package repository

import (
	"context"

	"github.com/hiro111208/heritage-tracker/internal/domain"
)

// CountryRepository loads country filter options.
type CountryRepository interface {
	List(ctx context.Context) ([]domain.Country, error)
}
