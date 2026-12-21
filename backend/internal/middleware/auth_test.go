package middleware

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestRequiredAuthRejectsMissingMalformedAndInvalidTokens(t *testing.T) {
	key := mustKey(t)
	auth := mustAuth(t, &key.PublicKey, "", "")
	handler := auth.Required(okHandler())

	assertUnauthorized(t, handler, "")
	assertUnauthorized(t, handler, "Token abc")
	assertUnauthorized(t, handler, "Bearer")
	assertUnauthorized(t, handler, "Bearer not-a-jwt")

	expired := signToken(t, key, jwt.MapClaims{
		"sub": "11111111-1111-1111-1111-111111111111",
		"iss": "https://example.supabase.co/auth/v1",
		"aud": "authenticated",
		"exp": time.Now().Add(-time.Minute).Unix(),
	})
	assertUnauthorized(t, handler, "Bearer "+expired)

	wrongIss := signToken(t, key, validClaims(time.Now().Add(time.Hour)))
	claims := validClaims(time.Now().Add(time.Hour))
	claims["iss"] = "https://evil.example"
	wrongIss = signToken(t, key, claims)
	assertUnauthorized(t, handler, "Bearer "+wrongIss)

	claims = validClaims(time.Now().Add(time.Hour))
	claims["aud"] = "anon"
	assertUnauthorized(t, handler, "Bearer "+signToken(t, key, claims))

	other := mustKey(t)
	assertUnauthorized(t, handler, "Bearer "+signToken(t, other, validClaims(time.Now().Add(time.Hour))))

	claims = validClaims(time.Now().Add(time.Hour))
	claims["sub"] = "not-a-uuid"
	assertUnauthorized(t, handler, "Bearer "+signToken(t, key, claims))
}

func TestRequiredAuthPlacesUUIDInContext(t *testing.T) {
	key := mustKey(t)
	auth := mustAuth(t, &key.PublicKey, "", "")
	var got string
	handler := auth.Required(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = UserIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/statistics", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, key, validClaims(time.Now().Add(time.Hour))))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if got != "11111111-1111-1111-1111-111111111111" {
		t.Fatalf("user id = %q", got)
	}
}

func TestOptionalAuthAllowsAnonymousAndRejectsInvalidBearer(t *testing.T) {
	key := mustKey(t)
	auth := mustAuth(t, &key.PublicKey, "", "")
	handler := auth.Optional(okHandler())

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/sites", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("anonymous status = %d", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("anonymous body = %q, want empty success from next handler", rec.Body.String())
	}

	assertUnauthorized(t, handler, "Bearer nope")
	assertUnauthorized(t, handler, "Basic abc")
}

func TestJWKSUnavailableFailsClosedForProtectedRoutes(t *testing.T) {
	auth, err := NewAuthenticator(AuthenticatorConfig{
		Issuer:   "https://example.supabase.co/auth/v1",
		Audience: "authenticated",
		JWKSURL:  "http://127.0.0.1:1/jwks.json",
	})
	if err != nil {
		t.Fatalf("NewAuthenticator: %v", err)
	}

	protected := auth.Required(okHandler())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/statistics", nil)
	req.Header.Set("Authorization", "Bearer abc.def.ghi")
	rec := httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("protected status = %d, want 401", rec.Code)
	}

	public := auth.Optional(okHandler())
	publicRec := httptest.NewRecorder()
	public.ServeHTTP(publicRec, httptest.NewRequest(http.MethodGet, "/api/v1/sites", nil))
	if publicRec.Code != http.StatusNoContent {
		t.Fatalf("public status = %d, want 204", publicRec.Code)
	}
}

