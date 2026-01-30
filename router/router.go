package router

import (
	"qqpan/api"

	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	GinMode := "debug" // 在发布前请切换为release模式
	gin.SetMode(GinMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	Register(router)
	return router
}

func Register(router *gin.Engine) {
	router.LoadHTMLGlob("static/*")
	router.GET("/", api.Index)
	router.GET("/api", api.QunFileAPI)
}
