package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/raihaninkam/gin/internals/controllers"
)

func InitLoginRoute(router *gin.Engine) {
	lh := controllers.NewLoginHandler()
	router.POST("/login", lh.PostLogin)
}
