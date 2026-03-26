package product_repository

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/rostislaved/go-clean-architecture/internal/app/application/usecases"
	"github.com/rostislaved/go-clean-architecture/internal/app/domain/product"
)

const tableName = "products"

func (repo *ProductRepository) Create(ctx context.Context, p product.Product) (product.Product, error) {
	m := fromEntity(p)

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	builder := psql.
		Insert(tableName).
		Columns("name", "description", "price", "created_at", "updated_at").
		Values(m.Name, m.Description, m.Price, sq.Expr("NOW()"), sq.Expr("NOW()")).
		Suffix("RETURNING id, name, description, price, created_at, updated_at")

	query, args, err := builder.ToSql()
	if err != nil {
		return product.Product{}, fmt.Errorf("build query: %w", err)
	}

	row := repo.db.QueryRow(ctx, query, args...)

	var created model

	err = row.Scan(&created.ID, &created.Name, &created.Description, &created.Price, &created.CreatedAt, &created.UpdatedAt)
	if err != nil {
		return product.Product{}, fmt.Errorf("scan row: %w", err)
	}

	entity, err := created.toEntity()
	if err != nil {
		return product.Product{}, fmt.Errorf("convert to entity: %w", err)
	}

	return entity, nil
}

func (repo *ProductRepository) GetByID(ctx context.Context, id int64) (product.Product, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	builder := psql.
		Select("id", "name", "description", "price", "created_at", "updated_at").
		From(tableName).
		Where(sq.Eq{"id": id})

	query, args, err := builder.ToSql()
	if err != nil {
		return product.Product{}, fmt.Errorf("build query: %w", err)
	}

	rows, err := repo.db.Query(ctx, query, args...)
	if err != nil {
		return product.Product{}, fmt.Errorf("execute query: %w", err)
	}

	defer rows.Close()

	m, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return product.Product{}, usecases.ErrNotFound
		}

		return product.Product{}, fmt.Errorf("collect row: %w", err)
	}

	entity, err := m.toEntity()
	if err != nil {
		return product.Product{}, fmt.Errorf("convert to entity: %w", err)
	}

	return entity, nil
}

func (repo *ProductRepository) GetAll(ctx context.Context) ([]product.Product, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	builder := psql.
		Select("id", "name", "description", "price", "created_at", "updated_at").
		From(tableName).
		OrderBy("id ASC")

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := repo.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("execute query: %w", err)
	}

	defer rows.Close()

	models, err := pgx.CollectRows(rows, pgx.RowToStructByName[model])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || len(models) == 0 {
			return nil, usecases.ErrNotFound
		}

		return nil, fmt.Errorf("collect rows: %w", err)
	}

	entities := make([]product.Product, 0, len(models))

	for _, m := range models {
		e, err := m.toEntity()
		if err != nil {
			return nil, fmt.Errorf("convert to entity: %w", err)
		}

		entities = append(entities, e)
	}

	return entities, nil
}

func (repo *ProductRepository) Update(ctx context.Context, p product.Product) error {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	builder := psql.
		Update(tableName).
		Set("name", p.Name).
		Set("description", p.Description).
		Set("price", p.Price).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": p.ID})

	query, args, err := builder.ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}

	result, err := repo.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("execute query: %w", err)
	}

	if result.RowsAffected() == 0 {
		return usecases.ErrNotFound
	}

	return nil
}

func (repo *ProductRepository) Delete(ctx context.Context, id int64) error {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	builder := psql.
		Delete(tableName).
		Where(sq.Eq{"id": id})

	query, args, err := builder.ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}

	result, err := repo.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("execute query: %w", err)
	}

	if result.RowsAffected() == 0 {
		return usecases.ErrNotFound
	}

	return nil
}
