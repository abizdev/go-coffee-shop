package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"go-coffe-shop/internal/database"
	health "go-coffe-shop/internal/handler/health"
	"go-coffe-shop/internal/handler/order"
	product "go-coffe-shop/internal/handler/product"
	"go-coffe-shop/internal/repository"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	db, err := database.Open(ctx, dsn)
	cancel()

	if err != nil {
		log.Fatal("database connection failed: ", err)
	}

	defer db.Close()

	log.Println("PostgreSQL connection established")

	router := http.NewServeMux()
	repo := repository.NewPostgresProductRepository(db)
	orderRepo := repository.NewPostgresOrderRepository(db)

	productHandler := product.NewHandler(repo)
	orderHandler := order.NewHandler(orderRepo)

	router.HandleFunc("GET /health", health.HealthCheck)

	// products
	router.HandleFunc("GET /products", productHandler.GetAllProducts)
	router.HandleFunc("GET /products/{id}", productHandler.GetProduct)
	router.HandleFunc("POST /products", productHandler.CreateProduct)
	router.HandleFunc("PUT /products/{id}", productHandler.UpdateProduct)
	router.HandleFunc("DELETE /products/{id}", productHandler.DeleteProduct)

	// orders
	router.HandleFunc("GET /orders", orderHandler.GetAllOrders)
	router.HandleFunc("POST /orders", orderHandler.CreateWithItems)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server running on port http://localhost:%s", "8080")
	err = server.ListenAndServe()
	if err != nil {
		log.Fatal("error ", err)
	}
}
