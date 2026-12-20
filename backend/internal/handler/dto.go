package handler

import "github.com/hiro111208/heritage-tracker/internal/domain"

type countryDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type siteSummaryDTO struct {
	ID              int64        `json:"id"`
	Name            string       `json:"name"`
	Category        string       `json:"category"`
	Countries       []countryDTO `json:"countries"`
	InscriptionYear *int         `json:"inscriptionYear"`
	Visited         bool         `json:"visited"`
}

type siteDetailDTO struct {
	ID               int64        `json:"id"`
	Name             string       `json:"name"`
	Category         string       `json:"category"`
	Countries        []countryDTO `json:"countries"`
	InscriptionYear  *int         `json:"inscriptionYear"`
	ShortDescription *string      `json:"shortDescription"`
	Description      *string      `json:"description"`
	Justification    *string      `json:"justification"`
	Visited          bool         `json:"visited"`
}

type paginationDTO struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

func mapCountries(countries []domain.Country) []countryDTO {
	out := make([]countryDTO, 0, len(countries))
	for _, country := range countries {
		out = append(out, countryDTO{Code: country.Code, Name: country.Name})
	}
	return out
}

func mapSiteSummary(site domain.Site) siteSummaryDTO {
	return siteSummaryDTO{
		ID:              site.ID,
		Name:            site.Name,
		Category:        site.Category,
		Countries:       mapCountries(site.Countries),
		InscriptionYear: site.InscriptionYear,
		Visited:         site.Visited,
	}
}

func mapSiteDetail(site domain.Site) siteDetailDTO {
	return siteDetailDTO{
		ID:               site.ID,
		Name:             site.Name,
		Category:         site.Category,
		Countries:        mapCountries(site.Countries),
		InscriptionYear:  site.InscriptionYear,
		ShortDescription: site.ShortDescription,
		Description:      site.Description,
		Justification:    site.Justification,
		Visited:          site.Visited,
	}
}
