package router

import (
	"net/http"

	"github.com/hiro111208/heritage-tracker/internal/handler"
	"github.com/hiro111208/heritage-tracker/internal/middleware"
)

// Dependencies are the HTTP collaborators for route registration.
type Dependencies struct {
	Health         *handler.HealthHandler
	Sites          *handler.SiteHandler
	Countries      *handler.CountryHandler
	Visited        *handler.VisitedHandler
	Auth           *middleware.Authenticator
	AllowedOrigins []string
}

// New builds the API mux with baseline middleware.
func New(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", deps.Health)
	mux.HandleFunc("GET /api/v1/countries", deps.Countries.List)

	listSites := http.HandlerFunc(deps.Sites.List)
	getSite := http.HandlerFunc(deps.Sites.Get)
	if deps.Auth != nil {
		mux.Handle("GET /api/v1/sites", deps.Auth.Optional(listSites))
		mux.Handle("GET /api/v1/sites/{siteID}", deps.Auth.Optional(getSite))
	} else {
		mux.Handle("GET /api/v1/sites", listSites)
		mux.Handle("GET /api/v1/sites/{siteID}", getSite)
	}

	if deps.Visited != nil && deps.Auth != nil {
		mux.Handle("GET /api/v1/me/visited-sites", deps.Auth.Required(http.HandlerFunc(deps.Visited.List)))
		mux.Handle("PUT /api/v1/me/visited-sites/{siteID}", deps.Auth.Required(http.HandlerFunc(deps.Visited.Mark)))
		mux.Handle("DELETE /api/v1/me/visited-sites/{siteID}", deps.Auth.Required(http.HandlerFunc(deps.Visited.Unmark)))
		mux.Handle("GET /api/v1/me/statistics", deps.Auth.Required(http.HandlerFunc(deps.Visited.Statistics)))
	}

	var h http.Handler = mux
	h = middleware.CORS(deps.AllowedOrigins)(h)
	h = middleware.SecurityHeaders(h)
	return h
}
