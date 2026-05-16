package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"mahasiswa-management/backend/services"
	"mahasiswa-management/backend/utils"
)

type JurusanController struct {
	service *services.JurusanService
}

func NewJurusanController(service *services.JurusanService) *JurusanController {
	return &JurusanController{service: service}
}

// List godoc
// @Summary Get all jurusan
// @Tags Jurusan
// @Param search query string false "Search keyword"
// @Param sort query string false "Sort field"
// @Param order query string false "asc or desc"
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} utils.APIResponse
// @Router /jurusan [get]
func (h *JurusanController) List(c *gin.Context) {
	params := services.ListParams{
		Search: c.Query("search"),
		Sort:   c.DefaultQuery("sort", "nama_jurusan"),
		Order:  c.DefaultQuery("order", "asc"),
		Page:   utils.QueryInt(c, "page", 1),
		Limit:  utils.QueryInt(c, "limit", 10),
	}
	data, total, normalized, err := h.service.List(c.Request.Context(), params)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.SuccessWithPagination(c, "Data retrieved successfully", data, normalized.Page, normalized.Limit, total)
}

// Detail godoc
// @Summary Get detail jurusan
// @Tags Jurusan
// @Param id path int true "Jurusan ID"
// @Success 200 {object} utils.APIResponse
// @Router /jurusan/{id} [get]
func (h *JurusanController) Detail(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	data, err := h.service.FindByID(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.Success(c, http.StatusOK, "Data retrieved successfully", data)
}

// Create godoc
// @Summary Create jurusan
// @Tags Jurusan
// @Accept json
// @Produce json
// @Param request body services.JurusanInput true "Jurusan payload"
// @Success 201 {object} utils.APIResponse
// @Router /jurusan [post]
func (h *JurusanController) Create(c *gin.Context) {
	var input services.JurusanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid request body", map[string]string{"body": "Payload JSON tidak valid"})
		return
	}
	data, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.Success(c, http.StatusCreated, "Data created successfully", data)
}

// Update godoc
// @Summary Update jurusan
// @Tags Jurusan
// @Accept json
// @Produce json
// @Param id path int true "Jurusan ID"
// @Param request body services.JurusanInput true "Jurusan payload"
// @Success 200 {object} utils.APIResponse
// @Router /jurusan/{id} [put]
func (h *JurusanController) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var input services.JurusanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid request body", map[string]string{"body": "Payload JSON tidak valid"})
		return
	}
	data, err := h.service.Update(c.Request.Context(), id, input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.Success(c, http.StatusOK, "Data updated successfully", data)
}

// Delete godoc
// @Summary Delete jurusan
// @Tags Jurusan
// @Param id path int true "Jurusan ID"
// @Success 200 {object} utils.APIResponse
// @Router /jurusan/{id} [delete]
func (h *JurusanController) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.Success(c, http.StatusOK, "Data deleted successfully", nil)
}
