package product

import (
	"context"
	"encoding/json"
	model "go-coffe-shop/internal/model"
	"log"
	"net/http"
	"strconv"
)

type ErrorResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

type ProductRepository interface {
	List(ctx context.Context) ([]model.Product, error)
	FindByID(ctx context.Context, id int64) (model.Product, bool, error)
	CreateProduct(ctx context.Context, product model.CreateProduct) (model.Product, error)
	UpdateProduct(ctx context.Context, id int64, updates model.UpdateProduct) (model.Product, bool, error)
	DeleteProduct(ctx context.Context, id int64) (bool, error)
}

type Handler struct {
	repo ProductRepository
}

func NewHandler(repo ProductRepository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.List(r.Context())
	if err != nil {
		log.Printf("list products: %v", err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusInternalServerError,
			Message: "internal server error",
		})

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(products)
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	param := r.PathValue("id")
	id, err := strconv.ParseInt(param, 10, 64)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "incorrect params",
		})

		return
	}

	product, ok, err := h.repo.FindByID(r.Context(), id)
	if err != nil {
		log.Printf("get product: %v", err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusInternalServerError,
			Message: "internal server error",
		})

		return
	}

	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusNotFound,
			Message: "product not found or does'n exist",
		})

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(product)
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var newProduct model.CreateProduct

	if err := json.NewDecoder(r.Body).Decode(&newProduct); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "invalid json body",
		})
		return
	}

	if len(newProduct.Name) <= 2 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "name field length should contain more then 2 characters",
		})
		return
	}

	if newProduct.PriceCents <= 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "price_cents field should be greater then 0 and not equal to 0",
		})
		return
	}

	createdProduct, err := h.repo.CreateProduct(r.Context(), newProduct)

	if err != nil {
		log.Printf("create product: %v", err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusInternalServerError,
			Message: "internal server error",
		})

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(createdProduct)
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	param := r.PathValue("id")
	id, err := strconv.ParseInt(param, 10, 64)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "invalid param",
		})

		return
	}

	var updates model.UpdateProduct
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "invalid json body",
		})
		return
	}

	if len(updates.Name) <= 2 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "name field length should contain more then 2 characters",
		})
		return
	}

	if updates.PriceCents <= 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "price_cents field should be greater then 0 and not equal to 0",
		})
		return
	}

	updatedProduct, ok, err := h.repo.UpdateProduct(r.Context(), id, updates)
	if err != nil {
		log.Printf("update product: %v", err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusInternalServerError,
			Message: "internal server error",
		})

		return
	}

	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusNotFound,
			Message: "product not found",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(updatedProduct)

}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	param := r.PathValue("id")
	id, err := strconv.ParseInt(param, 10, 64)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "invalid param",
		})

		return
	}

	ok, err := h.repo.DeleteProduct(r.Context(), id)
	if err != nil {
		log.Printf("delete product: %v", err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusInternalServerError,
			Message: "internal server error",
		})

		return
	}

	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)

		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusNotFound,
			Message: "product for delete not found",
		})

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
