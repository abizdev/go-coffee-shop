package repository

import (
	"context"
	"errors"
	"fmt"
	"go-coffe-shop/internal/db"
	"go-coffe-shop/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresProductRepository struct {
	queries *db.Queries
}

func NewPostgresProductRepository(pool *pgxpool.Pool) *PostgresProductRepository {
	return &PostgresProductRepository{
		queries: db.New(pool),
	}
}

func (r *PostgresProductRepository) List(ctx context.Context) ([]model.Product, error) {
	rows, err := r.queries.ListProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	products := make([]model.Product, len(rows))
	for i, row := range rows {
		products[i] = model.Product{
			ID:          row.ID,
			Name:        row.Name,
			Description: row.Description,
			PriceCents:  row.PriceCents,
			Available:   row.Available,
		}
	}

	return products, nil
}

func (r *PostgresProductRepository) FindByID(ctx context.Context, id int64) (model.Product, bool, error) {
	row, err := r.queries.FindProductByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Product{}, false, nil
	}

	if err != nil {
		return model.Product{}, false, fmt.Errorf("error in finding product by ID: %w", err)
	}

	product := model.Product{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		PriceCents:  row.PriceCents,
		Available:   row.Available,
	}

	return product, true, nil
}

func (r *PostgresProductRepository) CreateProduct(ctx context.Context, newProduct model.CreateProduct) (model.Product, error) {
	row, err := r.queries.CreateProduct(ctx, db.CreateProductParams(newProduct))
	if err != nil {
		return model.Product{}, fmt.Errorf("create product: %w", err)
	}

	product := model.Product{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		PriceCents:  row.PriceCents,
		Available:   row.Available,
	}

	return product, nil
}

func (r *PostgresProductRepository) UpdateProduct(ctx context.Context, id int64, updates model.UpdateProduct) (model.Product, bool, error) {
	params := db.UpdateProductParams{
		ID:          id,
		Name:        updates.Name,
		Description: updates.Description,
		PriceCents:  updates.PriceCents,
		Available:   updates.Available,
	}

	row, err := r.queries.UpdateProduct(ctx, params)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Product{}, false, nil
	}

	if err != nil {
		return model.Product{}, false, fmt.Errorf("update product: %w", err)
	}

	updatedProduct := model.Product{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		PriceCents:  row.PriceCents,
		Available:   row.Available,
	}

	return updatedProduct, true, nil
}

func (r *PostgresProductRepository) DeleteProduct(ctx context.Context, id int64) (bool, error) {
	rowsAffected, err := r.queries.DeleteProduct(ctx, id)

	if err != nil {
		return false, fmt.Errorf("delete product: %w", err)
	}

	return rowsAffected > 0, nil
}
