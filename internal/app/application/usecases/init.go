package usecases

import (
	"context"
	"log/slog"
	"time"

	"github.com/rostislaved/go-clean-architecture/internal/app/domain/product"
)

type UseCases struct {
	logger            *slog.Logger
	config            Config
	productRepository productRepository
}

type Config struct {
	UpdateInterval time.Duration
}

type productRepository interface {
	Create(ctx context.Context, p product.Product) (product.Product, error)
	GetByID(ctx context.Context, id int64) (product.Product, error)
	GetAll(ctx context.Context) ([]product.Product, error)
	Update(ctx context.Context, p product.Product) error
	Delete(ctx context.Context, id int64) error
}

func New(
	l *slog.Logger,
	cfg Config,
	productRepo productRepository,
) *UseCases {
	return &UseCases{
		logger:            l,
		config:            cfg,
		productRepository: productRepo,
	}
}
