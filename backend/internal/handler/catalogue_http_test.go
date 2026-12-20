package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"crypto/rand"
	"crypto/rsa"

	"github.com/hiro111208/heritage-tracker/internal/handler"
	"github.com/hiro111208/heritage-tracker/internal/middleware"
	"github.com/hiro111208/heritage-tracker/internal/postgres"
	"github.com/hiro111208/heritage-tracker/internal/router"
	"github.com/hiro111208/heritage-tracker/internal/service"
	"github.com/hiro111208/heritage-tracker/tests/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPublicCatalogueAndCountriesWithoutToken(t *testing.T) {
	api := newTestAPI(t)

	countries := httptest.NewRecorder()
	api.ServeHTTP(countries, httptest.NewRequest(http.MethodGet, "/api/v1/countries", nil))
	if countries.Code != http.StatusOK {
		t.Fatalf("countries status = %d", countries.Code)
	}

	sites := httptest.NewRecorder()
	api.ServeHTTP(sites, httptest.NewRequest(http.MethodGet, "/api/v1/sites", nil))
	if sites.Code != http.StatusOK {
		t.Fatalf("sites status = %d body=%s", sites.Code, sites.Body.String())
	}

	var payload struct {
		Data []struct {
			Visited bool `json:"visited"`
		} `json:"data"`
		Pagination struct {
			Page  int `json:"page"`
			Limit int `json:"limit"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(sites.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode sites: %v", err)
	}
	if payload.Pagination.Page != 1 || payload.Pagination.Limit != 20 {
		t.Fatalf("pagination = %+v", payload.Pagination)
	}
	if len(payload.Data) == 0 {
		t.Fatal("expected catalogue rows")
	}
	for _, item := range payload.Data {
		if item.Visited {
			t.Fatal("anonymous catalogue must return visited=false")
		}
	}
}

func TestCatalogueValidationAndHealth(t *testing.T) {
	api := newTestAPI(t)

	assertStatus(t, api, "/api/v1/sites?page=abc", http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites?limit=0", http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites?limit=101", http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites?country=J", http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites?country=JPN", http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites/abc", http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites/0", http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites/-1", http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites/999999", http.StatusNotFound)
	assertStatus(t, api, "/healthz", http.StatusOK)
	assertStatus(t, api, "/api/v1/sites?limit=1", http.StatusOK)
	assertStatus(t, api, "/api/v1/sites?limit=100", http.StatusOK)
	assertStatus(t, api, "/api/v1/sites?keyword="+strings.Repeat("a", 100), http.StatusOK)
	assertStatus(t, api, "/api/v1/sites?keyword="+strings.Repeat("a", 101), http.StatusBadRequest)
	assertStatus(t, api, "/api/v1/sites?country=jp", http.StatusOK)

	invalid := httptest.NewRequest(http.MethodGet, "/api/v1/sites", nil)
	invalid.Header.Set("Authorization", "Bearer not-a-jwt")
	invalidRec := httptest.NewRecorder()
	api.ServeHTTP(invalidRec, invalid)
	if invalidRec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid optional auth status = %d, want 401", invalidRec.Code)
	}

	empty := httptest.NewRecorder()
	api.ServeHTTP(empty, httptest.NewRequest(http.MethodGet, "/api/v1/sites?country=ZZ", nil))
	if empty.Code != http.StatusOK {
		t.Fatalf("country=ZZ status = %d", empty.Code)
	}
	var emptyPayload struct {
		Data       []any `json:"data"`
		Pagination struct {
			TotalItems int `json:"totalItems"`
			TotalPages int `json:"totalPages"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(empty.Body.Bytes(), &emptyPayload); err != nil {
		t.Fatalf("decode empty: %v", err)
	}
	if len(emptyPayload.Data) != 0 || emptyPayload.Pagination.TotalItems != 0 || emptyPayload.Pagination.TotalPages != 0 {
		t.Fatalf("empty payload = %+v", emptyPayload)
	}

	past := httptest.NewRecorder()
	api.ServeHTTP(past, httptest.NewRequest(http.MethodGet, "/api/v1/sites?page=9", nil))
	if past.Code != http.StatusOK {
		t.Fatalf("page past end status = %d", past.Code)
	}
	var pastPayload struct {
		Data       []any `json:"data"`
		Pagination struct {
			TotalItems int `json:"totalItems"`
			TotalPages int `json:"totalPages"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(past.Body.Bytes(), &pastPayload); err != nil {
		t.Fatalf("decode past page: %v", err)
	}
	if len(pastPayload.Data) != 0 || pastPayload.Pagination.TotalItems == 0 || pastPayload.Pagination.TotalPages == 0 {
		t.Fatalf("past page payload = %+v", pastPayload)
	}
}

func TestSecurityHeadersAndCORS(t *testing.T) {
	api := newTestAPI(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/countries", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("missing frame denial")
	}
	if rec.Header().Get("Referrer-Policy") == "" {
		t.Fatal("missing referrer policy")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("CORS allow origin = %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	denied := httptest.NewRequest(http.MethodGet, "/api/v1/countries", nil)
	denied.Header.Set("Origin", "http://evil.example")
	deniedRec := httptest.NewRecorder()
	api.ServeHTTP(deniedRec, denied)
	if deniedRec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unexpected CORS allow for disallowed origin")
	}
}

func newTestAPI(t *testing.T) http.Handler {
	t.Helper()
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedHTTPCatalogue(t, pool)

	siteRepo := postgres.NewSiteRepository(pool)
	countryRepo := postgres.NewCountryRepository(pool)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	auth, err := middleware.NewAuthenticator(middleware.AuthenticatorConfig{
		Issuer:   "https://example.supabase.co/auth/v1",
		Audience: "authenticated",
		TestKey:  &key.PublicKey,
	})
	if err != nil {
		t.Fatalf("authenticator: %v", err)
	}
	return router.New(router.Dependencies{
		Health:         handler.NewHealthHandler(pool),
		Sites:          handler.NewSiteHandler(service.NewSiteService(siteRepo)),
		Countries:      handler.NewCountryHandler(service.NewCountryService(countryRepo)),
		Auth:           auth,
		AllowedOrigins: []string{"http://localhost:5173"},
	})
}

func seedHTTPCatalogue(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "../../tests/fixtures/catalogue.sql")
	sqlBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if _, err := pool.Exec(context.Background(), string(sqlBytes)); err != nil {
		t.Fatalf("seed catalogue: %v", err)
	}
}

func assertStatus(t *testing.T, api http.Handler, path string, want int) {
	t.Helper()
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != want {
		t.Fatalf("%s status = %d, want %d body=%s", path, rec.Code, want, rec.Body.String())
	}
}
