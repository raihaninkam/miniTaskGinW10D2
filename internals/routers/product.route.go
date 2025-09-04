package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/raihaninkam/gin/internals/controllers"
	"github.com/raihaninkam/gin/internals/repositories"
)

// func InitProductRouter(router *gin.Engine, db *pgxpool.Pool) {
// 	productRouter := router.Group("/product")
// 	productRepo := repositories.NewProductRepositories(db)
// 	productHandler := controllers.NewProductHandler(productRepo)

//		productRouter.PATCH("/:id", productHandler.PatchProduct)
//		productRouter.POST("", productHandler.PostProduct)
//	}
func InitProductRouter(router *gin.Engine, db *pgxpool.Pool) {
	productRouter := router.Group("/product")
	productRepo := repositories.NewProductRepositories(db)
	productHandler := controllers.NewProductHandler(productRepo)

	productRouter.POST("", productHandler.PostProduct)
	productRouter.PATCH("/:id", productHandler.PatchProduct)
}
