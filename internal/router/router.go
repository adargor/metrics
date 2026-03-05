package router

import (
	"github.com/adargor/metrics/internal/handler"
	"github.com/gin-gonic/gin"
)

func Init(handler *handler.MetricsHandler) *gin.Engine {
	router := gin.Default()
	router.POST("/update/:type/:name/:value", handler.Update)

	return router
}
