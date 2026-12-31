package order

import (
	"context"
	"encoding/json"
	"go-coffe-shop/internal/model"
	"log"
	"net/http"
)

type ErrorResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

type OrderRepository interface {
	List(ctx context.Context) ([]model.Order, error)
	Create(ctx context.Context) (model.Order, error)
	CreateWithItems(ctx context.Context, request model.CreateOrderRequest) (model.Order, error)
}

type Handler struct {
	repo OrderRepository
}

func NewHandler(repo OrderRepository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.repo.List(r.Context())
	if err != nil {
		log.Printf("list orders: %v", err)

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
	json.NewEncoder(w).Encode(orders)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.repo.Create(r.Context())
	if err != nil {
		log.Printf("create order: %v", err)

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
	json.NewEncoder(w).Encode(order)
}

func (h *Handler) CreateWithItems(w http.ResponseWriter, r *http.Request) {
	var orderItems model.CreateOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&orderItems); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "invalid json body",
		})

		return
	}

	if len(orderItems.Items) <= 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status:  http.StatusBadRequest,
			Message: "empty items",
		})

		return
	}

	for _, item := range orderItems.Items {
		if item.Quantity <= 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{
				Status:  http.StatusBadRequest,
				Message: "product quantity can't be less or equal 0",
			})

			return
		}

		if item.ProductID <= 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{
				Status:  http.StatusBadRequest,
				Message: "product id can't be less or equal 0",
			})

			return
		}
	}

	createdOrders, err := h.repo.CreateWithItems(r.Context(), orderItems)
	if err != nil {
		log.Printf("create order with items: %v", err)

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
	json.NewEncoder(w).Encode(createdOrders)
}
