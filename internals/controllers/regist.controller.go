package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/raihaninkam/gin/internals/models"
	"github.com/raihaninkam/gin/internals/utils"
)

type RegistHandler struct{}

func NewRegistHandler() *LoginHandler {
	return &LoginHandler{}
}

// func (l *LoginHandler)

func (l *RegistHandler) PostLogin(ctx *gin.Context) {
	regist := models.Regist{}

	if err := ctx.ShouldBind(&regist); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  err.Error(),
			"succes": false,
		})
		return
	}
	if err := utils.ValidateBody(models.Body(regist)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Registrasi berhasil",
		"body":    regist,
	})
}
