package router

import (
	"net/http"

	"github.com/rostislaved/go-clean-architecture/internal/app/adapters/primary/http-adapter/handlers"
	middlewarehelpers "github.com/rostislaved/go-clean-architecture/internal/pkg/middleware-helpers"
)

func (r *Router) AppendRoutes(config Config, handlers *handlers.Handlers) {
	r.config = config

	apiV1Subrouter := r.router.PathPrefix(apiV1Prefix).Subrouter()

	routes := []Route{
		{
			Name:    "method1",
			Path:    "/method1",
			Method:  http.MethodPost,
			Handler: middlewarehelpers.And()(http.HandlerFunc(handlers.Get)),
		},
	}

	productRoutes := []Route{
		{
			Name:    "createProduct",
			Path:    "/products",
			Method:  http.MethodPost,
			Handler: middlewarehelpers.And()(http.HandlerFunc(handlers.CreateProduct)),
		},
		{
			Name:    "getAllProducts",
			Path:    "/products",
			Method:  http.MethodGet,
			Handler: middlewarehelpers.And()(http.HandlerFunc(handlers.GetAllProducts)),
		},
		{
			Name:    "getProductByID",
			Path:    "/products/{id}",
			Method:  http.MethodGet,
			Handler: middlewarehelpers.And()(http.HandlerFunc(handlers.GetProductByID)),
		},
		{
			Name:    "updateProduct",
			Path:    "/products/{id}",
			Method:  http.MethodPut,
			Handler: middlewarehelpers.And()(http.HandlerFunc(handlers.UpdateProduct)),
		},
		{
			Name:    "deleteProduct",
			Path:    "/products/{id}",
			Method:  http.MethodDelete,
			Handler: middlewarehelpers.And()(http.HandlerFunc(handlers.DeleteProduct)),
		},
	}

	r.appendRoutesToRouter(apiV1Subrouter, routes)
	r.appendRoutesToRouter(apiV1Subrouter, productRoutes)
}
