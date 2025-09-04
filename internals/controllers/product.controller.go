package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/raihaninkam/gin/internals/models"
	"github.com/raihaninkam/gin/internals/repositories"
	"github.com/raihaninkam/gin/internals/utils"
)

type ProductHandler struct {
	productRepo *repositories.ProductRepositories
}

func NewProductHandler(productRepo *repositories.ProductRepositories) *ProductHandler {
	return &ProductHandler{
		productRepo: productRepo,
	}
}

// PatchProduct - Handle PATCH /products/:id
func (p *ProductHandler) PatchProduct(ctx *gin.Context) {
	// Get ID from URL parameter
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid product ID",
			"success": false,
		})
		return
	}

	// Bind request body
	var updateReq models.ProductUpdateRequest
	if err := ctx.ShouldBindJSON(&updateReq); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"success": false,
		})
		return
	}

	// Validate request body
	if err := utils.ValidateProductUpdate(updateReq); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"success": false,
		})
		return
	}

	// Check if at least one field is provided
	if updateReq.Name == nil && updateReq.PromoId == nil && updateReq.Price == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "At least one field must be provided for update",
			"success": false,
		})
		return
	}

	// Update product
	updatedProduct, err := p.productRepo.UpdateProductPartial(ctx.Request.Context(), id, updateReq)
	if err != nil {
		// Handle specific errors
		if err.Error() == "no rows in result set" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error":   "Product not found",
				"success": false,
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update product",
			"success": false,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Product updated successfully",
		"success": true,
		"data":    updatedProduct,
	})
}

// PostProduct - Handle POST /products
func (p *ProductHandler) PostProduct(ctx *gin.Context) {
	var product models.ProductCreateRequest

	if err := ctx.ShouldBindJSON(&product); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"success": false,
		})
		return
	}

	// Validate request body - hapus jika utils.ValidateBody tidak support struct langsung
	// if err := utils.ValidateBody(product); err != nil {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{
	// 		"error":   err.Error(),
	// 		"success": false,
	// 	})
	// 	return
	// }

	// Convert to Product model
	productModel := models.Product{
		Name:    product.Name,
		PromoId: product.PromoId,
		Price:   product.Price,
	}

	newProduct, err := p.productRepo.AddNewProduct(ctx.Request.Context(), productModel)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create product",
			"success": false,
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Product created successfully",
		"success": true,
		"data":    newProduct,
	})
}
