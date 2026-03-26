package usecases

import (
	"context"
	"errors"

	"github.com/rostislaved/go-clean-architecture/internal/app/domain/product"
)

var ErrNotFound = errors.New("not found")

func (uc *UseCases) CreateProduct(ctx context.Context, p product.Product) (product.Product, error) {
	createdProduct, err := uc.productRepository.Create(ctx, p)
	if err != nil {
		return product.Product{}, err
	}

	return createdProduct, nil
}

func (uc *UseCases) GetProductByID(ctx context.Context, id int64) (product.Product, error) {
	p, err := uc.productRepository.GetByID(ctx, id)
	if err != nil {
		return product.Product{}, err
	}

	return p, nil
}

func (uc *UseCases) GetAllProducts(ctx context.Context) ([]product.Product, error) {
	products, err := uc.productRepository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return products, nil
}

func (uc *UseCases) UpdateProduct(ctx context.Context, p product.Product) error {
	err := uc.productRepository.Update(ctx, p)
	if err != nil {
		return err
	}

	return nil
}

func (uc *UseCases) DeleteProduct(ctx context.Context, id int64) error {
	err := uc.productRepository.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
