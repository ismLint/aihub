package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ismlint/aihub/backend/internal/auth"
	"github.com/ismlint/aihub/backend/internal/config"
	"github.com/ismlint/aihub/backend/internal/database"
	"github.com/ismlint/aihub/backend/internal/handler"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	repositories := repository.NewPostgresRepositories(db)
	tokenManager, err := auth.NewTokenManager(auth.TokenConfig{Secret: cfg.JWTSecret, Issuer: cfg.JWTIssuer, Audience: cfg.JWTAudience, AccessTTL: cfg.AccessTokenTTL})
	if err != nil {
		return err
	}
	authService := auth.NewSessionService(repositories.Users, repositories.Sessions, tokenManager, cfg.RefreshTokenTTL)
	authHandler := handler.NewAuthHandler(authService)
	authRoutes := http.NewServeMux()
	authRoutes.HandleFunc("/register", handler.Register(authService))
	authRoutes.HandleFunc("/login", authHandler.Login)
	authRoutes.HandleFunc("/refresh", authHandler.Refresh)
	authRoutes.Handle("/logout", middleware.Authenticate(tokenManager)(http.HandlerFunc(authHandler.Logout)))
	authRoutes.Handle("/me", middleware.Authenticate(tokenManager)(http.HandlerFunc(authHandler.Me)))
	httpServer := server.NewHTTPServer(cfg.HTTPAddr, cfg.HTTPReadTimeout, cfg.HTTPReadHeaderTimeout, cfg.HTTPWriteTimeout, cfg.HTTPIdleTimeout, server.NewRouter(db, logger, authRoutes))
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("http server starting", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTPShutdownTimeout)
		defer cancel()
		logger.Info("http server shutting down")
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return nil
	}
}
