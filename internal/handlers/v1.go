package handlers

import "github.com/gin-gonic/gin"

type apiV1Handler struct{}

func GetAPIV1Handler() *apiV1Handler {
	return &apiV1Handler{}
}

func (a *apiV1Handler) SetupGroup(rg *gin.RouterGroup) {

	// syncGroup := rg.Group("/sync")
	// syncGroup.GET("/probe")

}
