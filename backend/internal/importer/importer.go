package importer

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var requiredColumns = []string{
	"ID",
	"UUID",
	"Name (English)",
	"Short description (English)",
	"Description (English)",
	"Justification for inscription (English)",
	"Category",
	"Year of inscription",
	"Transboundary",
	"States Parties",
	"States Parties (ISO codes)",
}

// Record is one parsed catalogue row.
type Record struct {
	UNESCOID         int
	SourceUUID       *uuid.UUID
	Name             string
	ShortDescription *string
	Description      *string
	Justification    *string
	Category         string
	InscriptionYear  *int
	Transboundary    bool
	Countries        []Country
}

// Country is a parsed States Party.
type Country struct {
	Code string
	Name string
}

// Parse reads a UNESCO CSV using a real CSV parser.
func Parse(r io.Reader) ([]Record, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = false

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) > 0 {
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}
	index := map[string]int{}
	for i, name := range header {
		index[name] = i
	}
	for _, column := range requiredColumns {
		if _, ok := index[column]; !ok {
			return nil, fmt.Errorf("missing required column %q", column)
		}
	}

	records := make([]Record, 0)
	line := 1
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("parse line %d: %w", line, err)
		}
		record, err := parseRow(row, index)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		records = append(records, record)
	}
	return records, nil
}

func parseRow(row []string, index map[string]int) (Record, error) {
	value := func(column string) string {
		i := index[column]
		if i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}

	id, err := strconv.Atoi(value("ID"))
	if err != nil || id < 1 {
		return Record{}, fmt.Errorf("invalid ID")
	}

	category := value("Category")
	switch category {
	case "Cultural", "Natural", "Mixed":
	default:
		return Record{}, fmt.Errorf("unknown category %q", category)
	}

	names := splitList(value("States Parties"))
	codes := splitList(value("States Parties (ISO codes)"))
	countries := make([]Country, 0, len(names))
	switch {
	case len(codes) == 0:
		// Some UNESCO rows, such as Jerusalem, have a States Party label and no ISO code.
		// countries.iso_code is required, so the property is imported without country links.
	case len(names) != len(codes):
		return Record{}, fmt.Errorf("misaligned States Parties and ISO codes")
	default:
		for i := range names {
			code := strings.ToUpper(codes[i])
			if len(code) != 2 {
				return Record{}, fmt.Errorf("invalid ISO code %q", codes[i])
			}
			countries = append(countries, Country{Code: code, Name: names[i]})
		}
	}

	var sourceUUID *uuid.UUID
	if raw := value("UUID"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return Record{}, fmt.Errorf("invalid UUID")
		}
		sourceUUID = &parsed
	}

	var year *int
	if raw := value("Year of inscription"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return Record{}, fmt.Errorf("invalid inscription year")
		}
		year = &parsed
	}

	transboundary, err := parseBool(value("Transboundary"))
	if err != nil {
		return Record{}, err
	}

	return Record{
		UNESCOID:         id,
		SourceUUID:       sourceUUID,
		Name:             value("Name (English)"),
		ShortDescription: optional(value("Short description (English)")),
		Description:      optional(value("Description (English)")),
		Justification:    optional(value("Justification for inscription (English)")),
		Category:         category,
		InscriptionYear:  year,
		Transboundary:    transboundary,
		Countries:        countries,
	}, nil
}

func splitList(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func parseBool(value string) (bool, error) {
	switch strings.ToLower(value) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("invalid transboundary value %q", value)
	}
}

// Import upserts parsed records into PostgreSQL.
func Import(ctx context.Context, pool *pgxpool.Pool, records []Record) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	countries := map[string]string{}
	for _, record := range records {
		for _, country := range record.Countries {
			countries[country.Code] = country.Name
		}
	}
	for code, name := range countries {
		if _, err := tx.Exec(ctx, `
			INSERT INTO countries (iso_code, name)
			VALUES ($1, $2)
			ON CONFLICT (iso_code) DO UPDATE SET name = EXCLUDED.name
		`, code, name); err != nil {
			return fmt.Errorf("upsert country %s: %w", code, err)
		}
	}

	for _, record := range records {
		var siteID int64
		err := tx.QueryRow(ctx, `
			INSERT INTO world_heritage_sites (
				unesco_id, source_uuid, name, short_description, description, justification,
				category, inscription_year, transboundary
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			ON CONFLICT (unesco_id) DO UPDATE SET
				source_uuid = EXCLUDED.source_uuid,
				name = EXCLUDED.name,
				short_description = EXCLUDED.short_description,
				description = EXCLUDED.description,
				justification = EXCLUDED.justification,
				category = EXCLUDED.category,
				inscription_year = EXCLUDED.inscription_year,
				transboundary = EXCLUDED.transboundary
			RETURNING id
		`, record.UNESCOID, record.SourceUUID, record.Name, record.ShortDescription, record.Description, record.Justification, record.Category, record.InscriptionYear, record.Transboundary).Scan(&siteID)
		if err != nil {
			return fmt.Errorf("upsert site %d: %w", record.UNESCOID, err)
		}

		if _, err := tx.Exec(ctx, `DELETE FROM site_countries WHERE site_id = $1`, siteID); err != nil {
			return fmt.Errorf("reset site countries %d: %w", record.UNESCOID, err)
		}
		for _, country := range record.Countries {
			if _, err := tx.Exec(ctx, `
				INSERT INTO site_countries (site_id, country_code) VALUES ($1, $2)
			`, siteID, country.Code); err != nil {
				return fmt.Errorf("insert site country %d %s: %w", record.UNESCOID, country.Code, err)
			}
		}
	}

	return tx.Commit(ctx)
}

// ImportFile parses and imports a CSV file.
func ImportFile(ctx context.Context, pool *pgxpool.Pool, r io.Reader) error {
	records, err := Parse(r)
	if err != nil {
		return err
	}
	return Import(ctx, pool, records)
}

// Ensure pgx is referenced for QueryRow scanning compatibility.
var _ = pgx.ErrNoRows
