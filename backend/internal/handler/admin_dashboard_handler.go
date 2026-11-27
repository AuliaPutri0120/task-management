package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"task-management/internal/service"
)

type AdminDashboardHandler struct {
	svc *service.AdminDashboardService
}

func NewAdminDashboardHandler(svc *service.AdminDashboardService) *AdminDashboardHandler {
	return &AdminDashboardHandler{svc: svc}
}

func (h *AdminDashboardHandler) Get(c *gin.Context) {
	res, err := h.svc.Get(c.Request.Context())
	if err != nil {
		log.Println("admin dashboard error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}
	c.JSON(http.StatusOK, res)
}
