package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func newRouter() *gin.Engine {
	r := gin.New()
	r.GET("/", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "hello, world!")
	})
	return r
}

func main() {
	r := newRouter()
	r.Run(":8080")
}