func TestJWKSVerificationAcceptsValidToken(t *testing.T) {
	key := mustKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jwksFor(key, "test-key"))
	}))
	t.Cleanup(server.Close)

	auth, err := NewAuthenticator(AuthenticatorConfig{
		Issuer:   "https://example.supabase.co/auth/v1",
		Audience: "authenticated",
		JWKSURL:  server.URL,
	})
	if err != nil {
		t.Fatalf("NewAuthenticator: %v", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, validClaims(time.Now().Add(time.Hour)))
	token.Header["kid"] = "test-key"
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	handler := auth.Required(okHandler())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/statistics", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestJWKSVerificationAcceptsES256TokenWhenTestKeyIsConfigured(t *testing.T) {
	rsaKey := mustKey(t)
	ecKey := mustECKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(ecJWKSFor(ecKey, "test-ec-key"))
	}))
	t.Cleanup(server.Close)

	auth, err := NewAuthenticator(AuthenticatorConfig{
		Issuer:   "https://example.supabase.co/auth/v1",
		Audience: "authenticated",
		JWKSURL:  server.URL,
		TestKey:  &rsaKey.PublicKey,
	})
	if err != nil {
		t.Fatalf("NewAuthenticator: %v", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, validClaims(time.Now().Add(time.Hour)))
	token.Header["kid"] = "test-ec-key"
	signed, err := token.SignedString(ecKey)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	handler := auth.Required(okHandler())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/statistics", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestJWKSVerificationAcceptsES256Token(t *testing.T) {
	key := mustECKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(ecJWKSFor(key, "test-ec-key"))
	}))
	t.Cleanup(server.Close)

	auth, err := NewAuthenticator(AuthenticatorConfig{
		Issuer:   "https://example.supabase.co/auth/v1",
		Audience: "authenticated",
		JWKSURL:  server.URL,
	})
	if err != nil {
		t.Fatalf("NewAuthenticator: %v", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, validClaims(time.Now().Add(time.Hour)))
	token.Header["kid"] = "test-ec-key"
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	handler := auth.Required(okHandler())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/statistics", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
}

func assertUnauthorized(t *testing.T, handler http.Handler, authorization string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("authorization %q status = %d, want 401", authorization, rec.Code)
	}
}

func mustKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

func mustAuth(t *testing.T, key *rsa.PublicKey, issuer, jwks string) *Authenticator {
	t.Helper()
	if issuer == "" {
		issuer = "https://example.supabase.co/auth/v1"
	}
	auth, err := NewAuthenticator(AuthenticatorConfig{
		Issuer:   issuer,
		Audience: "authenticated",
		JWKSURL:  jwks,
		TestKey:  key,
	})
	if err != nil {
		t.Fatalf("NewAuthenticator: %v", err)
	}
	return auth
}

func validClaims(exp time.Time) jwt.MapClaims {
	return jwt.MapClaims{
		"sub": "11111111-1111-1111-1111-111111111111",
		"iss": "https://example.supabase.co/auth/v1",
		"aud": "authenticated",
		"exp": exp.Unix(),
	}
}

func signToken(t *testing.T, key *rsa.PrivateKey, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return signed
}

func jwksFor(key *rsa.PrivateKey, kid string) map[string]any {
	n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())
	return map[string]any{
		"keys": []map[string]string{{
			"kty": "RSA",
			"kid": kid,
			"use": "sig",
			"alg": "RS256",
			"n":   n,
			"e":   e,
		}},
	}
}

func mustECKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate ec key: %v", err)
	}
	return key
}

func ecJWKSFor(key *ecdsa.PrivateKey, kid string) map[string]any {
	return map[string]any{
		"keys": []map[string]string{{
			"kty": "EC",
			"kid": kid,
			"use": "sig",
			"alg": "ES256",
			"crv": "P-256",
			"x":   base64.RawURLEncoding.EncodeToString(paddedCoordinate(key.X)),
			"y":   base64.RawURLEncoding.EncodeToString(paddedCoordinate(key.Y)),
		}},
	}
}

func paddedCoordinate(value *big.Int) []byte {
	buf := make([]byte, 32)
	value.FillBytes(buf)
	return buf
}
