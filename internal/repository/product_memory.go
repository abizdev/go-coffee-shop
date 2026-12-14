package repository

import (
	"context"
	"go-coffe-shop/internal/model"
)

type MemoryProductsRepository struct {
	products      []model.Product
	nextProductID int64
}

func NewMemoryProductRepository() *MemoryProductsRepository {
	return &MemoryProductsRepository{
		nextProductID: 4,
		products: []model.Product{
			{
				ID:          1,
				Name:        "Cappuccino",
				Description: "Espresso with steamed milk and milk foam.",
				PriceCents:  25000,
				Available:   true,
			},
			{
				ID:          2,
				Name:        "Americano",
				Description: "Espresso diluted with hot water.",
				PriceCents:  18000,
				Available:   true,
			},
			{
				ID:          3,
				Name:        "Chocolate Muffin",
				Description: "Soft chocolate muffin with chocolate chips.",
				PriceCents:  15000,
				Available:   false,
			},
		},
	}
}

func (r *MemoryProductsRepository) List(ctx context.Context) ([]model.Product, error) {
	result := make([]model.Product, len(r.products))
	copy(result, r.products)
	return result, nil
}

func (r *MemoryProductsRepository) FindByID(ctx context.Context, id int64) (model.Product, bool, error) {
	for _, product := range r.products {
		if id == product.ID {
			return product, true, nil
		}
	}

	return model.Product{}, false, nil
}

func (r *MemoryProductsRepository) CreateProduct(ctx context.Context, newProduct model.CreateProduct) (model.Product, error) {
	product := model.Product{
		ID:          r.nextProductID,
		Name:        newProduct.Name,
		Description: newProduct.Description,
		PriceCents:  newProduct.PriceCents,
		Available:   newProduct.Available,
	}

	r.products = append(r.products, product)
	r.nextProductID++

	return product, nil
}

func (r *MemoryProductsRepository) UpdateProduct(ctx context.Context, id int64, updates model.UpdateProduct) (model.Product, bool, error) {

	for i := range r.products {
		if r.products[i].ID == id {
			r.products[i].Name = updates.Name
			r.products[i].Description = updates.Description
			r.products[i].PriceCents = updates.PriceCents
			r.products[i].Available = updates.Available

			return r.products[i], true, nil
		}
	}

	return model.Product{}, false, nil
}

func (r *MemoryProductsRepository) DeleteProduct(ctx context.Context, id int64) (bool, error) {
	for i := range r.products {
		if id == r.products[i].ID {
			r.products = append(r.products[:i], r.products[i+1:]...)
			return true, nil
		}
	}

	return false, nil
}
