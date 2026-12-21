package middleware

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type contextKey string

const userIDKey contextKey = "userID"

// AuthenticatorConfig configures JWT verification.
type AuthenticatorConfig struct {
	Issuer     string
	Audience   string
	JWKSURL    string
	TestKey    *rsa.PublicKey
	HTTPClient *http.Client
	CacheTTL   time.Duration
}

// Authenticator verifies bearer tokens with JWKS or a development test key.
type Authenticator struct {
	cfg        AuthenticatorConfig
	mu         sync.Mutex
	jwks       keyfunc.Keyfunc
	jwksLoaded time.Time
}

func NewAuthenticator(cfg AuthenticatorConfig) (*Authenticator, error) {
	if cfg.Audience == "" {
		cfg.Audience = "authenticated"
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = 10 * time.Minute
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 5 * time.Second}
	}
	return &Authenticator{cfg: cfg}, nil
}

func (a *Authenticator) Required(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := a.authenticate(r, true)
		if err != nil {
			writeUnauthorized(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, userID)))
	})
}

func (a *Authenticator) Optional(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimSpace(r.Header.Get("Authorization")) == "" {
			next.ServeHTTP(w, r)
			return
		}
		userID, err := a.authenticate(r, true)
		if err != nil {
			writeUnauthorized(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, userID)))
	})
}

func (a *Authenticator) authenticate(r *http.Request, required bool) (string, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		if required {
			return "", errors.New("missing token")
		}
		return "", nil
	}

	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return "", errors.New("malformed authorization header")
	}

	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(strings.TrimSpace(token), claims, a.keyFunc(r.Context()), jwt.WithValidMethods([]string{
		jwt.SigningMethodRS256.Alg(),
		jwt.SigningMethodES256.Alg(),
	}))
	if err != nil || parsed == nil || !parsed.Valid {
		return "", fmt.Errorf("invalid token")
	}

	if err := validateRegisteredClaims(claims, a.cfg.Issuer, a.cfg.Audience); err != nil {
		return "", err
	}

	sub, _ := claims["sub"].(string)
	if _, err := uuid.Parse(sub); err != nil {
		return "", errors.New("invalid subject")
	}
	return sub, nil
}

func (a *Authenticator) keyFunc(ctx context.Context) jwt.Keyfunc {
	return func(token *jwt.Token) (any, error) {
		if strings.TrimSpace(a.cfg.JWKSURL) != "" {
			jwks, err := a.jwksKeyfunc(ctx, token)
			if err == nil {
				key, keyErr := jwks(token)
				if keyErr == nil {
					return key, nil
				}
				if a.cfg.TestKey == nil {
					return nil, keyErr
				}
			} else if a.cfg.TestKey == nil {
				return nil, err
			}
		}
		if a.cfg.TestKey != nil {
			return a.cfg.TestKey, nil
		}
		return nil, errors.New("jwks url is not configured")
	}
}

func (a *Authenticator) jwksKeyfunc(ctx context.Context, token *jwt.Token) (jwt.Keyfunc, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	kid, _ := token.Header["kid"].(string)
	expired := a.jwks == nil || time.Since(a.jwksLoaded) > a.cfg.CacheTTL
	if expired {
		if err := a.refreshJWKS(ctx); err != nil && a.jwks == nil {
			slog.Error("auth.jwks", "err", "jwks unavailable")
			return nil, err
		}
	}

	if a.jwks == nil {
		return nil, errors.New("jwks unavailable")
	}

	if kid != "" {
		if _, err := a.jwks.Keyfunc(token); err != nil {
			if refreshErr := a.refreshJWKS(ctx); refreshErr != nil && a.jwks == nil {
				return nil, refreshErr
			}
		}
	}
	return a.jwks.Keyfunc, nil
}

func (a *Authenticator) refreshJWKS(ctx context.Context) error {
	if strings.TrimSpace(a.cfg.JWKSURL) == "" {
		return errors.New("jwks url is not configured")
	}
	k, err := keyfunc.NewDefaultOverrideCtx(ctx, []string{a.cfg.JWKSURL}, keyfunc.Override{
		Client: a.cfg.HTTPClient,
	})
	if err != nil {
		return err
	}
	a.jwks = k
	a.jwksLoaded = time.Now()
	return nil
}

func validateRegisteredClaims(claims jwt.MapClaims, issuer, audience string) error {
	iss, _ := claims["iss"].(string)
	if issuer == "" || iss != issuer {
		return errors.New("wrong issuer")
	}
	if !audienceMatches(claims["aud"], audience) {
		return errors.New("wrong audience")
	}
	exp, err := claims.GetExpirationTime()
	if err != nil || exp == nil || time.Now().After(exp.Time) {
		return errors.New("expired token")
	}
	return nil
}

func audienceMatches(raw any, expected string) bool {
	switch value := raw.(type) {
	case string:
		return value == expected
	case []any:
		for _, item := range value {
			if s, ok := item.(string); ok && s == expected {
				return true
			}
		}
	}
	return false
}

// UserIDFromContext returns the verified user UUID, if present.
func UserIDFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(userIDKey).(string)
	return value, ok && value != ""
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    "UNAUTHORIZED",
			"message": "Missing or invalid authentication.",
		},
	})
}
