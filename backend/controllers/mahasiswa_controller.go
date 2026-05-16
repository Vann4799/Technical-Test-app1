package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"mahasiswa-management/backend/services"
	"mahasiswa-management/backend/utils"
)

type MahasiswaController struct {
	service *services.MahasiswaService
}

type mahasiswaRequest struct {
	NIM          string `json:"nim"`
	Nama         string `json:"nama"`
	Umur         int    `json:"umur"`
	TanggalLahir string `json:"tanggal_lahir"`
	Alamat       string `json:"alamat"`
	Email        string `json:"email"`
	JurusanID    uint   `json:"jurusan_id"`
}

func NewMahasiswaController(service *services.MahasiswaService) *MahasiswaController {
	return &MahasiswaController{service: service}
}

func (r mahasiswaRequest) toInput() (services.MahasiswaInput, map[string]string) {
	var birthDate time.Time
	fields := map[string]string{}
	if r.TanggalLahir == "" {
		fields["tanggal_lahir"] = "Tanggal lahir wajib diisi"
	} else {
		parsed, err := time.Parse("2006-01-02", r.TanggalLahir)
		if err != nil {
			fields["tanggal_lahir"] = "Tanggal lahir harus format YYYY-MM-DD"
		}
		birthDate = parsed
	}
	return services.MahasiswaInput{
		NIM:          r.NIM,
		Nama:         r.Nama,
		Umur:         r.Umur,
		TanggalLahir: birthDate,
		Alamat:       r.Alamat,
		Email:        r.Email,
		JurusanID:    r.JurusanID,
	}, fields
}

// List godoc
// @Summary Get all mahasiswa
// @Tags Mahasiswa
// @Param search query string false "Search by nama or NIM"
// @Param jurusan_id query int false "Filter by jurusan"
// @Param sort query string false "Sort field"
// @Param order query string false "asc or desc"
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Success 200 {object} utils.APIResponse
// @Router /mahasiswa [get]
func (h *MahasiswaController) List(c *gin.Context) {
	params := services.MahasiswaListParams{
		ListParams: services.ListParams{
			Search: c.Query("search"),
			Sort:   c.DefaultQuery("sort", "nama"),
			Order:  c.DefaultQuery("order", "asc"),
			Page:   utils.QueryInt(c, "page", 1),
			Limit:  utils.QueryInt(c, "limit", 10),
		},
		JurusanID: utils.QueryUintPtr(c, "jurusan_id"),
	}
	data, total, normalized, err := h.service.List(c.Request.Context(), params)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.SuccessWithPagination(c, "Data retrieved successfully", data, normalized.Page, normalized.Limit, total)
}

// Detail godoc
// @Summary Get detail mahasiswa
// @Tags Mahasiswa
// @Param id path int true "Mahasiswa ID"
// @Success 200 {object} utils.APIResponse
// @Router /mahasiswa/{id} [get]
func (h *MahasiswaController) Detail(c *gin.Context) {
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
// @Summary Create mahasiswa
// @Tags Mahasiswa
// @Accept json
// @Produce json
// @Param request body mahasiswaRequest true "Mahasiswa payload"
// @Success 201 {object} utils.APIResponse
// @Router /mahasiswa [post]
func (h *MahasiswaController) Create(c *gin.Context) {
	var request mahasiswaRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid request body", map[string]string{"body": "Payload JSON tidak valid"})
		return
	}
	input, fields := request.toInput()
	if len(fields) > 0 {
		utils.Error(c, http.StatusBadRequest, "Validation failed", fields)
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
// @Summary Update mahasiswa
// @Tags Mahasiswa
// @Accept json
// @Produce json
// @Param id path int true "Mahasiswa ID"
// @Param request body mahasiswaRequest true "Mahasiswa payload"
// @Success 200 {object} utils.APIResponse
// @Router /mahasiswa/{id} [put]
func (h *MahasiswaController) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var request mahasiswaRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid request body", map[string]string{"body": "Payload JSON tidak valid"})
		return
	}
	input, fields := request.toInput()
	if len(fields) > 0 {
		utils.Error(c, http.StatusBadRequest, "Validation failed", fields)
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
// @Summary Delete mahasiswa
// @Tags Mahasiswa
// @Param id path int true "Mahasiswa ID"
// @Success 200 {object} utils.APIResponse
// @Router /mahasiswa/{id} [delete]
func (h *MahasiswaController) Delete(c *gin.Context) {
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
