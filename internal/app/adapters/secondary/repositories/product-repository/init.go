package product_repository

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	logger *slog.Logger
	config Config
	db     *pgxpool.Pool
}

type Config struct{}

func New(l *slog.Logger, cfg Config, db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{
		logger: l,
		config: cfg,
		db:     db,
	}
}
