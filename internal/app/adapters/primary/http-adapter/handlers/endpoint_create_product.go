package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/rostislaved/go-clean-architecture/internal/app/domain/product"
)

func (h Handlers) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var request RequestCreateProduct

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	p := product.Product{
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
	}

	createdProduct, err := h.service.CreateProduct(r.Context(), p)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	response := ResponseCreateProduct{
		ID:          createdProduct.ID,
		Name:        createdProduct.Name,
		Description: createdProduct.Description,
		Price:       createdProduct.Price,
		CreatedAt:   createdProduct.CreatedAt,
		UpdatedAt:   createdProduct.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		return
	}
}

type RequestCreateProduct struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type ResponseCreateProduct struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
