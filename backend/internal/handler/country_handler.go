package handler

import (
	"net/http"

	"github.com/hiro111208/heritage-tracker/internal/service"
)

// CountryHandler serves country filter options.
type CountryHandler struct {
	countries *service.CountryService
}

func NewCountryHandler(countries *service.CountryService) *CountryHandler {
	return &CountryHandler{countries: countries}
}

func (h *CountryHandler) List(w http.ResponseWriter, r *http.Request) {
	countries, err := h.countries.List(r.Context())
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": mapCountries(countries)})
}
