package models

import "time"

// Product - struct utama untuk produk
type Product struct {
	Id        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	PromoId   *int      `json:"promo_id" db:"promo_id"` // nullable
	Price     float64   `json:"price" db:"price"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// ProductUpdateRequest - untuk PATCH request (partial update)
// Menggunakan pointer agar bisa detect nil values
type ProductUpdateRequest struct {
	Name    *string  `json:"name,omitempty" validate:"omitempty,min=1"`
	PromoId *int     `json:"promo_id,omitempty" validate:"omitempty,min=0"`
	Price   *float64 `json:"price,omitempty" validate:"omitempty,min=0"`
}

// ProductCreateRequest - untuk POST request
type ProductCreateRequest struct {
	Name    string  `json:"name" validate:"required,min=1"`
	PromoId *int    `json:"promo_id" validate:"omitempty,min=0"`
	Price   float64 `json:"price" validate:"required,min=0"`
}
