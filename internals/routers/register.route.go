package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/raihaninkam/gin/internals/controllers"
)

func InitRegistRoute(router *gin.Engine) {
	rr := controllers.NewLoginHandler()

	router.POST("/register", rr.PostLogin)
}
