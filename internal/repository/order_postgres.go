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
	pool    *pgxpool.Pool
}

func NewPostgresOrderRepository(pool *pgxpool.Pool) *PostgresOrderRepository {
	return &PostgresOrderRepository{
		queries: db.New(pool),
		pool:    pool,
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

func (r *PostgresOrderRepository) CreateWithItems(ctx context.Context, request model.CreateOrderRequest) (model.Order, error) {
	if len(request.Items) == 0 {
		return model.Order{}, fmt.Errorf("create order with items: items are required")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Order{}, fmt.Errorf("begin order transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	txQueries := db.New(tx)

	row, err := txQueries.CreateOrder(ctx)
	if err != nil {
		return model.Order{}, fmt.Errorf("create order: %w", err)
	}

	for _, item := range request.Items {
		product, err := txQueries.FindProductByID(ctx, item.ProductID)
		if err != nil {
			return model.Order{}, fmt.Errorf(
				"find product %d: %w",
				item.ProductID,
				err,
			)
		}

		err = txQueries.CreateOrderItem(ctx, db.CreateOrderItemParams{
			OrderID:        row.ID,
			ProductID:      item.ProductID,
			ProductName:    product.Name,
			UnitPriceCents: product.PriceCents,
			Quantity:       item.Quantity,
		})

		if err != nil {
			return model.Order{}, fmt.Errorf(
				"create order item for product %d: %w",
				item.ProductID,
				err,
			)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Order{}, fmt.Errorf("commit order transaction: %w", err)
	}

	return model.Order{
		ID:        row.ID,
		Status:    string(row.Status),
		CreatedAt: row.CreatedAt.Time,
	}, nil
}
