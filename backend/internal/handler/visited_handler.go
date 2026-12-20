package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/hiro111208/heritage-tracker/internal/middleware"
	"github.com/hiro111208/heritage-tracker/internal/service"
)

// VisitedHandler serves authenticated visited-site endpoints.
type VisitedHandler struct {
	visited *service.VisitedService
}

func NewVisitedHandler(visited *service.VisitedService) *VisitedHandler {
	return &VisitedHandler{visited: visited}
}

type visitedSiteDTO struct {
	ID              int64        `json:"id"`
	Name            string       `json:"name"`
	Category        string       `json:"category"`
	Countries       []countryDTO `json:"countries"`
	InscriptionYear *int         `json:"inscriptionYear"`
	Visited         bool         `json:"visited"`
	VisitedAt       string       `json:"visitedAt"`
}

func (h *VisitedHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, codeUnauthorized, "Missing or invalid authentication.")
		return
	}
	query := r.URL.Query()
	result, err := h.visited.List(r.Context(), userID, query.Get("page"), query.Get("limit"))
	if err != nil {
		writeVisitedError(w, err)
		return
	}
	items := make([]visitedSiteDTO, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, visitedSiteDTO{
			ID:              item.ID,
			Name:            item.Name,
			Category:        item.Category,
			Countries:       mapCountries(item.Countries),
			InscriptionYear: item.InscriptionYear,
			Visited:         true,
			VisitedAt:       item.VisitedAt.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": items,
		"pagination": paginationDTO{
			Page:       result.Pagination.Page,
			Limit:      result.Pagination.Limit,
			TotalItems: result.Pagination.TotalItems,
			TotalPages: result.Pagination.TotalPages,
		},
	})
}

func (h *VisitedHandler) Mark(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, codeUnauthorized, "Missing or invalid authentication.")
		return
	}
	if err := h.visited.Mark(r.Context(), userID, r.PathValue("siteID")); err != nil {
		writeVisitedError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *VisitedHandler) Unmark(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, codeUnauthorized, "Missing or invalid authentication.")
		return
	}
	if err := h.visited.Unmark(r.Context(), userID, r.PathValue("siteID")); err != nil {
		writeVisitedError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *VisitedHandler) Statistics(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, codeUnauthorized, "Missing or invalid authentication.")
		return
	}
	count, err := h.visited.Statistics(r.Context(), userID)
	if err != nil {
		writeVisitedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]int{"visitedSitesCount": count},
	})
}

func writeVisitedError(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrUnauthorized) {
		writeError(w, http.StatusUnauthorized, codeUnauthorized, "Missing or invalid authentication.")
		return
	}
	writeServiceError(w, err)
}
