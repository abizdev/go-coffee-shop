package product

import (
	"encoding/json"
	"go-coffe-shop/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAllProducts(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rec := httptest.NewRecorder()

	GetAllProducts(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %v", http.StatusOK, rec.Code)
	}

	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Conten-Type application/json got %v", rec.Header().Get("Content-Type"))
	}

	var products []model.Product

	err := json.Unmarshal(rec.Body.Bytes(), &products)
	if err != nil {
		t.Errorf("failed to decode response %v", err)
	}

	if len(products) == 0 {
		t.Fatalf("expected products but got empty list of products")
	}
}

func TestGetProduct(t *testing.T) {

}
