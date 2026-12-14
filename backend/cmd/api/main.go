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
	chatservice "github.com/ismlint/aihub/backend/internal/chat"
	"github.com/ismlint/aihub/backend/internal/config"
	"github.com/ismlint/aihub/backend/internal/conversations"
	"github.com/ismlint/aihub/backend/internal/credentials"
	providercrypto "github.com/ismlint/aihub/backend/internal/crypto"
	"github.com/ismlint/aihub/backend/internal/database"
	"github.com/ismlint/aihub/backend/internal/gateway"
	"github.com/ismlint/aihub/backend/internal/handler"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/providers"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/server"
	"github.com/ismlint/aihub/backend/internal/users"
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
	userHandler := handler.NewUserHandler(users.NewService(repositories.Users, repositories.Sessions))
	secretBox, err := providercrypto.NewSecretBox(cfg.ProviderEncryptionKey)
	if err != nil {
		return err
	}
	providerHandler := handler.NewProviderConnectionHandler(credentials.NewService(repositories.Connections, secretBox))
	providerClient := &http.Client{Timeout: cfg.ProviderHTTPTimeout}
	gatewayService := gateway.NewService(repositories.Connections, secretBox,
		providers.NewOpenAIAdapter(providerClient, ""), providers.NewGeminiAdapter(providerClient, ""),
		providers.NewAnthropicAdapter(providerClient, ""), providers.NewDeepSeekAdapter(providerClient, ""))
	conversationService := conversations.NewService(repositories.Conversations, repositories.Messages, repositories.Connections)
	historyChatService := chatservice.NewService(gatewayService, conversationService)
	chatHandler := handler.NewChatHandler(gatewayService, historyChatService)
	conversationHandler := handler.NewConversationHandler(conversationService)
	gatewayService.SetStreamTimeout(cfg.ProviderStreamTimeout)
	authRoutes := http.NewServeMux()
	authRoutes.HandleFunc("/register", handler.Register(authService))
	authRoutes.HandleFunc("/login", authHandler.Login)
	authRoutes.HandleFunc("/refresh", authHandler.Refresh)
	authRoutes.Handle("/logout", middleware.Authenticate(tokenManager)(http.HandlerFunc(authHandler.Logout)))
	authRoutes.Handle("/me", middleware.Authenticate(tokenManager)(http.HandlerFunc(authHandler.Me)))
	userRoutes := http.NewServeMux()
	protectedUserHandler := middleware.Authenticate(tokenManager)
	userRoutes.Handle("/me", protectedUserHandler(http.HandlerFunc(userHandler.Profile)))
	userRoutes.Handle("/me/password", protectedUserHandler(http.HandlerFunc(userHandler.Password)))
	providerRoutes := http.NewServeMux()
	protectedProviderHandler := middleware.Authenticate(tokenManager)(http.HandlerFunc(providerHandler.Connections))
	providerRoutes.Handle("/connections", protectedProviderHandler)
	providerRoutes.Handle("/connections/", protectedProviderHandler)
	chatRoutes := http.NewServeMux()
	chatRoutes.Handle("/completions", middleware.Authenticate(tokenManager)(http.HandlerFunc(chatHandler.Completions)))
	chatRoutes.Handle("/completions/stream", middleware.Authenticate(tokenManager)(http.HandlerFunc(chatHandler.Stream)))
	conversationRoutes := http.NewServeMux()
	conversationRoutes.Handle("/", middleware.Authenticate(tokenManager)(http.HandlerFunc(conversationHandler.Conversations)))
	httpServer := server.NewHTTPServer(cfg.HTTPAddr, cfg.HTTPReadTimeout, cfg.HTTPReadHeaderTimeout, cfg.HTTPWriteTimeout, cfg.HTTPIdleTimeout, server.NewRouter(db, logger, authRoutes, userRoutes, providerRoutes, chatRoutes, conversationRoutes))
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
