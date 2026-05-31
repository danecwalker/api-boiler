package app

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"

	"github.com/your-org/api-boilerplate/internal/features/health"
	"github.com/your-org/api-boilerplate/internal/features/users"
	"github.com/your-org/api-boilerplate/internal/platform/config"
	"github.com/your-org/api-boilerplate/internal/platform/database"
	"github.com/your-org/api-boilerplate/internal/platform/logger"
	"github.com/your-org/api-boilerplate/internal/platform/server"
	"github.com/your-org/api-boilerplate/internal/platform/web"
)

// Application is the dependency-injection container for the process.
// Keep construction here and business logic inside feature packages.
type Application struct {
	Config config.Config
	Logger zerolog.Logger
	DB     *database.DB
	Router *chi.Mux
	Server *http.Server
}

func New(ctx context.Context) (*Application, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	log := logger.New(cfg.App.Environment, cfg.App.LogLevel)

	db, err := database.Connect(ctx, cfg.Database.URL, log)
	if err != nil {
		return nil, err
	}

	renderer, err := web.NewRenderer()
	if err != nil {
		return nil, err
	}

	router := server.NewRouter(cfg, log, renderer)

	// Feature registration is explicit: each vertical slice owns its routes,
	// handlers, services, repositories, DTOs, and domain types.
	userService := users.NewService(users.NewRepository(db))
	health.RegisterRoutes(router, health.NewHandler(db.SQL))
	users.RegisterRoutes(router, users.NewHandler(userService))
	users.RegisterPageRoutes(router, users.NewPageHandler(userService, renderer))

	httpServer := server.NewHTTPServer(cfg, router)

	return &Application{Config: cfg, Logger: log, DB: db, Router: router, Server: httpServer}, nil
}

func (a *Application) Close() {
	if a.DB != nil {
		a.DB.Close()
	}
}
