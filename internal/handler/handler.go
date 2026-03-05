package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type MetricsService interface {
	Update(mType, name, rawValue string) error
}

type MetricsHandler struct {
	service MetricsService
}

func NewMetricsHandler(serivce MetricsService) *MetricsHandler {
	return &MetricsHandler{service: serivce}
}

func (h *MetricsHandler) Update(c *gin.Context) {
	mType := c.Param("type")
	name := c.Param("name")
	rawValue := c.Param("value")

	if err := h.service.Update(mType, name, rawValue); err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}

	c.String(http.StatusOK, "OK")
}
