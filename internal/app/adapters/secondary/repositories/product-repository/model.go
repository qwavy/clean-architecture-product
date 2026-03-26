package product_repository

import (
	"database/sql"
	"time"

	"github.com/rostislaved/go-clean-architecture/internal/app/domain/product"
)

type model struct {
	ID          sql.NullInt64   `db:"id"`
	Name        sql.NullString  `db:"name"`
	Description sql.NullString  `db:"description"`
	Price       sql.NullFloat64 `db:"price"`
	CreatedAt   sql.NullTime    `db:"created_at"`
	UpdatedAt   sql.NullTime    `db:"updated_at"`
}

func (m model) toEntity() (product.Product, error) {
	return product.Product{
		ID:          m.ID.Int64,
		Name:        m.Name.String,
		Description: m.Description.String,
		Price:       m.Price.Float64,
		CreatedAt:   m.CreatedAt.Time,
		UpdatedAt:   m.UpdatedAt.Time,
	}, nil
}

func fromEntity(p product.Product) model {
	now := time.Now()

	return model{
		ID:          sql.NullInt64{Int64: p.ID, Valid: p.ID != 0},
		Name:        sql.NullString{String: p.Name, Valid: p.Name != ""},
		Description: sql.NullString{String: p.Description, Valid: true},
		Price:       sql.NullFloat64{Float64: p.Price, Valid: true},
		CreatedAt:   sql.NullTime{Time: p.CreatedAt, Valid: !p.CreatedAt.IsZero()},
		UpdatedAt:   sql.NullTime{Time: now, Valid: true},
	}
}
