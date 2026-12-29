package repository

import (
	"context"
	"fmt"
	"go-coffe-shop/internal/db"
	"go-coffe-shop/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOrderRepository struct {
	queries *db.Queries
}

func NewPostgresOrderRepository(pool *pgxpool.Pool) *PostgresOrderRepository {
	return &PostgresOrderRepository{
		queries: db.New(pool),
	}
}

func (r *PostgresOrderRepository) List(ctx context.Context) ([]model.Order, error) {
	rows, err := r.queries.ListOrders(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	orders := make([]model.Order, len(rows))
	for i, row := range rows {
		orders[i] = model.Order{
			ID:        row.ID,
			Status:    string(row.Status),
			CreatedAt: row.CreatedAt.Time,
		}
	}

	return orders, nil
}

func (r *PostgresOrderRepository) Create(ctx context.Context) (model.Order, error) {
	row, err := r.queries.CreateOrder(ctx)
	if err != nil {
		return model.Order{}, fmt.Errorf("create order: %w", err)
	}

	order := model.Order{
		ID:        row.ID,
		Status:    string(row.Status),
		CreatedAt: row.CreatedAt.Time,
	}

	return order, nil
}
