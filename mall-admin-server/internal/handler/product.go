package handler

import (
	"mall-admin-server/internal/model"
	"mall-admin-server/internal/service"
	"mall-admin-server/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct{ Svc *service.ProductService }

func (h *ProductHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	keyword := c.Query("keyword")
	categoryID, _ := strconv.ParseUint(c.Query("category_id"), 10, 64)
	var status *int
	if s := c.Query("status"); s != "" {
		v, _ := strconv.Atoi(s)
		status = &v
	}
	products, total, _ := h.Svc.List(page, size, keyword, uint(categoryID), status)
	response.Page(c, products, total, page, size)
}

func (h *ProductHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	p, err := h.Svc.GetByID(uint(id))
	if err != nil {
		response.Error(c, 404, "商品不存在")
		return
	}
	response.Success(c, p)
}

func (h *ProductHandler) Create(c *gin.Context) {
	var p model.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	h.Svc.Create(&p)
	response.Success(c, nil)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var p model.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	p.ID = uint(id)
	h.Svc.Update(&p)
	response.Success(c, nil)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.Svc.Delete(uint(id))
	response.Success(c, nil)
}

func (h *ProductHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct{ Status int `json:"status"` }
	c.ShouldBindJSON(&req)
	h.Svc.UpdateStatus(uint(id), req.Status)
	response.Success(c, nil)
}

// Categories
func (h *ProductHandler) Categories(c *gin.Context) {
	cats, _ := h.Svc.Categories()
	response.Success(c, cats)
}

func (h *ProductHandler) CreateCategory(c *gin.Context) {
	var cat model.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	h.Svc.CreateCategory(&cat)
	response.Success(c, nil)
}

func (h *ProductHandler) UpdateCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var cat model.Category
	c.ShouldBindJSON(&cat)
	cat.ID = uint(id)
	h.Svc.UpdateCategory(&cat)
	response.Success(c, nil)
}

func (h *ProductHandler) DeleteCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.Svc.DeleteCategory(uint(id))
	response.Success(c, nil)
}
