package handlers

import "github.com/gin-gonic/gin"

type APIGroupHandler interface {
	SetupGroup(apiGroup *gin.RouterGroup)
}
