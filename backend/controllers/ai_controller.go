package controllers

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"mahasiswa-management/backend/services"
	"mahasiswa-management/backend/utils"
)

type AIController struct {
	service *services.AgentService
}

type executeAgentRequest struct {
	ActionPlan services.AgentPlan `json:"action_plan"`
}

func NewAIController(service *services.AgentService) *AIController {
	return &AIController{service: service}
}

// Agent godoc
// @Summary Run AI Agent
// @Tags AI Agent
// @Accept multipart/form-data
// @Produce json
// @Param mode formData string true "preview or full_access"
// @Param prompt formData string true "Natural language prompt"
// @Param conversation_id formData string false "Conversation ID"
// @Param conversation_context formData string false "Recent chat context"
// @Param file formData file false "CSV, XLSX, or PDF file"
// @Success 200 {object} utils.APIResponse
// @Router /ai/agent [post]
func (h *AIController) Agent(c *gin.Context) {
	request := services.AgentRequest{
		Mode:                c.DefaultPostForm("mode", services.AgentModePreview),
		Prompt:              c.PostForm("prompt"),
		ConversationID:      c.PostForm("conversation_id"),
		ConversationContext: c.PostForm("conversation_context"),
	}

	fileHeader, err := c.FormFile("file")
	if err == nil {
		file, err := fileHeader.Open()
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "Invalid uploaded file", map[string]string{"file": "File tidak bisa dibuka"})
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "Invalid uploaded file", map[string]string{"file": "File tidak bisa dibaca"})
			return
		}
		content, err := services.ParseAgentFile(fileHeader.Filename, data)
		if err != nil {
			writeServiceError(c, err)
			return
		}
		request.FileName = fileHeader.Filename
		request.FileContent = content
	}

	data, err := h.service.Handle(c.Request.Context(), request)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	message := "Action plan generated"
	if !data.RequiresApproval {
		message = "Agent action executed"
	}
	utils.Success(c, http.StatusOK, message, data)
}

// Execute godoc
// @Summary Execute approved AI Agent plan
// @Tags AI Agent
// @Accept json
// @Produce json
// @Param request body executeAgentRequest true "Approved action plan"
// @Success 200 {object} utils.APIResponse
// @Router /ai/agent/execute [post]
func (h *AIController) Execute(c *gin.Context) {
	var request executeAgentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid request body", map[string]string{"body": "Payload JSON tidak valid"})
		return
	}
	data, err := h.service.ExecuteApprovedPlan(c.Request.Context(), request.ActionPlan)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.Success(c, http.StatusOK, "Action plan executed", data)
}
