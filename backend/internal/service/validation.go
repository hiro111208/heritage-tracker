package service

import (
	"strconv"
	"strings"
	"unicode"
)

const (
	defaultPage  = 1
	defaultLimit = 20
	maxLimit     = 100
	maxKeyword   = 100
)

func parsePage(raw string) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return defaultPage, nil
	}
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 || page > 1_000_000 {
		return 0, ValidationError{Message: "The page parameter must be greater than or equal to 1."}
	}
	return page, nil
}

func parseLimit(raw string) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return defaultLimit, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 || limit > maxLimit {
		return 0, ValidationError{Message: "The limit parameter must be an integer between 1 and 100."}
	}
	return limit, nil
}

func parseKeyword(raw string) (string, error) {
	keyword := strings.TrimSpace(raw)
	if keyword == "" {
		return "", nil
	}
	if len([]rune(keyword)) > maxKeyword {
		return "", ValidationError{Message: "The keyword parameter must be at most 100 characters."}
	}
	return keyword, nil
}

func parseCountry(raw string) (string, error) {
	country := strings.TrimSpace(raw)
	if country == "" {
		return "", nil
	}
	if len(country) != 2 {
		return "", ValidationError{Message: "The country parameter must be a two-letter ISO code."}
	}
	for _, r := range country {
		if !unicode.IsLetter(r) || r > unicode.MaxASCII {
			return "", ValidationError{Message: "The country parameter must be a two-letter ISO code."}
		}
	}
	return strings.ToUpper(country), nil
}

func parseSiteID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return 0, ValidationError{Message: "The siteID parameter must be a positive integer."}
	}
	return id, nil
}

func totalPages(totalItems, limit int) int {
	if totalItems == 0 {
		return 0
	}
	return (totalItems + limit - 1) / limit
}
