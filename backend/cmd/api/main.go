package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hiro111208/heritage-tracker/internal/config"
	"github.com/hiro111208/heritage-tracker/internal/handler"
	"github.com/hiro111208/heritage-tracker/internal/middleware"
	"github.com/hiro111208/heritage-tracker/internal/postgres"
	"github.com/hiro111208/heritage-tracker/internal/router"
	"github.com/hiro111208/heritage-tracker/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config.load", "err", err.Error())
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database.open", "err", "database unavailable")
		os.Exit(1)
	}
	defer pool.Close()

	authCfg := middleware.AuthenticatorConfig{
		Issuer:   cfg.JWTIssuer,
		Audience: cfg.JWTAudience,
		JWKSURL:  cfg.JWKSURL,
	}
	if cfg.AllowsTestKeys() {
		publicKey, err := middleware.ParseRSAPublicKeyPEM(cfg.TestJWTPublicKeyPEM)
		if err != nil {
			logger.Error("auth.test_key", "err", "invalid test public key")
			os.Exit(1)
		}
		authCfg.TestKey = publicKey
	}

	auth, err := middleware.NewAuthenticator(authCfg)
	if err != nil {
		logger.Error("auth.init", "err", err.Error())
		os.Exit(1)
	}

	siteRepo := postgres.NewSiteRepository(pool)
	countryRepo := postgres.NewCountryRepository(pool)
	visitedRepo := postgres.NewVisitedRepository(pool)

	api := router.New(router.Dependencies{
		Health:         handler.NewHealthHandler(pool),
		Sites:          handler.NewSiteHandler(service.NewSiteService(siteRepo)),
		Countries:      handler.NewCountryHandler(service.NewCountryService(countryRepo)),
		Visited:        handler.NewVisitedHandler(service.NewVisitedService(siteRepo, visitedRepo)),
		Auth:           auth,
		AllowedOrigins: cfg.CORSAllowedOrigins,
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("server.start", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server.listen", "err", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server.shutdown", "err", err.Error())
		os.Exit(1)
	}
}
