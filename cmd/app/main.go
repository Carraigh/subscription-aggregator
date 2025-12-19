package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/carraigh/subscription-aggregator/cmd/app/docs"
	"github.com/carraigh/subscription-aggregator/internal/config"
	"github.com/carraigh/subscription-aggregator/internal/handler"
	"github.com/carraigh/subscription-aggregator/internal/repository"
	"github.com/carraigh/subscription-aggregator/internal/service"
	"github.com/carraigh/subscription-aggregator/pkg/logging"
	_ "github.com/lib/pq"
	"github.com/swaggo/http-swagger/v2"
)

// @title Subscription Aggregator API
// @version 1.0
// @description REST-сервис для агрегации данных об онлайн-подписках пользователей
// @host localhost:8080
// @BasePath /
// @schemes http
func main() {
	cfg := config.Load()
	logger := logging.NewLogger()

	var db *sql.DB
	var err error
	dsn := "postgres://" + cfg.DBUser + ":" + cfg.DBPassword + "@" +
		cfg.DBHost + ":" + cfg.DBPort + "/" + cfg.DBName + "?sslmode=disable"

	logger.Info("connecting to database", "dsn", dsn)

	for i := 0; i < 30; i++ {
		db, err = sql.Open("postgres", dsn)
		if err != nil {
			logger.Warn("failed to open DB", "error", err, "attempt", i+1)
			time.Sleep(1 * time.Second)
			continue
		}

		err = db.Ping()
		if err == nil {
			logger.Info("connected to database")
			break
		}

		logger.Warn("waiting for database...", "error", err, "attempt", i+1)
		db.Close()
		time.Sleep(1 * time.Second)
	}

	if err != nil || db == nil {
		logger.Error("failed to connect to database after 30 attempts", "error", err)
		os.Exit(1)
	}

	defer func() {
		if db != nil {
			db.Close()
		}
	}()

	_, err = db.Exec(`
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
		CREATE TABLE IF NOT EXISTS subscriptions (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			service_name TEXT NOT NULL,
			price INTEGER NOT NULL CHECK (price > 0),
			user_id UUID NOT NULL,
			start_date TEXT NOT NULL,
			end_date TEXT,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		logger.Error("failed to create table", "error", err)
		os.Exit(1)
	}
	logger.Info("table subscriptions ensured")

	repo := repository.New(db)
	svc := service.New(repo)
	h := handler.New(svc, logger)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", h.Ping)
	mux.HandleFunc("POST /subscriptions", h.CreateSubscription)
	mux.HandleFunc("GET /subscriptions", h.ListSubscriptions)
	mux.HandleFunc("GET /subscriptions/{id}", h.GetSubscription)
	mux.HandleFunc("PATCH /subscriptions/{id}/end", h.UpdateSubscriptionEndDate)
	mux.HandleFunc("DELETE /subscriptions/{id}", h.DeleteSubscription)
	mux.HandleFunc("GET /subscriptions/aggregate", h.AggregateSubscriptions)

	// Swagger UI — основной хендлер
	mux.Handle("/swagger/", http.StripPrefix("/swagger", httpSwagger.WrapHandler))

	// Явная отдача swagger.json и swagger.yaml
	mux.HandleFunc("GET /swagger/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./swagger.json")
	})
	mux.HandleFunc("GET /swagger/swagger.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./swagger.yaml")
	})

	// Перенаправляем /swagger/doc.json → /swagger/swagger.json (для Swagger UI)
	mux.HandleFunc("GET /swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/swagger.json", http.StatusMovedPermanently)
	})

	// Health-check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: mux,
	}

	go func() {
		logger.Info("server starting", "port", cfg.ServerPort)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	logger.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("server shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
