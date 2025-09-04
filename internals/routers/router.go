package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/raihaninkam/gin/internals/models"
)

func InitRouter(db *pgxpool.Pool) *gin.Engine {

	router := gin.Default()

	InitLoginRoute(router)
	InitRegistRoute(router)
	InitProductRouter(router, db)

	router.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, models.Response{
			Message: "Page Not Found",
			Status:  "404",
		})
	})
	return router
}
