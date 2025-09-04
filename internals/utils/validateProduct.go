package utils

import (
	"errors"
	"strings"

	"github.com/raihaninkam/gin/internals/models"
)

// ValidateProductCreate - validasi untuk create product
func ValidateProductCreate(product models.ProductCreateRequest) error {
	if strings.TrimSpace(product.Name) == "" {
		return errors.New("name is required")
	}

	if product.Price < 0 {
		return errors.New("price cannot be negative")
	}

	if product.PromoId != nil && *product.PromoId < 0 {
		return errors.New("promo ID cannot be negative")
	}

	return nil
}

// ValidateProductUpdate - validasi untuk update product (PATCH)
func ValidateProductUpdate(updateReq models.ProductUpdateRequest) error {
	if updateReq.Name != nil && strings.TrimSpace(*updateReq.Name) == "" {
		return errors.New("name cannot be empty")
	}

	if updateReq.Price != nil && *updateReq.Price < 0 {
		return errors.New("price cannot be negative")
	}

	if updateReq.PromoId != nil && *updateReq.PromoId < 0 {
		return errors.New("promo ID cannot be negative")
	}

	return nil
}
