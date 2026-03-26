package app

import (
	"context"
	"log/slog"

	http_adapter "github.com/rostislaved/go-clean-architecture/internal/app/adapters/primary/http-adapter"
	product_repository "github.com/rostislaved/go-clean-architecture/internal/app/adapters/secondary/repositories/product-repository"
	"github.com/rostislaved/go-clean-architecture/internal/app/application/usecases"
	"github.com/rostislaved/go-clean-architecture/internal/app/config"
	"github.com/rostislaved/go-clean-architecture/internal/pkg/postgres"
	"github.com/rostislaved/graceful"
)

type App struct {
	HttpAdapter *http_adapter.HttpAdapter
}

func New(l *slog.Logger) (App, error) {
	cfg, err := config.New()
	if err != nil {
		return App{}, err
	}

	db, err := postgres.Pgx(l, cfg.Infrastructure.Databases.Postgres)
	if err != nil {
		return App{}, err
	}

	productRepository := product_repository.New(l, cfg.Adapters.Secondary.ProductConfig, db)

	usecases := usecases.New(
		l,
		cfg.Application.UseCases,
		productRepository,
	)

	httpAdapter := http_adapter.New(l, cfg.Adapters.Primary.HttpAdapter, usecases)

	return App{
		HttpAdapter: httpAdapter,
	}, nil
}

func (a App) Start() error {
	gr := graceful.New(
		graceful.NewProcess(a.HttpAdapter),
	)

	err := gr.Start(context.Background())
	if err != nil {
		return err
	}

	return nil
}
