package service

import (
	"context"

	"github.com/hiro111208/heritage-tracker/internal/domain"
	"github.com/hiro111208/heritage-tracker/internal/repository"
)

// CountryService lists country filter options.
type CountryService struct {
	countries repository.CountryRepository
}

// NewCountryService constructs a country service.
func NewCountryService(countries repository.CountryRepository) *CountryService {
	return &CountryService{countries: countries}
}

func (s *CountryService) List(ctx context.Context) ([]domain.Country, error) {
	return s.countries.List(ctx)
}
