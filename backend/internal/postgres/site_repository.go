package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hiro111208/heritage-tracker/internal/domain"
	"github.com/hiro111208/heritage-tracker/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SiteRepository loads catalogue rows from PostgreSQL.
type SiteRepository struct {
	pool *pgxpool.Pool
}

func NewSiteRepository(pool *pgxpool.Pool) *SiteRepository {
	return &SiteRepository{pool: pool}
}

func (r *SiteRepository) List(ctx context.Context, filter repository.SiteListFilter) (repository.SiteListResult, error) {
	where, args := siteFilters(filter)

	countSQL := `SELECT COUNT(*) FROM world_heritage_sites s` + where
	var total int
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return repository.SiteListResult{}, fmt.Errorf("count sites: %w", err)
	}

	visitedExpr := "FALSE"
	listArgs := append([]any{}, args...)
	if filter.UserID != nil {
		listArgs = append(listArgs, *filter.UserID)
		visitedExpr = fmt.Sprintf(`EXISTS (
			SELECT 1 FROM visited_sites vs
			WHERE vs.site_id = s.id AND vs.user_id = $%d
		)`, len(listArgs))
	}

	listArgs = append(listArgs, filter.Limit, filter.Offset)
	limitPos := len(listArgs) - 1
	offsetPos := len(listArgs)

	query := fmt.Sprintf(`
		SELECT s.id, s.unesco_id, s.name, s.short_description, s.description, s.justification,
		       s.category, s.inscription_year, s.transboundary, %s AS visited
		FROM world_heritage_sites s
		%s
		ORDER BY s.name ASC, s.id ASC
		LIMIT $%d OFFSET $%d
	`, visitedExpr, where, limitPos, offsetPos)

	rows, err := r.pool.Query(ctx, query, listArgs...)
	if err != nil {
		return repository.SiteListResult{}, fmt.Errorf("list sites: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Site, 0)
	ids := make([]int64, 0)
	for rows.Next() {
		site, err := scanSiteSummary(rows)
		if err != nil {
			return repository.SiteListResult{}, err
		}
		items = append(items, site)
		ids = append(ids, site.ID)
	}
	if err := rows.Err(); err != nil {
		return repository.SiteListResult{}, fmt.Errorf("iterate sites: %w", err)
	}

	countriesBySite, err := r.countriesForSites(ctx, ids)
	if err != nil {
		return repository.SiteListResult{}, err
	}
	for i := range items {
		items[i].Countries = countriesBySite[items[i].ID]
		if items[i].Countries == nil {
			items[i].Countries = []domain.Country{}
		}
	}

	return repository.SiteListResult{Items: items, TotalItems: total}, nil
}

func (r *SiteRepository) GetByID(ctx context.Context, id int64, userID *string) (domain.Site, error) {
	visitedExpr := "FALSE"
	args := []any{id}
	if userID != nil {
		args = append(args, *userID)
		visitedExpr = `EXISTS (
			SELECT 1 FROM visited_sites vs
			WHERE vs.site_id = s.id AND vs.user_id = $2
		)`
	}

	query := fmt.Sprintf(`
		SELECT s.id, s.unesco_id, s.name, s.short_description, s.description, s.justification,
		       s.category, s.inscription_year, s.transboundary, %s AS visited
		FROM world_heritage_sites s
		WHERE s.id = $1
	`, visitedExpr)

	row := r.pool.QueryRow(ctx, query, args...)
	site, err := scanSiteSummary(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Site{}, repository.ErrNotFound
		}
		return domain.Site{}, err
	}

	countriesBySite, err := r.countriesForSites(ctx, []int64{site.ID})
	if err != nil {
		return domain.Site{}, err
	}
	site.Countries = countriesBySite[site.ID]
	if site.Countries == nil {
		site.Countries = []domain.Country{}
	}
	return site, nil
}

func (r *SiteRepository) Exists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM world_heritage_sites WHERE id = $1)`, id).Scan(&exists); err != nil {
		return false, fmt.Errorf("site exists: %w", err)
	}
	return exists, nil
}

func siteFilters(filter repository.SiteListFilter) (string, []any) {
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 2)

	if filter.Keyword != "" {
		args = append(args, "%"+escapeLike(filter.Keyword)+"%")
		clauses = append(clauses, fmt.Sprintf(`s.name ILIKE $%d ESCAPE '\'`, len(args)))
	}
	if filter.CountryCode != "" {
		args = append(args, filter.CountryCode)
		clauses = append(clauses, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM site_countries sc
			WHERE sc.site_id = s.id AND sc.country_code = $%d
		)`, len(args)))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanSiteSummary(row scanner) (domain.Site, error) {
	var site domain.Site
	var year *int16
	if err := row.Scan(
		&site.ID,
		&site.UNESCOID,
		&site.Name,
		&site.ShortDescription,
		&site.Description,
		&site.Justification,
		&site.Category,
		&year,
		&site.Transboundary,
		&site.Visited,
	); err != nil {
		return domain.Site{}, err
	}
	if year != nil {
		value := int(*year)
		site.InscriptionYear = &value
	}
	return site, nil
}

func (r *SiteRepository) countriesForSites(ctx context.Context, ids []int64) (map[int64][]domain.Country, error) {
	result := make(map[int64][]domain.Country, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT sc.site_id, c.iso_code, c.name
		FROM site_countries sc
		JOIN countries c ON c.iso_code = sc.country_code
		WHERE sc.site_id = ANY($1)
		ORDER BY c.name ASC, c.iso_code ASC
	`, ids)
	if err != nil {
		return nil, fmt.Errorf("list site countries: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var siteID int64
		var country domain.Country
		if err := rows.Scan(&siteID, &country.Code, &country.Name); err != nil {
			return nil, fmt.Errorf("scan site country: %w", err)
		}
		result[siteID] = append(result[siteID], country)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate site countries: %w", err)
	}
	return result, nil
}
