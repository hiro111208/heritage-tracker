package postgres

import (
	"context"
	"fmt"

	"github.com/hiro111208/heritage-tracker/internal/domain"
	"github.com/hiro111208/heritage-tracker/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

// VisitedRepository stores personal visited rows in PostgreSQL.
type VisitedRepository struct {
	pool *pgxpool.Pool
}

func NewVisitedRepository(pool *pgxpool.Pool) *VisitedRepository {
	return &VisitedRepository{pool: pool}
}

func (r *VisitedRepository) List(ctx context.Context, filter repository.VisitedListFilter) (repository.VisitedListResult, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM visited_sites WHERE user_id = $1
	`, filter.UserID).Scan(&total); err != nil {
		return repository.VisitedListResult{}, fmt.Errorf("count visited: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.unesco_id, s.name, s.short_description, s.description, s.justification,
		       s.category, s.inscription_year, s.transboundary, TRUE AS visited, vs.created_at
		FROM visited_sites vs
		JOIN world_heritage_sites s ON s.id = vs.site_id
		WHERE vs.user_id = $1
		ORDER BY vs.created_at DESC, vs.site_id ASC
		LIMIT $2 OFFSET $3
	`, filter.UserID, filter.Limit, filter.Offset)
	if err != nil {
		return repository.VisitedListResult{}, fmt.Errorf("list visited: %w", err)
	}
	defer rows.Close()

	items := make([]domain.VisitedSite, 0)
	ids := make([]int64, 0)
	for rows.Next() {
		var item domain.VisitedSite
		var year *int16
		if err := rows.Scan(
			&item.ID, &item.UNESCOID, &item.Name, &item.ShortDescription, &item.Description, &item.Justification,
			&item.Category, &year, &item.Transboundary, &item.Visited, &item.VisitedAt,
		); err != nil {
			return repository.VisitedListResult{}, fmt.Errorf("scan visited: %w", err)
		}
		if year != nil {
			value := int(*year)
			item.InscriptionYear = &value
		}
		items = append(items, item)
		ids = append(ids, item.ID)
	}
	if err := rows.Err(); err != nil {
		return repository.VisitedListResult{}, fmt.Errorf("iterate visited: %w", err)
	}

	siteRepo := NewSiteRepository(r.pool)
	countriesBySite, err := siteRepo.countriesForSites(ctx, ids)
	if err != nil {
		return repository.VisitedListResult{}, err
	}
	for i := range items {
		items[i].Countries = countriesBySite[items[i].ID]
		if items[i].Countries == nil {
			items[i].Countries = []domain.Country{}
		}
	}
	return repository.VisitedListResult{Items: items, TotalItems: total}, nil
}

func (r *VisitedRepository) Mark(ctx context.Context, userID string, siteID int64) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO visited_sites (user_id, site_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, site_id) DO NOTHING
	`, userID, siteID)
	if err != nil {
		return fmt.Errorf("mark visited: %w", err)
	}
	return nil
}

func (r *VisitedRepository) Unmark(ctx context.Context, userID string, siteID int64) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM visited_sites
		WHERE user_id = $1 AND site_id = $2
	`, userID, siteID)
	if err != nil {
		return fmt.Errorf("unmark visited: %w", err)
	}
	return nil
}

func (r *VisitedRepository) Count(ctx context.Context, userID string) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM visited_sites WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count visited: %w", err)
	}
	return count, nil
}
