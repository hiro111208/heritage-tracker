package handler_test

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/hiro111208/heritage-tracker/internal/handler"
	"github.com/hiro111208/heritage-tracker/internal/middleware"
	"github.com/hiro111208/heritage-tracker/internal/postgres"
	"github.com/hiro111208/heritage-tracker/internal/router"
	"github.com/hiro111208/heritage-tracker/internal/service"
	"github.com/hiro111208/heritage-tracker/tests/testdb"
)

func TestVisitedEndpointsRequireAuthAndIsolateUsers(t *testing.T) {
	api, key := newVisitedAPI(t)

	assertMethodStatus(t, api, http.MethodGet, "/api/v1/me/visited-sites", "", http.StatusUnauthorized)
	assertMethodStatus(t, api, http.MethodPut, "/api/v1/me/visited-sites/1", "", http.StatusUnauthorized)
	assertMethodStatus(t, api, http.MethodDelete, "/api/v1/me/visited-sites/1", "", http.StatusUnauthorized)
	assertMethodStatus(t, api, http.MethodGet, "/api/v1/me/statistics", "", http.StatusUnauthorized)

	tokenA := signTestToken(t, key, "11111111-1111-1111-1111-111111111111")
	tokenB := signTestToken(t, key, "22222222-2222-2222-2222-222222222222")

	sites := httptest.NewRecorder()
	api.ServeHTTP(sites, httptest.NewRequest(http.MethodGet, "/api/v1/sites?limit=1", nil))
	var list struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(sites.Body.Bytes(), &list); err != nil || len(list.Data) == 0 {
		t.Fatalf("list sites: %v %s", err, sites.Body.String())
	}
	siteID := list.Data[0].ID

	put := httptest.NewRequest(http.MethodPut, "/api/v1/me/visited-sites/"+itoa(siteID), bytes.NewBufferString(`{"user_id":"22222222-2222-2222-2222-222222222222"}`))
	put.Header.Set("Authorization", "Bearer "+tokenA)
	putRec := httptest.NewRecorder()
	api.ServeHTTP(putRec, put)
	if putRec.Code != http.StatusNoContent || putRec.Body.Len() != 0 {
		t.Fatalf("put status=%d body=%q", putRec.Code, putRec.Body.String())
	}

	dup := httptest.NewRequest(http.MethodPut, "/api/v1/me/visited-sites/"+itoa(siteID), nil)
	dup.Header.Set("Authorization", "Bearer "+tokenA)
	dupRec := httptest.NewRecorder()
	api.ServeHTTP(dupRec, dup)
	if dupRec.Code != http.StatusNoContent {
		t.Fatalf("duplicate put status=%d", dupRec.Code)
	}

	statsA := authorizedJSON(t, api, http.MethodGet, "/api/v1/me/statistics", tokenA)
	if statsA["data"].(map[string]any)["visitedSitesCount"].(float64) != 1 {
		t.Fatalf("stats A = %#v", statsA)
	}
	statsB := authorizedJSON(t, api, http.MethodGet, "/api/v1/me/statistics", tokenB)
	if statsB["data"].(map[string]any)["visitedSitesCount"].(float64) != 0 {
		t.Fatalf("stats B = %#v", statsB)
	}

	detail := httptest.NewRequest(http.MethodGet, "/api/v1/sites/"+itoa(siteID), nil)
	detail.Header.Set("Authorization", "Bearer "+tokenA)
	detailRec := httptest.NewRecorder()
	api.ServeHTTP(detailRec, detail)
	var detailPayload struct {
		Data struct {
			Visited bool `json:"visited"`
		} `json:"data"`
	}
	_ = json.Unmarshal(detailRec.Body.Bytes(), &detailPayload)
	if !detailPayload.Data.Visited {
		t.Fatal("authenticated detail should be visited for user A")
	}

	delB := httptest.NewRequest(http.MethodDelete, "/api/v1/me/visited-sites/"+itoa(siteID), nil)
	delB.Header.Set("Authorization", "Bearer "+tokenB)
	delBRec := httptest.NewRecorder()
	api.ServeHTTP(delBRec, delB)
	if delBRec.Code != http.StatusNoContent {
		t.Fatalf("user B delete status=%d", delBRec.Code)
	}
	statsA = authorizedJSON(t, api, http.MethodGet, "/api/v1/me/statistics", tokenA)
	if statsA["data"].(map[string]any)["visitedSitesCount"].(float64) != 1 {
		t.Fatal("user B deleted user A's visit")
	}

	missing := httptest.NewRequest(http.MethodPut, "/api/v1/me/visited-sites/999999", nil)
	missing.Header.Set("Authorization", "Bearer "+tokenA)
	missingRec := httptest.NewRecorder()
	api.ServeHTTP(missingRec, missing)
	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("missing site put status=%d", missingRec.Code)
	}

	unknownDelete := httptest.NewRequest(http.MethodDelete, "/api/v1/me/visited-sites/999999", nil)
	unknownDelete.Header.Set("Authorization", "Bearer "+tokenA)
	unknownDeleteRec := httptest.NewRecorder()
	api.ServeHTTP(unknownDeleteRec, unknownDelete)
	if unknownDeleteRec.Code != http.StatusNoContent || unknownDeleteRec.Body.Len() != 0 {
		t.Fatalf("unknown delete status=%d body=%q", unknownDeleteRec.Code, unknownDeleteRec.Body.String())
	}
}

func newVisitedAPI(t *testing.T) (http.Handler, *rsa.PrivateKey) {
	t.Helper()
	pool := testdb.Open(t)
	testdb.Reset(t, pool)
	seedHTTPCatalogue(t, pool)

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

	siteRepo := postgres.NewSiteRepository(pool)
	countryRepo := postgres.NewCountryRepository(pool)
	visitedRepo := postgres.NewVisitedRepository(pool)
	return router.New(router.Dependencies{
		Health:         handler.NewHealthHandler(pool),
		Sites:          handler.NewSiteHandler(service.NewSiteService(siteRepo)),
		Countries:      handler.NewCountryHandler(service.NewCountryService(countryRepo)),
		Visited:        handler.NewVisitedHandler(service.NewVisitedService(siteRepo, visitedRepo)),
		Auth:           auth,
		AllowedOrigins: []string{"http://localhost:5173"},
	}), key
}

func signTestToken(t *testing.T, key *rsa.PrivateKey, sub string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub": sub,
		"iss": "https://example.supabase.co/auth/v1",
		"aud": "authenticated",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return signed
}

func authorizedJSON(t *testing.T, api http.Handler, method, path, token string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s %s status=%d body=%s", method, path, rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return payload
}

func assertMethodStatus(t *testing.T, api http.Handler, method, path, token string, want int) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, path, rec.Code, want, rec.Body.String())
	}
}

func itoa(id int64) string {
	return jsonNumber(id)
}

func jsonNumber(id int64) string {
	b, _ := json.Marshal(id)
	return string(b)
}
