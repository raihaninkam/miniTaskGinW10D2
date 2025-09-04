package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/raihaninkam/gin/internals/models"
	"github.com/raihaninkam/gin/internals/utils"
)

type LoginHandler struct{}

func NewLoginHandler() *LoginHandler {
	return &LoginHandler{}
}

// func (l *LoginHandler)

func (l *LoginHandler) PostLogin(ctx *gin.Context) {
	body := models.Body{}

	if err := ctx.ShouldBind(&body); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  err.Error(),
			"succes": false,
		})
		return
	}
	if err := utils.ValidateBody(body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil",
		"body":    body,
	})
}
