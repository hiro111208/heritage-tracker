package postgres

import (
	"context"
	"fmt"

	"github.com/hiro111208/heritage-tracker/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CountryRepository loads country rows from PostgreSQL.
type CountryRepository struct {
	pool *pgxpool.Pool
}

func NewCountryRepository(pool *pgxpool.Pool) *CountryRepository {
	return &CountryRepository{pool: pool}
}

func (r *CountryRepository) List(ctx context.Context) ([]domain.Country, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT iso_code, name
		FROM countries
		ORDER BY name ASC, iso_code ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list countries: %w", err)
	}
	defer rows.Close()

	countries := make([]domain.Country, 0)
	for rows.Next() {
		var country domain.Country
		if err := rows.Scan(&country.Code, &country.Name); err != nil {
			return nil, fmt.Errorf("scan country: %w", err)
		}
		countries = append(countries, country)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate countries: %w", err)
	}
	return countries, nil
}
