package handler

import (
	"mall-admin-server/internal/model"
	"mall-admin-server/internal/service"
	"mall-admin-server/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{ Svc *service.UserService }

func (h *UserHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	keyword := c.Query("keyword")
	users, total, _ := h.Svc.List(page, size, keyword)
	response.Page(c, users, total, page, size)
}

func (h *UserHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	user, err := h.Svc.GetByID(uint(id))
	if err != nil {
		response.Error(c, 404, "用户不存在")
		return
	}
	response.Success(c, user)
}

func (h *UserHandler) Create(c *gin.Context) {
	var u model.User
	if err := c.ShouldBindJSON(&u); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	if err := h.Svc.Create(&u); err != nil {
		response.Error(c, 500, "创建失败")
		return
	}
	response.Success(c, nil)
}

func (h *UserHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var u model.User
	if err := c.ShouldBindJSON(&u); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	u.ID = uint(id)
	if err := h.Svc.Update(&u); err != nil {
		response.Error(c, 500, "更新失败")
		return
	}
	response.Success(c, nil)
}

func (h *UserHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Status int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	h.Svc.UpdateStatus(uint(id), req.Status)
	response.Success(c, nil)
}
