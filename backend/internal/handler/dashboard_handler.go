package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"task-management/internal/service"
)

type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

func (h *DashboardHandler) Get(c *gin.Context) {
	res, err := h.svc.Get(c.Request.Context(), c.GetInt64("user_id"))
	if err != nil {
		log.Println("dashboard error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		return
	}
	c.JSON(http.StatusOK, res)
}
