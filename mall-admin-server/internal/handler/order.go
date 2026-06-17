package handler

import (
	"mall-admin-server/internal/service"
	"mall-admin-server/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct{ Svc *service.OrderService }

func (h *OrderHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status := c.Query("status")
	keyword := c.Query("keyword")
	orders, total, _ := h.Svc.List(page, size, status, keyword)
	response.Page(c, orders, total, page, size)
}

func (h *OrderHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	order, err := h.Svc.GetByID(uint(id))
	if err != nil {
		response.Error(c, 404, "订单不存在")
		return
	}
	response.Success(c, order)
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct{ Status string `json:"status"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	h.Svc.UpdateStatus(uint(id), req.Status)
	response.Success(c, nil)
}
