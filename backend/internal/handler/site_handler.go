package handler

import (
	"errors"
	"net/http"

	"github.com/hiro111208/heritage-tracker/internal/middleware"
	"github.com/hiro111208/heritage-tracker/internal/service"
)

// SiteHandler serves catalogue list and detail endpoints.
type SiteHandler struct {
	sites *service.SiteService
}

func NewSiteHandler(sites *service.SiteService) *SiteHandler {
	return &SiteHandler{sites: sites}
}

func (h *SiteHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	result, err := h.sites.List(r.Context(), service.ListQuery{
		Keyword: query.Get("keyword"),
		Country: query.Get("country"),
		Page:    query.Get("page"),
		Limit:   query.Get("limit"),
		UserID:  optionalUserID(r),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	items := make([]siteSummaryDTO, 0, len(result.Items))
	for _, site := range result.Items {
		items = append(items, mapSiteSummary(site))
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

func (h *SiteHandler) Get(w http.ResponseWriter, r *http.Request) {
	site, err := h.sites.Get(r.Context(), r.PathValue("siteID"), optionalUserID(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": mapSiteDetail(site)})
}

func optionalUserID(r *http.Request) *string {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		return nil
	}
	return &userID
}

func writeServiceError(w http.ResponseWriter, err error) {
	var validation service.ValidationError
	switch {
	case errors.As(err, &validation):
		writeError(w, http.StatusBadRequest, codeValidation, validation.Message)
	case errors.Is(err, service.ErrValidation):
		writeError(w, http.StatusBadRequest, codeValidation, "Invalid request.")
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, codeNotFound, "Requested property does not exist.")
	default:
		writeInternalError(w, err)
	}
}
