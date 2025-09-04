package repositories

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/raihaninkam/gin/internals/models"
)

type ProductRepositories struct {
	db *pgxpool.Pool
}

func NewProductRepositories(db *pgxpool.Pool) *ProductRepositories {
	return &ProductRepositories{
		db: db,
	}
}

// AddNewProduct - untuk POST request (create new product)
func (p *ProductRepositories) AddNewProduct(rctx context.Context, body models.Product) (models.Product, error) {
	sql := "INSERT INTO products (name, promo_id, price) VALUES ($1,$2,$3) RETURNING id, name, promo_id, price, created_at, updated_at"
	values := []any{body.Name, body.PromoId, body.Price}
	var newProduct models.Product

	if err := p.db.QueryRow(rctx, sql, values...).Scan(
		&newProduct.Id,
		&newProduct.Name,
		&newProduct.PromoId,
		&newProduct.Price,
		&newProduct.CreatedAt,
		&newProduct.UpdatedAt,
	); err != nil {
		log.Println("Internal Server Error: ", err.Error())
		return models.Product{}, err
	}
	return newProduct, nil
}

// UpdateProductPartial - untuk PATCH request (partial update)
func (p *ProductRepositories) UpdateProductPartial(rctx context.Context, id int, updates models.ProductUpdateRequest) (models.Product, error) {
	setParts := []string{}
	values := []any{}
	paramCount := 1

	if updates.Name != nil {
		setParts = append(setParts, fmt.Sprintf("name = $%d", paramCount))
		values = append(values, *updates.Name)
		paramCount++
	}

	if updates.PromoId != nil {
		setParts = append(setParts, fmt.Sprintf("promo_id = $%d", paramCount))
		values = append(values, *updates.PromoId)
		paramCount++
	}

	if updates.Price != nil {
		setParts = append(setParts, fmt.Sprintf("price = $%d", paramCount))
		values = append(values, *updates.Price)
		paramCount++
	}

	if len(setParts) == 0 {
		return models.Product{}, fmt.Errorf("no fields to update")
	}

	// Tambahkan updated_at
	setParts = append(setParts, "updated_at = NOW()")

	// Build final SQL
	sql := fmt.Sprintf("UPDATE products SET %s WHERE id = $%d RETURNING id, name, promo_id, price, created_at, updated_at",
		strings.Join(setParts, ", "), paramCount)

	// Tambahkan ID ke values
	values = append(values, id)

	var updatedProduct models.Product
	if err := p.db.QueryRow(rctx, sql, values...).Scan(
		&updatedProduct.Id,
		&updatedProduct.Name,
		&updatedProduct.PromoId,
		&updatedProduct.Price,
		&updatedProduct.CreatedAt,
		&updatedProduct.UpdatedAt,
	); err != nil {
		log.Printf("Error updating product with ID %d: %v", id, err)
		return models.Product{}, err
	}

	return updatedProduct, nil
}
