package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"mahasiswa-management/backend/repositories"
	"mahasiswa-management/backend/utils"
)

type DashboardController struct {
	repo *repositories.DashboardRepository
}

func NewDashboardController(repo *repositories.DashboardRepository) *DashboardController {
	return &DashboardController{repo: repo}
}

// Summary godoc
// @Summary Get dashboard summary
// @Tags Dashboard
// @Success 200 {object} utils.APIResponse
// @Router /dashboard/summary [get]
func (h *DashboardController) Summary(c *gin.Context) {
	data, err := h.repo.Summary(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.Success(c, http.StatusOK, "Data retrieved successfully", data)
}
