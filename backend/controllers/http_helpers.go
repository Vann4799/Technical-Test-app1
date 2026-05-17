package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"mahasiswa-management/backend/services"
	"mahasiswa-management/backend/utils"
)

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		utils.Error(c, http.StatusBadRequest, "Invalid id", map[string]string{"id": "ID tidak valid"})
		return 0, false
	}
	return uint(id), true
}

func writeServiceError(c *gin.Context, err error) {
	var validation services.ValidationError
	if errors.As(err, &validation) {
		utils.Error(c, http.StatusBadRequest, "Validation failed", validation.Fields)
		return
	}
	if errors.Is(err, services.ErrNotFound) {
		utils.Error(c, http.StatusNotFound, "Data not found", nil)
		return
	}
	var aiProvider services.AIProviderError
	if errors.As(err, &aiProvider) {
		utils.Error(c, http.StatusBadGateway, aiProvider.Error(), map[string]string{"ai": aiProvider.Error()})
		return
	}
	utils.Error(c, http.StatusInternalServerError, "Internal server error", nil)
}
