package routing

import (
	"fmt"
	"github.com/jj/mediaprocessor/internal/handlers"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

var (
	RouterRoot = "mediaprocessor"
)

type Router struct {
	*gin.Engine
}

func setupRouter() Router {
	gin.SetMode(gin.DebugMode)
	ginEngine := gin.New()

	pprof.Register(ginEngine)

	return Router{ginEngine}
}

func GetAppRouter() Router {
	router := setupRouter()

	v1Path := fmt.Sprintf("/apis/%s/v1", RouterRoot)
	v1Router := router.Group(v1Path)
	// v1Router.Use()
	handlers.GetAPIV1Handler().SetupGroup(v1Router)

	// Call other setup API functions here.
	return router
}
