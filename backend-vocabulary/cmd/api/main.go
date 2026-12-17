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

	"github.com/shodruzhoshimzoda/vocabulary/internal/config"
	"github.com/shodruzhoshimzoda/vocabulary/internal/repository/postgres"
	service_word "github.com/shodruzhoshimzoda/vocabulary/internal/service/word"

	"github.com/shodruzhoshimzoda/vocabulary/internal/transport/http/handler"
	"github.com/shodruzhoshimzoda/vocabulary/internal/ai/gemini"
	"github.com/shodruzhoshimzoda/vocabulary/internal/service/explain"
	"github.com/shodruzhoshimzoda/vocabulary/internal/service/collection"

	"github.com/shodruzhoshimzoda/vocabulary/internal/service/auth"
)



func main() {

	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}

}

func run(log *slog.Logger) error {

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx,stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	pool, err := postgres.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}


	defer pool.Close()
	log.Info("Connection to DB was successfully")

	wordRepo := postgres.NewWordRepo(pool)
	wordSevice := service_word.NewWordService(wordRepo)
	wordHandler := handler.NewWordHandler(wordSevice, log)

	geminiClient := gemini.NewClient(cfg.GeminiAPIKey, cfg.GeminiModel, cfg.GeminiBaseURL)
	explainService := explain.NewService(geminiClient, wordRepo)
	explainHandler := handler.NewExplainHandler(explainService, log)

	// collections
	collectionRepo := postgres.NewCollectionRepo(pool)
	collectionService := collection.NewService(collectionRepo)
	collectionHandler := handler.NewCollectionHandler(collectionService, log)

	sessionTTL := time.Duration(cfg.SessionDays) * 24 * time.Hour
	authService, err := auth.NewService(postgres.NewUserRepo(pool), cfg.RegistrationEnabled, sessionTTL)
	if err != nil {
		return err
	}
	authHandler := handler.NewAuthHandler(authService, log, cfg.CookieSecure, sessionTTL, cfg.AuthRateLimit)

	
	router := handler.NewRouter(wordHandler, collectionHandler, explainHandler, authHandler, log, cfg.CORSOrigin)

	srv := &http.Server{
		Addr: cfg.HttpAddr,
		Handler: router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout: 60 *time.Second,
	}


	errCh := make(chan error, 1)
	go func ()  {
		log.Info("Server started", "addr",cfg.HttpAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err :=	<- errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	case <-ctx.Done():
		log.Info("shutting down")
		shutDownCtx, cancel := context.WithTimeout(context.Background(), 10 * time.Second)
		defer cancel()


		return srv.Shutdown(shutDownCtx)
	}




}
