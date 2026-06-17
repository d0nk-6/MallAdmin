package handler

import (
	"mall-admin-server/internal/service"
	"mall-admin-server/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct{ Svc *service.DashboardService }

func (h *DashboardHandler) Stats(c *gin.Context) {
	stats, _ := h.Svc.GetStats()
	response.Success(c, stats)
}

func (h *DashboardHandler) Trends(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	trends, _ := h.Svc.GetTrends(days)
	response.Success(c, trends)
}
