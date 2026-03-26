package config

import (
	httpAdapter "github.com/rostislaved/go-clean-architecture/internal/app/adapters/primary/http-adapter"
	product_repository "github.com/rostislaved/go-clean-architecture/internal/app/adapters/secondary/repositories/product-repository"
)

type Adapters struct {
	Primary   Primary
	Secondary Secondary
}

type Primary struct {
	HttpAdapter httpAdapter.Config
}

type Secondary struct {
	ProductConfig product_repository.Config
}
