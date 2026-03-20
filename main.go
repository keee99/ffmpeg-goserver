package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/jj/mediaprocessor/routing"
)

func main() {
	defaultPort := ":8001"

	r := routing.GetAppRouter()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})
	fmt.Printf("Running on %s\n", defaultPort)
	r.Run(defaultPort)
}
